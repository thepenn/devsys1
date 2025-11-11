package executor

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kuzane/devops/agent/backend"
	"github.com/kuzane/devops/internal/queue"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
)

// Options 定义执行器的配置
type Options struct {
	WorkspaceDir string
	BackendType  string
	Capacity     int
}

// Executor 负责消费任务并执行 Step
type Executor struct {
	queue           queue.Queue
	store           *store.DB
	logs            services.Logs
	credentialCache *services.CredentialCache
	cleanup         *services.BuildCleanupService
	opts            Options
}

// New 创建 Executor
func New(q queue.Queue, db *store.DB, logs services.Logs, credCache *services.CredentialCache, cleanup *services.BuildCleanupService, opts Options) *Executor {
	if opts.Capacity <= 0 {
		opts.Capacity = 1
	}
	if opts.WorkspaceDir == "" {
		opts.WorkspaceDir = "/tmp/devops-workspace"
	}
	if opts.BackendType == "" {
		opts.BackendType = "local"
	}

	return &Executor{
		queue:           q,
		store:           db,
		logs:            logs,
		credentialCache: credCache,
		cleanup:         cleanup,
		opts:            opts,
	}
}

// Start 启动执行器
func (e *Executor) Start(ctx context.Context) {
	for i := 0; i < e.opts.Capacity; i++ {
		workerID := int64(i + 1)
		go e.worker(ctx, workerID)
	}
}

func (e *Executor) worker(ctx context.Context, workerID int64) {
	log.Info().Int64("worker_id", workerID).Msg("Executor worker started")

	for {
		select {
		case <-ctx.Done():
			log.Info().Int64("worker_id", workerID).Msg("Executor worker stopped")
			return
		default:
		}

		task, err := e.queue.Poll(ctx, workerID, queue.DefaultFilter)
		if err != nil {
			if errors.Is(err, queue.ErrNotFound) {
				time.Sleep(500 * time.Millisecond)
				continue
			}

			log.Error().Int64("worker_id", workerID).Err(err).Msg("Failed to poll task")
			time.Sleep(time.Second)
			continue
		}

		if task == nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		if err := e.handleTask(ctx, workerID, task); err != nil {
			log.Error().
				Int64("worker_id", workerID).
				Str("task_id", task.ID).
				Err(err).
				Msg("Task execution failed")
		}
	}
}

func (e *Executor) handleTask(ctx context.Context, workerID int64, task *model.Task) error {
	var step model.Step
	if err := json.Unmarshal(task.Data, &step); err != nil {
		return fmt.Errorf("unmarshal step: %w", err)
	}

	buildID := step.PipelineID
	var build model.PipelineBuild
	if err := e.store.GetDB().WithContext(ctx).First(&build, buildID).Error; err != nil {
		return fmt.Errorf("load build: %w", err)
	}

	now := time.Now().Unix()
	if err := e.store.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", step.ID).
		Updates(map[string]interface{}{
			"status":     model.StepStatusRunning,
			"started":    now,
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update step running: %w", err)
	}

	pipelineSlug := slugify(build.PipelineName)
	if pipelineSlug == "" {
		pipelineSlug = fmt.Sprintf("pipeline-%d", build.PipelineID)
	}
	workspaceDirName := fmt.Sprintf("%s_build-%d", pipelineSlug, build.ID)
	workspacePath := filepath.Join(e.opts.WorkspaceDir, workspaceDirName)
	if err := os.MkdirAll(workspacePath, 0o755); err != nil {
		return fmt.Errorf("create workspace: %w", err)
	}

	if step.Environment == nil {
		step.Environment = make(map[string]string)
	}
	step.Environment["WORKSPACE_DIR"] = e.opts.WorkspaceDir
	step.Environment["WORKSPACE"] = workspacePath
	step.Environment["PIPELINE_NAME"] = build.PipelineName
	step.Environment["PIPELINE_ID"] = fmt.Sprintf("%d", build.PipelineID)
	step.Environment["BUILD_ID"] = fmt.Sprintf("%d", build.ID)
	step.Environment["BUILD_NUMBER"] = fmt.Sprintf("%d", build.BuildNumber)

	if envFileVars, err := loadEnvFile(filepath.Join(workspacePath, ".env")); err == nil {
		for k, v := range envFileVars {
			if _, exists := step.Environment[k]; !exists {
				step.Environment[k] = v
			}
		}
	}

	be, err := e.newBackend()
	if err != nil {
		return fmt.Errorf("init backend: %w", err)
	}

	execCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	volumes, privileged := extractDockerSettings(step.Settings)

	beStep := &backend.Step{
		UUID:        step.UUID,
		Type:        step.Type,
		Name:        step.Name,
		Image:       step.Image,
		Commands:    step.Commands,
		Environment: step.Environment,
		Workspace:   workspacePath,
		Settings:    step.Settings,
		Volumes:     volumes,
		Privileged:  privileged,
	}

	log.Debug().Str("task_id", task.ID).Str("step_name", step.Name).Msg("Starting step")

	if err := be.StartStep(execCtx, beStep); err != nil {
		e.queue.Error(ctx, task.ID, err)
		e.appendLogMessage(ctx, step.ID, fmt.Sprintf("failed to start step: %v", err), model.LogEntryStderr)
		return e.finishStepWithError(ctx, &step, &build, err)
	}

	logReader, err := be.TailStep(execCtx, beStep)
	if err != nil {
		log.Warn().
			Str("task_id", task.ID).
			Err(err).
			Msg("TailStep failed; logs may be incomplete")
		e.appendLogMessage(ctx, step.ID, fmt.Sprintf("failed to stream logs: %v", err), model.LogEntryStderr)
	}

	logCtx, logCancel := context.WithCancel(execCtx)
	logDone := make(chan struct{})
	if logReader != nil {
		go e.streamLogs(logCtx, &step, logReader, logDone)
	} else {
		close(logDone)
	}

	state, waitErr := be.WaitStep(execCtx, beStep)
	logCancel()
	<-logDone

	if destroyErr := be.DestroyStep(execCtx, beStep); destroyErr != nil {
		log.Warn().
			Str("task_id", task.ID).
			Err(destroyErr).
			Msg("Destroy step failed")
	}

	if waitErr != nil {
		e.queue.Error(ctx, task.ID, waitErr)
		e.appendLogMessage(ctx, step.ID, fmt.Sprintf("step failed: %v", waitErr), model.LogEntryStderr)
		return e.finishStepWithError(ctx, &step, &build, waitErr)
	}

	if state == nil {
		state = &backend.State{}
	}

	if state.Error != nil {
		e.queue.Error(ctx, task.ID, state.Error)
		e.appendLogMessage(ctx, step.ID, fmt.Sprintf("step error: %v", state.Error), model.LogEntryStderr)
		return e.finishStepWithError(ctx, &step, &build, state.Error)
	}

	if state.ExitCode != 0 {
		err := fmt.Errorf("step exited with code %d", state.ExitCode)
		e.queue.Error(ctx, task.ID, err)
		e.appendLogMessage(ctx, step.ID, err.Error(), model.LogEntryStderr)
		return e.finishStepWithExitError(ctx, &step, &build, state.ExitCode, err)
	}

	if err := e.queue.Done(ctx, task.ID, model.TaskStatusSuccess); err != nil {
		log.Warn().Str("task_id", task.ID).Err(err).Msg("Mark task done failed")
	}

	return e.finishStepSuccess(ctx, &step, &build)
}

func (e *Executor) finishStepSuccess(ctx context.Context, step *model.Step, build *model.PipelineBuild) error {
	now := time.Now().Unix()

	if err := e.store.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", step.ID).
		Updates(map[string]interface{}{
			"status":     model.StepStatusSuccess,
			"exit_code":  0,
			"finished":   now,
			"duration":   now - step.Started,
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update step success: %w", err)
	}

	e.publishExitCode(ctx, step.ID, 0)

	e.updateWorkflowStatus(ctx, step.WorkflowID)
	e.checkAndActivateApprovalSteps(ctx, build.ID)
	e.updateBuildStatusIfAllWorkflowsDone(ctx, build.ID)

	return nil
}

func (e *Executor) finishStepWithExitError(ctx context.Context, step *model.Step, build *model.PipelineBuild, exitCode int, runErr error) error {
	now := time.Now().Unix()

	if err := e.store.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", step.ID).
		Updates(map[string]interface{}{
			"status":     model.StepStatusFailure,
			"exit_code":  exitCode,
			"error":      truncateError(runErr),
			"finished":   now,
			"duration":   now - step.Started,
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update step failure: %w", err)
	}

	e.publishExitCode(ctx, step.ID, exitCode)

	e.updateWorkflowStatus(ctx, step.WorkflowID)
	e.checkAndActivateApprovalSteps(ctx, build.ID)
	e.updateBuildStatusIfAllWorkflowsDone(ctx, build.ID)

	return nil
}

func (e *Executor) finishStepWithError(ctx context.Context, step *model.Step, build *model.PipelineBuild, runErr error) error {
	now := time.Now().Unix()

	if err := e.store.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", step.ID).
		Updates(map[string]interface{}{
			"status":     model.StepStatusError,
			"error":      truncateError(runErr),
			"finished":   now,
			"duration":   now - step.Started,
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update step error: %w", err)
	}

	e.publishExitCode(ctx, step.ID, -1)

	e.updateWorkflowStatus(ctx, step.WorkflowID)
	e.checkAndActivateApprovalSteps(ctx, build.ID)
	e.updateBuildStatusIfAllWorkflowsDone(ctx, build.ID)

	return nil
}

func (e *Executor) publishExitCode(ctx context.Context, stepID int64, exitCode int) {
	if e.logs == nil {
		return
	}

	entry := &model.LogEntry{
		StepID: stepID,
		Time:   time.Now().Unix(),
		Line:   0,
		Data:   []byte(fmt.Sprintf("%d", exitCode)),
		Type:   model.LogEntryExitCode,
	}

	if err := e.logs.Append(ctx, []*model.LogEntry{entry}); err != nil {
		log.Warn().Int64("step_id", stepID).Err(err).Msg("Append exit code log failed")
	}
	e.logs.Publish(stepID, entry)
}

func (e *Executor) streamLogs(ctx context.Context, step *model.Step, reader io.ReadCloser, done chan struct{}) {
	defer close(done)
	defer reader.Close()

	if e.logs == nil {
		// 读取以避免阻塞
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
		}
		return
	}

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	line := 0
	batch := make([]*model.LogEntry, 0, 64)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := e.logs.Append(ctx, batch); err != nil {
			log.Warn().Int64("step_id", step.ID).Err(err).Msg("Append logs failed")
		}
		for _, entry := range batch {
			e.logs.Publish(step.ID, entry)
		}
		batch = batch[:0]
	}

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			flush()
			return
		default:
		}

		line++
		text := scanner.Text()
		entry := &model.LogEntry{
			StepID: step.ID,
			Time:   time.Now().Unix(),
			Line:   line,
			Data:   []byte(text),
			Type:   model.LogEntryStdout,
		}
		batch = append(batch, entry)

		if len(batch) >= 64 {
			flush()
		}
	}

	if err := scanner.Err(); err != nil {
		log.Warn().Int64("step_id", step.ID).Err(err).Msg("Scan step log failed")
	}

	flush()
}

func (e *Executor) newBackend() (backend.Backend, error) {
	switch strings.ToLower(e.opts.BackendType) {
	case "docker":
		return backend.NewDockerBackend(), nil
	case "local":
		return backend.NewLocalBackend(), nil
	default:
		log.Warn().
			Str("backend", e.opts.BackendType).
			Msg("Unknown backend, falling back to local")
		return backend.NewLocalBackend(), nil
	}
}

func (e *Executor) appendLogMessage(ctx context.Context, stepID int64, message string, entryType model.LogEntryType) {
	if e.logs == nil || stepID == 0 || message == "" {
		return
	}

	entry := &model.LogEntry{
		StepID: stepID,
		Time:   time.Now().Unix(),
		Line:   0,
		Data:   []byte(message),
		Type:   entryType,
	}

	if err := e.logs.Append(ctx, []*model.LogEntry{entry}); err != nil {
		log.Warn().Int64("step_id", stepID).Err(err).Msg("Append log message failed")
		return
	}
	e.logs.Publish(stepID, entry)
}

func truncateError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 2048 {
		return msg[:2048]
	}
	return msg
}

func extractDockerSettings(settings map[string]interface{}) ([]string, bool) {
	if settings == nil {
		return nil, false
	}

	var volumes []string
	if v, ok := settings["volumes"]; ok {
		switch vv := v.(type) {
		case []string:
			volumes = append(volumes, vv...)
		case []interface{}:
			for _, item := range vv {
				if str, ok := item.(string); ok {
					volumes = append(volumes, str)
				}
			}
		case string:
			if vv != "" {
				volumes = append(volumes, vv)
			}
		}
	}

	privileged := false
	if v, ok := settings["privileged"]; ok {
		if b, ok := v.(bool); ok {
			privileged = b
		}
	}

	return volumes, privileged
}

func loadEnvFile(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	vars := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			if key != "" {
				vars[key] = value
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return vars, nil
}

var slugRegex = regexp.MustCompile(`[^A-Za-z0-9]+`)

func slugify(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	slug := slugRegex.ReplaceAllString(name, "_")
	slug = strings.Trim(slug, "_")
	return strings.ToLower(slug)
}

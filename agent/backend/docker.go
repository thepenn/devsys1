package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	regtypes "github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
)

// DockerBackend Docker 后端实现（参考 Woodpecker 架构）
type DockerBackend struct {
	client     *client.Client
	containers sync.Map // map[stepUUID]containerInfo
}

// containerInfo 容器信息
type containerInfo struct {
	id     string
	reader io.ReadCloser
	ctx    context.Context
	cancel context.CancelFunc
}

// NewDockerBackend 创建 Docker 后端
func NewDockerBackend() Backend {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Docker client")
	}

	return &DockerBackend{
		client: cli,
	}
}

// StartStep 启动步骤（统一入口）
func (d *DockerBackend) StartStep(ctx context.Context, step *Step) error {
	log.Info().
		Str("step_uuid", step.UUID).
		Str("step_name", step.Name).
		Str("step_type", string(step.Type)).
		Str("image", step.Image).
		Msg("Starting step")

	// 拉取镜像
	dockerAuths := collectDockerAuth(step.Environment)
	if err := d.pullImage(ctx, step.Image, dockerAuths); err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}

	// 根据步骤类型构建命令
	commands := d.buildCommands(step)

	// 构建环境变量
	env := make([]string, 0, len(step.Environment))
	for k, v := range step.Environment {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	// 将 settings 转换为环境变量（Woodpecker 插件模式）
	if step.Settings != nil {
		log.Debug().
			Str("step_uuid", step.UUID).
			Int("env_count_before", len(env)).
			Msg("Converting settings to env vars")
		d.convertSettingsToEnv(step.Settings, "PLUGIN_", &env)
		log.Debug().
			Str("step_uuid", step.UUID).
			Int("env_count_after", len(env)).
			Msg("Settings converted to env vars")
	}

	// 创建容器配置
	var containerConfig *container.Config

	// 判断是否为 Woodpecker 插件模式
	if len(commands) == 0 {
		log.Debug().
			Str("step_uuid", step.UUID).
			Msg("Plugin mode: using image native entrypoint")

		containerConfig = &container.Config{
			Image:        step.Image,
			Env:          env,
			WorkingDir:   "/workspace",
			AttachStdout: true,
			AttachStderr: true,
		}
	} else {
		// 有 commands，使用 shell 模式
		log.Debug().
			Str("step_uuid", step.UUID).
			Int("commands_count", len(commands)).
			Msg("Command mode: using shell execution")

		script := d.buildScript(commands)
		containerConfig = &container.Config{
			Image:        step.Image,
			Entrypoint:   []string{"/bin/sh", "-c"},
			Cmd:          []string{script},
			Env:          env,
			WorkingDir:   "/workspace",
			AttachStdout: true,
			AttachStderr: true,
		}
	}

	// 创建主机配置
	binds := []string{fmt.Sprintf("%s:/workspace", step.Workspace)}
	if len(step.Volumes) > 0 {
		binds = append(binds, step.Volumes...)
	}

	hostConfig := &container.HostConfig{
		Binds:      binds,
		AutoRemove: false,
		Privileged: step.Privileged,
	}

	// 创建容器
	resp, err := d.client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return fmt.Errorf("failed to create container: %w", err)
	}

	containerID := resp.ID
	log.Debug().Str("container_id", containerID).Str("step_uuid", step.UUID).Msg("Container created")

	// 启动容器
	if err := d.client.ContainerStart(ctx, containerID, container.StartOptions{}); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	// 获取日志流
	logReader, err := d.client.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: false,
	})
	if err != nil {
		return fmt.Errorf("failed to get container logs: %w", err)
	}

	stepCtx, cancel := context.WithCancel(ctx)

	d.containers.Store(step.UUID, &containerInfo{
		id:     containerID,
		reader: logReader,
		ctx:    stepCtx,
		cancel: cancel,
	})

	log.Info().
		Str("container_id", containerID).
		Str("step_uuid", step.UUID).
		Msg("Step started successfully")

	return nil
}

// TailStep 获取步骤日志流（返回 io.ReadCloser）
func (d *DockerBackend) TailStep(ctx context.Context, step *Step) (io.ReadCloser, error) {
	info, ok := d.containers.Load(step.UUID)
	if !ok {
		return nil, fmt.Errorf("container not found for step %s", step.UUID)
	}

	containerInfo := info.(*containerInfo)

	rc, wc := io.Pipe()

	go func() {
		defer wc.Close()
		defer containerInfo.reader.Close()

		_, _ = stdcopy.StdCopy(wc, wc, containerInfo.reader)
	}()

	return rc, nil
}

// WaitStep 等待步骤完成
func (d *DockerBackend) WaitStep(ctx context.Context, step *Step) (*State, error) {
	info, ok := d.containers.Load(step.UUID)
	if !ok {
		return nil, fmt.Errorf("container not found for step %s", step.UUID)
	}

	containerInfo := info.(*containerInfo)

	statusCh, errCh := d.client.ContainerWait(containerInfo.ctx, containerInfo.id, container.WaitConditionNotRunning)

	state := &State{
		Exited: true,
	}

	select {
	case err := <-errCh:
		if err != nil {
			state.Error = err
			state.ExitCode = 1
		}
	case status := <-statusCh:
		state.ExitCode = int(status.StatusCode)
		if status.Error != nil {
			state.Error = fmt.Errorf("%s", status.Error.Message)
		}
	case <-containerInfo.ctx.Done():
		log.Warn().Str("container_id", containerInfo.id).Msg("Context cancelled, stopping container")

		stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer stopCancel()

		timeout := 5
		if err := d.client.ContainerStop(stopCtx, containerInfo.id, container.StopOptions{Timeout: &timeout}); err != nil {
			log.Error().Err(err).Str("container_id", containerInfo.id).Msg("Failed to stop container")
		}

		state.Error = context.Canceled
		state.ExitCode = 137
	}

	log.Info().
		Str("container_id", containerInfo.id).
		Str("step_uuid", step.UUID).
		Int("exit_code", state.ExitCode).
		Msg("Step completed")

	return state, state.Error
}

// DestroyStep 销毁步骤
func (d *DockerBackend) DestroyStep(ctx context.Context, step *Step) error {
	info, ok := d.containers.Load(step.UUID)
	if !ok {
		return nil
	}

	containerInfo := info.(*containerInfo)
	containerInfo.cancel()

	if err := d.client.ContainerRemove(context.Background(), containerInfo.id, container.RemoveOptions{Force: true, RemoveVolumes: true}); err != nil {
		log.Error().Err(err).Str("container_id", containerInfo.id).Msg("Failed to remove container")
	}

	d.containers.Delete(step.UUID)
	return nil
}

// pullImage 拉取镜像
func (d *DockerBackend) pullImage(ctx context.Context, imageName string, auths []dockerAuth) error {
	opts := image.PullOptions{}
	registry := registryFromImage(imageName)

	if registry != "" {
		if cred := matchDockerAuth(registry, auths); cred != nil {
			authConfig := regtypes.AuthConfig{
				Username:      cred.username,
				Password:      cred.password,
				ServerAddress: cred.registry,
			}
			if encoded, err := json.Marshal(authConfig); err == nil {
				opts.RegistryAuth = base64.StdEncoding.EncodeToString(encoded)
				log.Debug().
					Str("registry", cred.registry).
					Str("image", imageName).
					Msg("Using registry credentials for image pull")
			} else {
				log.Warn().Err(err).Msg("Failed to marshal docker auth config")
			}
		}
	}

	log.Info().Str("image", imageName).Msg("Pulling Docker image")

	reader, err := d.client.ImagePull(ctx, imageName, opts)
	if err != nil {
		return err
	}
	defer reader.Close()

	_, err = io.Copy(io.Discard, reader)
	return err
}

func (d *DockerBackend) buildCommands(step *Step) []string {
	switch step.Type {
	case model.StepTypeClone:
		return step.Commands
	case model.StepTypeCommand:
		return step.Commands
	case model.StepTypePlugin:
		return step.Commands
	default:
		log.Warn().Str("step_type", string(step.Type)).Msg("Unknown step type, using commands as-is")
		return step.Commands
	}
}

func (d *DockerBackend) buildScript(commands []string) string {
	if len(commands) == 0 {
		return "echo 'No commands to execute'"
	}

	scriptParts := make([]string, 0, len(commands)+1)
	scriptParts = append(scriptParts, "set -ex")
	scriptParts = append(scriptParts, commands...)

	return strings.Join(scriptParts, "\n")
}

func isGitProgressLine(line string) bool {
	gitProgressKeywords := []string{
		"remote: Counting objects:",
		"remote: Compressing objects:",
		"remote: Total",
		"Receiving objects:",
		"Resolving deltas:",
		"remote: Enumerating objects:",
		"remote: Finding sources:",
	}

	trimmed := strings.TrimSpace(line)

	if trimmed == "" {
		return true
	}

	for _, keyword := range gitProgressKeywords {
		if strings.Contains(trimmed, keyword) {
			return true
		}
	}

	return false
}

func (d *DockerBackend) convertSettingsToEnv(settings map[string]interface{}, prefix string, env *[]string) {
	for key, value := range settings {
		if key == "volumes" || key == "privileged" || key == "secrets" {
			continue
		}

		envKey := prefix + strings.ToUpper(key)

		var envValue string
		switch v := value.(type) {
		case string:
			envValue = v
		case []string:
			envValue = strings.Join(v, ",")
		case []interface{}:
			strValues := make([]string, 0, len(v))
			for _, item := range v {
				strValues = append(strValues, fmt.Sprintf("%v", item))
			}
			envValue = strings.Join(strValues, ",")
		case bool:
			if v {
				envValue = "true"
			} else {
				envValue = "false"
			}
		case int, int64, float64:
			envValue = fmt.Sprintf("%v", v)
		default:
			envValue = fmt.Sprintf("%v", v)
		}

		*env = append(*env, fmt.Sprintf("%s=%s", envKey, envValue))

		log.Debug().
			Str("key", envKey).
			Str("value", envValue).
			Msg("Converted setting to env var")
	}
}

type dockerAuth struct {
	registry string
	username string
	password string
}

func collectDockerAuth(env map[string]string) []dockerAuth {
	creds := map[string]*dockerAuth{}
	for key, value := range env {
		switch {
		case strings.HasSuffix(key, "_DOCKER_REGISTRY"):
			prefix := strings.TrimSuffix(key, "_DOCKER_REGISTRY")
			entry := ensureDockerAuth(creds, prefix)
			entry.registry = normalizeRegistry(value)
		case strings.HasSuffix(key, "_DOCKER_USERNAME"):
			prefix := strings.TrimSuffix(key, "_DOCKER_USERNAME")
			entry := ensureDockerAuth(creds, prefix)
			entry.username = value
		case strings.HasSuffix(key, "_DOCKER_PASSWORD"):
			prefix := strings.TrimSuffix(key, "_DOCKER_PASSWORD")
			entry := ensureDockerAuth(creds, prefix)
			entry.password = value
		}
	}

	result := make([]dockerAuth, 0, len(creds))
	for _, entry := range creds {
		if entry.registry != "" && entry.username != "" && entry.password != "" {
			result = append(result, *entry)
		}
	}
	return result
}

func ensureDockerAuth(creds map[string]*dockerAuth, prefix string) *dockerAuth {
	if entry, ok := creds[prefix]; ok {
		return entry
	}
	entry := &dockerAuth{}
	creds[prefix] = entry
	return entry
}

func normalizeRegistry(registry string) string {
	registry = strings.TrimSpace(registry)
	registry = strings.TrimPrefix(registry, "https://")
	registry = strings.TrimPrefix(registry, "http://")
	return strings.TrimSuffix(registry, "/")
}

func registryFromImage(imageName string) string {
	parts := strings.Split(imageName, "/")
	if len(parts) < 2 {
		return ""
	}
	candidate := parts[0]
	if strings.Contains(candidate, ".") || strings.Contains(candidate, ":") {
		return normalizeRegistry(candidate)
	}
	return ""
}

func matchDockerAuth(registry string, auths []dockerAuth) *dockerAuth {
	if registry == "" {
		return nil
	}
	normalized := normalizeRegistry(registry)
	for i := range auths {
		if normalizeRegistry(auths[i].registry) == normalized {
			return &auths[i]
		}
	}
	return nil
}

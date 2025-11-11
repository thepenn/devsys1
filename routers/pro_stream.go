package routers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/rs/zerolog/log"

	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/services"
)

type streamRouter struct {
	services *services.Services
}

func NewStreamRouter(services *services.Services) *streamRouter {
	return &streamRouter{
		services: services,
	}
}

func (s *streamRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	ws := register("/stream")
	ws.Consumes(restful.MIME_JSON).
		Produces("text/event-stream")

	// SSE 日志流
	ws.Route(ws.GET("/logs/{stepId}").
		To(s.streamStepLogs).
		Doc("Stream step logs using Server-Sent Events").
		Metadata("tags", tags).
		Param(ws.PathParameter("stepId", "step ID").DataType("integer")).
		Returns(http.StatusOK, "OK", nil))

	// SSE Build 状态更新流
	ws.Route(ws.GET("/builds/{buildId}").
		To(s.streamBuildStatus).
		Doc("Stream build status updates using Server-Sent Events").
		Metadata("tags", tags).
		Param(ws.PathParameter("buildId", "build ID").DataType("integer")).
		Returns(http.StatusOK, "OK", nil))

	return []*restful.WebService{ws}
}

// streamStepLogs 使用 SSE 流式传输步骤日志（参考 Woodpecker）
func (s *streamRouter) streamStepLogs(req *restful.Request, resp *restful.Response) {
	// 设置 SSE 响应头
	resp.AddHeader("Content-Type", "text/event-stream")
	resp.AddHeader("Cache-Control", "no-cache")
	resp.AddHeader("Connection", "keep-alive")
	resp.AddHeader("X-Accel-Buffering", "no")

	// 获取 step ID
	stepIDStr := req.PathParameter("stepId")
	stepID, err := strconv.ParseInt(stepIDStr, 10, 64)
	if err != nil {
		log.Error().Err(err).Str("step_id", stepIDStr).Msg("Invalid step ID")
		io.WriteString(resp, "event: error\ndata: invalid step id\n\n")
		resp.Flush()
		return
	}

	// 查询 step
	step, err := s.services.Steps.Find(req.Request.Context(), &model.StepFindOptions{
		ID: fmt.Sprintf("%d", stepID),
	})
	if err != nil {
		log.Error().Err(err).Int64("step_id", stepID).Msg("Step not found")
		io.WriteString(resp, "event: error\ndata: step not found\n\n")
		resp.Flush()
		return
	}

	// 发送初始 ping
	io.WriteString(resp, ": ping\n\n")
	resp.Flush()

	log.Debug().
		Int64("step_id", stepID).
		Str("step_name", step.Name).
		Msg("Log stream: connection opened")

	ctx, cancel := context.WithCancel(req.Request.Context())
	defer func() {
		cancel()
		log.Debug().Int64("step_id", stepID).Msg("Log stream: connection closed")
	}()

	// 创建日志通道
	logChan := make(chan *model.LogEntry, 100)
	errChan := make(chan error, 1)

	// 启动日志订阅
	go func() {
		defer close(logChan)
		defer close(errChan)

		// 订阅实时日志
		if err := s.services.Logs.Subscribe(ctx, step.ID, logChan); err != nil {
			log.Error().Err(err).Int64("step_id", stepID).Msg("Failed to subscribe to logs")
			errChan <- err
			return
		}
	}()

	// 事件 ID 计数器
	eventID := 1

	// 心跳定时器
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// 流式传输日志
	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			// 发送心跳
			io.WriteString(resp, ": ping\n\n")
			resp.Flush()

		case err := <-errChan:
			if err != nil {
				io.WriteString(resp, fmt.Sprintf("event: error\ndata: %s\n\n", err.Error()))
				resp.Flush()
			}
			return

		case entry, ok := <-logChan:
			if !ok {
				// 通道关闭，日志传输完成
				io.WriteString(resp, "event: end\ndata: eof\n\n")
				resp.Flush()
				return
			}

			// 序列化日志条目
			data, err := json.Marshal(entry)
			if err != nil {
				log.Error().Err(err).Msg("Failed to marshal log entry")
				continue
			}

			// 发送 SSE 事件
			io.WriteString(resp, fmt.Sprintf("id: %d\n", eventID))
			io.WriteString(resp, "event: log\n")
			io.WriteString(resp, fmt.Sprintf("data: %s\n\n", string(data)))
			resp.Flush()

			eventID++
		}
	}
}

// streamBuildStatus 使用 SSE 流式传输 Build 状态更新
func (s *streamRouter) streamBuildStatus(req *restful.Request, resp *restful.Response) {
	// 设置 SSE 响应头
	resp.AddHeader("Content-Type", "text/event-stream")
	resp.AddHeader("Cache-Control", "no-cache")
	resp.AddHeader("Connection", "keep-alive")
	resp.AddHeader("X-Accel-Buffering", "no")

	// 获取 build ID
	buildIDStr := req.PathParameter("buildId")
	buildID, err := strconv.ParseInt(buildIDStr, 10, 64)
	if err != nil {
		log.Error().Err(err).Str("build_id", buildIDStr).Msg("Invalid build ID")
		io.WriteString(resp, "event: error\ndata: invalid build id\n\n")
		resp.Flush()
		return
	}

	// 发送初始 ping
	io.WriteString(resp, ": ping\n\n")
	resp.Flush()

	log.Debug().
		Int64("build_id", buildID).
		Msg("Build status stream: connection opened")

	ctx, cancel := context.WithCancel(req.Request.Context())
	defer func() {
		cancel()
		log.Debug().Int64("build_id", buildID).Msg("Build status stream: connection closed")
	}()

	// 心跳定时器
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// 轮询定时器（每2秒检查一次状态变化）
	pollTicker := time.NewTicker(2 * time.Second)
	defer pollTicker.Stop()

	// 上次发送的状态
	var lastBuildStatus model.PipelineStatus
	var lastWorkflows []*model.Workflow

	// 发送初始状态（GetBuild 已经通过 Preload 加载了 Workflows 和 Steps）
	build, err := s.services.Pipelines.GetBuild(ctx, buildID)
	if err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Build not found")
		io.WriteString(resp, "event: error\ndata: build not found\n\n")
		resp.Flush()
		return
	}
	lastBuildStatus = build.Status
	lastWorkflows = build.Workflows

	// 发送初始状态
	data, _ := json.Marshal(map[string]interface{}{
		"build":     build,
		"workflows": build.Workflows,
	})
	io.WriteString(resp, "event: build\n")
	io.WriteString(resp, fmt.Sprintf("data: %s\n\n", string(data)))
	resp.Flush()

	// 流式传输状态更新
	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			// 发送心跳
			io.WriteString(resp, ": ping\n\n")
			resp.Flush()

		case <-pollTicker.C:
			// 检查状态变化（GetBuild 已经通过 Preload 加载了 Workflows 和 Steps）
			build, err := s.services.Pipelines.GetBuild(ctx, buildID)
			if err != nil {
				continue
			}

			// 检查是否有变化
			hasChange := build.Status != lastBuildStatus
			if !hasChange && len(build.Workflows) == len(lastWorkflows) {
				// 检查 workflow 状态是否变化
				for i := range build.Workflows {
					if i < len(lastWorkflows) {
						if build.Workflows[i].Status != lastWorkflows[i].Status {
							hasChange = true
							break
						}
					}
				}
			} else {
				hasChange = true
			}

			if hasChange {
				// 发送状态更新
				data, _ := json.Marshal(map[string]interface{}{
					"build":     build,
					"workflows": build.Workflows,
				})
				io.WriteString(resp, "event: build\n")
				io.WriteString(resp, fmt.Sprintf("data: %s\n\n", string(data)))
				resp.Flush()

				lastBuildStatus = build.Status
				lastWorkflows = build.Workflows
			}

			// 如果 build 已完成，关闭连接
			if build.Status != model.PipelineStatusRunning &&
				build.Status != model.PipelineStatusPending &&
				build.Status != model.PipelineStatusWaitingApproval {
				io.WriteString(resp, "event: end\ndata: eof\n\n")
				resp.Flush()
				return
			}
		}
	}
}

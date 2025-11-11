package queue

import (
	"context"
	"errors"
	"fmt"

	"github.com/kuzane/devops/model"
)

var (
	// ErrCancel 任务被取消
	ErrCancel = errors.New("queue: task canceled")

	// ErrNotFound 任务未找到
	ErrNotFound = errors.New("queue: task not found")

	// ErrAgentMismatch 任务分配给了不同的 Agent
	ErrAgentMismatch = errors.New("queue: task assigned to different agent")
)

// FilterFn 过滤函数，用于 Agent 拉取任务时过滤
// 返回 (是否匹配, 匹配分数)，分数越高优先级越高
type FilterFn func(*model.Task) (bool, int)

// Queue 任务队列接口
type Queue interface {
	// PushAtOnce 批量推送任务到队列
	PushAtOnce(ctx context.Context, tasks []*model.Task) error

	// Poll Agent 拉取任务
	Poll(ctx context.Context, agentID int64, filter FilterFn) (*model.Task, error)

	// Extend 延长任务执行时间（心跳）
	Extend(ctx context.Context, agentID int64, taskID string) error

	// Done 标记任务完成
	Done(ctx context.Context, taskID string, exitStatus model.TaskStatus) error

	// Error 标记任务失败
	Error(ctx context.Context, taskID string, err error) error

	// ErrorAtOnce 批量标记任务失败
	ErrorAtOnce(ctx context.Context, taskIDs []string, err error) error

	// EvictAtOnce 批量从队列中移除任务
	EvictAtOnce(ctx context.Context, taskIDs []string) error

	// Wait 等待任务完成
	Wait(ctx context.Context, taskID string) error

	// Info 获取队列信息
	Info(ctx context.Context) *model.QueueInfo

	// Pause 暂停队列（不分发新任务）
	Pause()

	// Resume 恢复队列
	Resume()

	// KickAgentWorkers 踢掉指定 Agent 的所有 Worker
	KickAgentWorkers(agentID int64)
}

// Config 队列配置
type Config struct {
	Store interface{} // 存储接口（用于持久化）
}

// New 创建队列
func New(ctx context.Context, config Config) (Queue, error) {
	// 默认使用内存队列
	return NewMemoryQueue(ctx), nil
}

// DefaultFilter 默认过滤器（不过滤）
func DefaultFilter(task *model.Task) (bool, int) {
	return true, 0
}

// LabelFilter 基于标签的过滤器
func LabelFilter(agentLabels map[string]string) FilterFn {
	return func(task *model.Task) (bool, int) {
		if len(task.Labels) == 0 {
			return true, 0 // 任务没有标签要求，任何 Agent 都可以执行
		}

		score := 0
		for key, value := range task.Labels {
			if agentValue, ok := agentLabels[key]; ok {
				if agentValue == value {
					score++ // 标签匹配，增加分数
				} else {
					return false, 0 // 标签不匹配，不能执行
				}
			} else {
				return false, 0 // Agent 缺少必需的标签
			}
		}

		return true, score
	}
}

// CompositeFilter 组合多个过滤器
func CompositeFilter(filters ...FilterFn) FilterFn {
	return func(task *model.Task) (bool, int) {
		totalScore := 0
		for _, filter := range filters {
			match, score := filter(task)
			if !match {
				return false, 0
			}
			totalScore += score
		}
		return true, totalScore
	}
}

// UpdateTaskDependencies 更新依赖任务的状态
// 当一个任务完成时，需要更新依赖它的任务的 DepStatus
func UpdateTaskDependencies(ctx context.Context, q Queue, completedTaskID string, status model.TaskStatus) error {
	info := q.Info(ctx)

	// 查找所有等待依赖的任务
	for _, task := range info.WaitingOnDeps {
		// 检查是否依赖已完成的任务
		for _, depID := range task.Dependencies {
			if depID == completedTaskID {
				// 更新依赖状态
				if task.DepStatus == nil {
					task.DepStatus = make(map[string]string)
				}
				task.DepStatus[depID] = string(status)

				// 检查是否所有依赖都已满足
				if task.ShouldRun() {
					// 可以运行了，从 WaitingOnDeps 移到 Pending
					// 这个逻辑在 MemoryQueue 内部处理
				}
			}
		}
	}

	return nil
}

// BuildTaskID 构建任务 ID
func BuildTaskID(pipelineID, workflowID, stepID int64) string {
	return fmt.Sprintf("%d-%d-%d", pipelineID, workflowID, stepID)
}

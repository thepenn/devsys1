package backend

import (
	"context"
	"io"

	"github.com/kuzane/devops/model"
)

// LogCallback 日志回调函数
type LogCallback func(line string)

// Backend 执行后端接口（参考 Woodpecker 设计）
type Backend interface {
	// StartStep 启动步骤（统一入口，根据 StepType 自动分发）
	StartStep(ctx context.Context, step *Step) error

	// TailStep 获取步骤日志流（返回 io.ReadCloser）
	TailStep(ctx context.Context, step *Step) (io.ReadCloser, error)

	// WaitStep 等待步骤完成
	WaitStep(ctx context.Context, step *Step) (*State, error)

	// DestroyStep 销毁步骤
	DestroyStep(ctx context.Context, step *Step) error
}

// Step 步骤配置（统一配置，包含所有类型步骤的信息）
type Step struct {
	UUID        string                 // 步骤唯一标识
	Type        model.StepType         // 步骤类型
	Name        string                 // 步骤名称
	Image       string                 // 镜像
	Commands    []string               // 执行命令
	Environment map[string]string      // 环境变量
	Workspace   string                 // 工作目录
	Settings    map[string]interface{} // 插件设置或其他配置
	Volumes     []string               // 卷挂载
	Privileged  bool                   // 是否特权模式
}

// State 步骤执行状态
type State struct {
	ExitCode  int   // 退出码
	Exited    bool  // 是否已退出
	OOMKilled bool  // 是否因 OOM 被杀
	Error     error // 错误信息
}

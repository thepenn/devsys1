package backend

import (
	"context"
	"fmt"
	"io"
)

// LocalBackend 本地后端实现（占位，暂未实现）
type LocalBackend struct{}

// NewLocalBackend 创建本地后端
func NewLocalBackend() Backend {
	return &LocalBackend{}
}

// StartStep 启动步骤
func (l *LocalBackend) StartStep(ctx context.Context, step *Step) error {
	return fmt.Errorf("local backend not implemented yet")
}

// TailStep 获取步骤日志流
func (l *LocalBackend) TailStep(ctx context.Context, step *Step) (io.ReadCloser, error) {
	return nil, fmt.Errorf("local backend not implemented yet")
}

// WaitStep 等待步骤完成
func (l *LocalBackend) WaitStep(ctx context.Context, step *Step) (*State, error) {
	return nil, fmt.Errorf("local backend not implemented yet")
}

// DestroyStep 销毁步骤
func (l *LocalBackend) DestroyStep(ctx context.Context, step *Step) error {
	return nil
}

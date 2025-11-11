package services

import (
	"context"
	"fmt"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"golang.org/x/crypto/bcrypt"
)

// User 用户服务接口
type User interface {
	UpdateProfile(ctx context.Context, userID string, req *model.UserRequest) error
	ChangePassword(ctx context.Context, userID string, req *model.ChangePasswordRequest) error
	ResetPassword(ctx context.Context, userID string, req *model.ResetPasswordRequest) error
}

// UserImpl 用户服务实现
type UserImpl struct {
	db    *store.DB
	rsa   RSAService
	users Users
}

// NewUserService 创建用户服务
func NewUserService(db *store.DB, rsa RSAService, users Users) User {
	return &UserImpl{
		db:    db,
		rsa:   rsa,
		users: users,
	}
}

// UpdateProfile 更新用户个人信息
func (u *UserImpl) UpdateProfile(ctx context.Context, userID string, req *model.UserRequest) error {
	// 查找用户
	user, err := u.users.Find(ctx, &model.UserFindOptions{ID: userID})
	if err != nil {
		return fmt.Errorf("用户不存在: %v", err)
	}

	// 更新允许修改的字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Description != "" {
		user.Description = req.Description
	}

	// 使用 Users 服务的 Update 方法更新
	if err := u.users.Update(ctx, user, "nickname", "email", "phone", "description"); err != nil {
		return fmt.Errorf("更新用户信息失败: %v", err)
	}

	return nil
}

// ChangePassword 修改用户密码
func (u *UserImpl) ChangePassword(ctx context.Context, userID string, req *model.ChangePasswordRequest) error {
	// 查找用户
	user, err := u.users.Find(ctx, &model.UserFindOptions{ID: userID})
	if err != nil {
		return fmt.Errorf("用户不存在: %v", err)
	}

	// 验证旧密码
	decryptedOldPassword, err := u.rsa.Decrypt(req.OldPassword)
	if err != nil {
		return fmt.Errorf("旧密码解密失败: %v", err)
	}

	// 验证旧密码是否正确
	if !u.verifyPassword(user.Password, decryptedOldPassword) {
		return fmt.Errorf("旧密码错误")
	}

	// 设置新密码（Users 服务会自动处理密码哈希）
	user.Password = req.NewPassword

	// 使用 Users 服务的 Update 方法更新密码
	if err := u.users.Update(ctx, user, "password"); err != nil {
		return fmt.Errorf("更新密码失败: %v", err)
	}

	return nil
}

// ResetPassword 重置用户密码（管理员功能）
func (u *UserImpl) ResetPassword(ctx context.Context, userID string, req *model.ResetPasswordRequest) error {
	// 查找用户
	user, err := u.users.Find(ctx, &model.UserFindOptions{ID: userID})
	if err != nil {
		return fmt.Errorf("用户不存在: %v", err)
	}

	// 设置新密码（Users 服务会自动处理密码哈希）
	user.Password = req.NewPassword

	// 使用 Users 服务的 Update 方法更新密码
	if err := u.users.Update(ctx, user, "password"); err != nil {
		return fmt.Errorf("重置密码失败: %v", err)
	}

	return nil
}

func (u *UserImpl) verifyPassword(hashedPassword, plainPassword string) bool {
	// 使用 bcrypt 验证密码
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

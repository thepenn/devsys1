package routers

import (
	"context"
	"fmt"
	"net/http"

	restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/rs/zerolog/log"

	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware"
	"github.com/kuzane/devops/routers/middleware/session"
	"github.com/kuzane/devops/services"
)

// UserRouter 用户认证路由
type UserRouter struct {
	services *services.Services
}

// NewUserRouter 创建用户认证路由
func NewUserRouter(services *services.Services) *UserRouter {
	return &UserRouter{
		services: services,
	}
}

// Router 注册用户认证路由
func (u *UserRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	var webServices []*restful.WebService

	// 认证相关路由（不需要认证）
	loginWs := register("").Path("/login")
	loginWs.Route(loginWs.POST("").To(u.login).Doc("用户登录").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Reads(model.LoginRequest{}).
		Returns(200, "OK", model.LoginResponse{}).
		Returns(401, "Unauthorized", nil).
		Returns(500, "Internal Server Error", nil))

	logoutWs := register("").Path("/logout")
	logoutWs.Route(logoutWs.POST("").To(u.logout).Doc("用户登出").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Returns(200, "OK", map[string]string{"message": "登出成功"}).
		Returns(500, "Internal Server Error", nil))

	// 用户信息路由
	userWs := register("/sys/user")

	userWs.Route(userWs.POST("/refresh").To(u.refreshToken).Doc("刷新令牌").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Reads(map[string]string{"refresh_token": "string"}).
		Returns(200, "OK", model.TokenResponse{}).
		Returns(401, "Unauthorized", nil).
		Returns(500, "Internal Server Error", nil))

	userWs.Route(userWs.PUT("/profile").To(u.updateProfile).Doc("更新用户信息").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Reads(model.UserRequest{}).
		Returns(200, "OK", model.User{}).
		Returns(400, "Bad Request", nil).
		Returns(401, "Unauthorized", nil).
		Returns(500, "Internal Server Error", nil))

	userWs.Route(userWs.POST("/change-password").To(u.changePassword).Doc("修改密码").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Reads(model.ChangePasswordRequest{}).
		Returns(200, "OK", map[string]string{"message": "密码修改成功"}).
		Returns(400, "Bad Request", nil).
		Returns(401, "Unauthorized", nil).
		Returns(500, "Internal Server Error", nil))

	userWs.Route(userWs.POST("/reset-password").To(u.resetPassword).Doc("重置密码").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Reads(model.ResetPasswordRequest{}).
		Returns(200, "OK", map[string]string{"message": "密码重置成功"}).
		Returns(400, "Bad Request", nil).
		Returns(401, "Unauthorized", nil).
		Returns(500, "Internal Server Error", nil))

	webServices = append(webServices, loginWs, logoutWs, userWs)
	return webServices
}

// login 用户登录
func (u *UserRouter) login(req *restful.Request, resp *restful.Response) {
	var loginReq model.LoginRequest
	if err := req.ReadEntity(&loginReq); err != nil {
		u.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 调用认证服务进行登录
	loginResp, err := u.services.Auth.Login(req.Request.Context(), &loginReq)
	if err != nil {
		u.writeError(resp, http.StatusUnauthorized, "登录失败", err)
		return
	}

	// 返回登录响应
	resp.WriteAsJson(loginResp)
}

// logout 用户登出
func (u *UserRouter) logout(req *restful.Request, resp *restful.Response) {
	// 获取当前用户
	user := session.GetUserFromContext(req)
	if user == nil {
		u.writeError(resp, http.StatusUnauthorized, "用户未登录", nil)
		return
	}

	// 调用认证服务进行登出
	if err := u.services.Auth.Logout(req.Request.Context(), user.ID); err != nil {
		u.writeError(resp, http.StatusInternalServerError, "登出失败", err)
		return
	}

	// 返回成功响应
	resp.WriteAsJson(map[string]string{"message": "登出成功"})
}

// refreshToken 刷新令牌
func (u *UserRouter) refreshToken(req *restful.Request, resp *restful.Response) {
	var refreshReq struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := req.ReadEntity(&refreshReq); err != nil {
		u.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 调用认证服务刷新令牌
	tokenResp, err := u.services.Auth.RefreshToken(req.Request.Context(), refreshReq.RefreshToken)
	if err != nil {
		u.writeError(resp, http.StatusUnauthorized, "令牌刷新失败", err)
		return
	}

	// 返回新的令牌
	resp.WriteAsJson(tokenResp)
}

// changePassword 修改密码
func (u *UserRouter) changePassword(req *restful.Request, resp *restful.Response) {
	// 获取当前用户
	user := session.GetUserFromContext(req)
	if user == nil {
		u.writeError(resp, http.StatusUnauthorized, "用户未登录", nil)
		return
	}

	var changeReq model.ChangePasswordRequest
	if err := req.ReadEntity(&changeReq); err != nil {
		u.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 调用用户服务修改密码
	if err := u.services.User.ChangePassword(req.Request.Context(), fmt.Sprintf("%d", user.ID), &changeReq); err != nil {
		u.writeError(resp, http.StatusInternalServerError, "密码修改失败", err)
		return
	}

	// 返回成功响应
	resp.WriteAsJson(map[string]string{"message": "密码修改成功"})
}

// resetPassword 重置密码
func (u *UserRouter) resetPassword(req *restful.Request, resp *restful.Response) {
	// 获取当前用户
	user := session.GetUserFromContext(req)
	if user == nil {
		u.writeError(resp, http.StatusUnauthorized, "用户未登录", nil)
		return
	}

	var resetReq model.ResetPasswordRequest
	if err := req.ReadEntity(&resetReq); err != nil {
		u.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 调用用户服务重置密码
	if err := u.services.User.ResetPassword(req.Request.Context(), fmt.Sprintf("%d", user.ID), &resetReq); err != nil {
		u.writeError(resp, http.StatusInternalServerError, "密码重置失败", err)
		return
	}

	// 返回成功响应
	resp.WriteAsJson(map[string]string{"message": "密码重置成功"})
}

// updateProfile 更新用户信息
func (u *UserRouter) updateProfile(req *restful.Request, resp *restful.Response) {
	// 获取当前用户
	user := session.GetUserFromContext(req)
	if user == nil {
		u.writeError(resp, http.StatusUnauthorized, "用户未登录", nil)
		return
	}

	var updateReq model.UserRequest
	if err := req.ReadEntity(&updateReq); err != nil {
		u.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 调用用户服务更新信息
	if err := u.services.User.UpdateProfile(req.Request.Context(), fmt.Sprintf("%d", user.ID), &updateReq); err != nil {
		u.writeError(resp, http.StatusInternalServerError, "更新用户信息失败", err)
		return
	}

	// 返回成功响应
	resp.WriteAsJson(map[string]string{"message": "用户信息更新成功"})
}

// getUserRoles 获取用户角色名称列表
func (u *UserRouter) getUserRoles(user *model.User) []string {
	var roles []string
	for _, role := range user.Roles {
		if role.Status {
			roles = append(roles, role.Name)
		}
	}
	return roles
}

// getUserPermissions 获取用户权限
func (u *UserRouter) getUserPermissions(ctx context.Context, user *model.User) []string {
	// 通过 RBAC 服务获取用户权限
	permissions, err := u.services.RBAC.GetUserPermissions(ctx, user.ID)
	if err != nil {
		// 如果获取权限失败，记录日志但不影响用户登录
		log.Error().Err(err).Msgf("获取用户权限失败: userID=%d", user.ID)
		return []string{}
	}
	return permissions
}

// writeError 写入错误响应
func (u *UserRouter) writeError(resp *restful.Response, statusCode int, message string, err error) {
	errorResp := map[string]interface{}{
		"error":   http.StatusText(statusCode),
		"message": message,
		"code":    statusCode,
	}
	if err != nil {
		errorResp["details"] = err.Error()
	}
	resp.WriteHeaderAndEntity(statusCode, errorResp)
}

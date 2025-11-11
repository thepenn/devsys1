package routers

import (
    "fmt"
    "net/http"
    "strings"
    
    restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
    "github.com/emicklei/go-restful/v3"
    
    "github.com/kuzane/devops/model"
    "github.com/kuzane/devops/routers/middleware"
    "github.com/kuzane/devops/services"
    "github.com/rs/zerolog/log"
)

type userRouter struct {
    services *services.Services
}

func (u *userRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
    userWs := register("/sys/users")
    kindName := "用户管理"
    
    // 用户列表
    userWs.Route(userWs.GET("").To(u.list).Doc("用户列表").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "sys_users_list").
        Metadata(RouteKindName, kindName).
        Returns(200, "OK", model.UserSet{}).
        Returns(500, "Internal Server Error", nil))
    
    // 创建用户
    userWs.Route(userWs.POST("").To(u.create).Doc("创建用户").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "sys_users_create").
        Metadata(RouteKindName, kindName).
        Reads(model.UserRequest{}).
        Returns(200, "OK", model.User{}).
        Returns(400, "Bad Request", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 更新用户
    userWs.Route(userWs.PUT("/{id}").To(u.update).Doc("更新用户").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "sys_users_update").
        Metadata(RouteKindName, kindName).
        Reads(model.UserRequest{}).
        Returns(200, "OK", model.User{}).
        Returns(400, "Bad Request", nil).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 删除用户
    userWs.Route(userWs.DELETE("/{id}").To(u.delete).Doc("删除用户").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "sys_users_delete").
        Metadata(RouteKindName, kindName).
        Returns(200, "OK", nil).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 用户详情
    userWs.Route(userWs.GET("/{id}").To(u.get).Doc("用户详情").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "sys_users_get").
        Metadata(RouteKindName, kindName).
        Returns(200, "OK", model.User{}).
        Returns(400, "Bad Request", nil).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    return []*restful.WebService{userWs}
}

func (u *userRouter) list(req *restful.Request, resp *restful.Response) {
    // 获取查询参数
    options := model.GetListOptions(req)
    ctx := req.Request.Context()
    
    // 调用服务
    userSet, err := u.services.Users.List(ctx, options)
    if err != nil {
        log.Error().Err(err).Msg("list users failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    // 查找之后可能涉及修改,然后需要配合返回Role Name List
    roles, err := u.services.Roles.NameList(ctx)
    if err != nil {
        log.Error().Err(err).Msg("list roles failed")
        resp.WriteError(http.StatusNotFound, err)
    }
    
    resp.WriteEntity(map[string]interface{}{
        "users": userSet,
        "roles": roles,
    })
}

func (u *userRouter) create(req *restful.Request, resp *restful.Response) {
    var userReq model.UserRequest
    if err := req.ReadEntity(&userReq); err != nil {
        log.Error().Err(err).Msg("read user request failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 转换为 User 模型
    user, err := userReq.Create()
    if err != nil {
        log.Error().Err(err).Msg("create user model failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 调用服务
    if err := u.services.Users.Create(req.Request.Context(), user); err != nil {
        log.Error().Err(err).Msg("create user failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(user)
}

func (u *userRouter) update(req *restful.Request, resp *restful.Response) {
    userID := req.PathParameter("id")
    
    var userReq model.UserRequest
    if err := req.ReadEntity(&userReq); err != nil {
        log.Error().Err(err).Msg("read user request failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 先查找用户
    user, err := u.services.Users.Find(req.Request.Context(), &model.UserFindOptions{ID: userID})
    if err != nil {
        log.Error().Err(err).Msg("find user failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    // 更新用户
    updatedUser, err := userReq.Update(user)
    if err != nil {
        log.Error().Err(err).Msg("update user failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    // 调用服务，指定更新的字段
    if err := u.services.Users.Update(req.Request.Context(), updatedUser, "nickname", "email", "phone", "description", "status"); err != nil {
        log.Error().Err(err).Msg("update user failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(updatedUser)
}

func (u *userRouter) delete(req *restful.Request, resp *restful.Response) {
    userID := req.PathParameter("id")
    
    // 先查找用户
    user, err := u.services.Users.Find(req.Request.Context(), &model.UserFindOptions{ID: userID})
    if err != nil {
        log.Error().Err(err).Msg("find user failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    // 检查是否为admin用户，admin用户不允许删除
    if strings.ToLower(user.Username) == "admin" {
        resp.WriteError(http.StatusForbidden, fmt.Errorf("admin用户不允许删除"))
        return
    }
    
    // 调用服务
    if err := u.services.Users.Delete(req.Request.Context(), user); err != nil {
        log.Error().Err(err).Msg("delete user failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.StatusCode()
}

func (u *userRouter) get(req *restful.Request, resp *restful.Response) {
    userID := req.PathParameter("id")
    ctx := req.Request.Context()
    // 先查找用户
    user, err := u.services.Users.Find(ctx, &model.UserFindOptions{ID: userID})
    if err != nil {
        log.Error().Err(err).Msg("find user failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    resp.WriteEntity(user)
}

package routers

import (
    "net/http"
    
    restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
    "github.com/emicklei/go-restful/v3"
    
    "github.com/kuzane/devops/model"
    "github.com/kuzane/devops/routers/middleware"
    "github.com/kuzane/devops/services"
    "github.com/rs/zerolog/log"
)

type roleRouter struct {
    services *services.Services
}

func (r *roleRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
    roleWs := register("/sys/roles")
    kindName := "角色管理"
    
    // 角色列表
    roleWs.Route(roleWs.GET("").To(r.list).Doc("角色列表").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata("route.storage", "sys_roles_list").
        Metadata("route.kind", kindName).
        Returns(200, "OK", model.RoleSet{}).
        Returns(500, "Internal Server Error", nil))
    
    // 创建角色
    roleWs.Route(roleWs.POST("").To(r.create).Doc("创建角色").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata("route.storage", "sys_roles_create").
        Metadata("route.kind", kindName).
        Reads(model.RoleRequest{}).
        Returns(200, "OK", model.Role{}).
        Returns(400, "Bad Request", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 更新角色
    roleWs.Route(roleWs.PUT("/{id}").To(r.update).Doc("更新角色").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata("route.storage", "sys_roles_update").
        Metadata("route.kind", kindName).
        Reads(model.RoleRequest{}).
        Returns(200, "OK", model.Role{}).
        Returns(400, "Bad Request", nil).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 删除角色
    roleWs.Route(roleWs.DELETE("/{id}").To(r.delete).Doc("删除角色").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata("route.storage", "sys_roles_delete").
        Metadata("route.kind", kindName).
        Returns(200, "OK", nil).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    // 获取角色详情
    roleWs.Route(roleWs.GET("/{id}").To(r.detail).Doc("获取角色详情").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata("route.storage", "sys_roles_detail").
        Metadata("route.kind", kindName).
        Returns(200, "OK", model.Role{}).
        Returns(404, "Not Found", nil).
        Returns(500, "Internal Server Error", nil))
    
    return []*restful.WebService{roleWs}
}

func (r *roleRouter) list(req *restful.Request, resp *restful.Response) {
    // 获取查询参数
    options := model.GetListOptions(req)
    
    ctx := req.Request.Context()
    // 调用服务
    roleSet, err := r.services.Roles.List(ctx, options)
    if err != nil {
        log.Error().Err(err).Msg("list roles failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    users, err := r.services.Users.NameList(ctx)
    if err != nil {
        log.Error().Err(err).Msg("list roles failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    permissions, err := r.services.Permissions.Tree(ctx)
    if err != nil {
        log.Error().Err(err).Msg("list roles failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(map[string]interface{}{
        "users":       users,
        "roles":       roleSet,
        "permissions": permissions,
    })
}

func (r *roleRouter) create(req *restful.Request, resp *restful.Response) {
    var roleReq model.RoleRequest
    if err := req.ReadEntity(&roleReq); err != nil {
        log.Error().Err(err).Msg("read role request failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 转换为 Role 模型
    role, err := roleReq.Create()
    if err != nil {
        log.Error().Err(err).Msg("create role model failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 调用服务
    if err := r.services.Roles.Create(req.Request.Context(), role); err != nil {
        log.Error().Err(err).Msg("create role failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(role)
}

func (r *roleRouter) update(req *restful.Request, resp *restful.Response) {
    roleID := req.PathParameter("id")
    
    var roleReq model.RoleRequest
    if err := req.ReadEntity(&roleReq); err != nil {
        log.Error().Err(err).Msg("read role request failed")
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 先查找角色
    role, err := r.services.Roles.Find(req.Request.Context(), &model.RoleFindOptions{ID: roleID})
    if err != nil {
        log.Error().Err(err).Msg("find role failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    // 更新角色
    updatedRole, err := roleReq.Update(role)
    if err != nil {
        log.Error().Err(err).Msg("update role failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    // 调用服务，指定更新的字段
    if err := r.services.Roles.Update(req.Request.Context(), updatedRole, "nickname", "description", "status", "parents"); err != nil {
        log.Error().Err(err).Msg("update role failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(updatedRole)
}

func (r *roleRouter) delete(req *restful.Request, resp *restful.Response) {
    roleID := req.PathParameter("id")
    
    // 先查找角色
    role, err := r.services.Roles.Find(req.Request.Context(), &model.RoleFindOptions{ID: roleID})
    if err != nil {
        log.Error().Err(err).Msg("find role failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    // 调用服务
    if err := r.services.Roles.Delete(req.Request.Context(), role); err != nil {
        log.Error().Err(err).Msg("delete role failed")
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.StatusCode()
}

func (r *roleRouter) detail(req *restful.Request, resp *restful.Response) {
    roleID := req.PathParameter("id")
    
    // 查找角色
    role, err := r.services.Roles.Find(req.Request.Context(), &model.RoleFindOptions{ID: roleID})
    if err != nil {
        log.Error().Err(err).Msg("find role failed")
        resp.WriteError(http.StatusNotFound, err)
        return
    }
    
    resp.WriteEntity(role)
}

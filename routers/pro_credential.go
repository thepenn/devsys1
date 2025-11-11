package routers

import (
    "net/http"
    "strconv"
    
    restfulspec "github.com/emicklei/go-restful-openapi/v2"
    "github.com/emicklei/go-restful/v3"
    "github.com/kuzane/devops/model"
    "github.com/kuzane/devops/routers/middleware"
    "github.com/kuzane/devops/routers/middleware/session"
    "github.com/kuzane/devops/services"
    "github.com/rs/zerolog/log"
)

type credentialRouter struct {
    services *services.Services
}

func (cr *credentialRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
    ws := register("/pro")
    kindName := "凭证管理"
    
    ws.Route(ws.GET("/credentials").
        To(cr.list).
        Doc("获取凭证列表").
        Metadata(restfulspec.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_credentials_list").
        Metadata(RouteKindName, kindName).
        Param(ws.QueryParameter("page", "页码").DataType("integer")).
        Param(ws.QueryParameter("per_page", "每页数量").DataType("integer")).
        Param(ws.QueryParameter("keyword", "关键字").DataType("string")).
        Returns(http.StatusOK, "OK", model.CredentialSet{}))
    
    ws.Route(ws.POST("/credentials").
        To(cr.create).
        Doc("创建凭证").
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_credentials_crete").
        Metadata(RouteKindName, kindName).
        Metadata(restfulspec.KeyOpenAPITags, tags).
        Reads(model.Credential{}).
        Returns(http.StatusOK, "OK", model.Credential{}))
    
    ws.Route(ws.GET("/credentials/{id}").
        To(cr.get).
        Doc("获取凭证详情").
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_credentials_detail").
        Metadata(RouteKindName, kindName).
        Metadata(restfulspec.KeyOpenAPITags, tags).
        Param(ws.PathParameter("id", "凭证ID").DataType("integer")).
        Returns(http.StatusOK, "OK", model.Credential{}))
    
    ws.Route(ws.PUT("/credentials/{id}").
        To(cr.update).
        Doc("更新凭证").
        Metadata(middleware.AuthEnable, true).
        Metadata(restfulspec.KeyOpenAPITags, tags).
        Metadata(RouteStorage, "pro_credentials_update").
        Metadata(RouteKindName, kindName).
        Param(ws.PathParameter("id", "凭证ID").DataType("integer")).
        Reads(model.Credential{}).
        Returns(http.StatusOK, "OK", nil))
    
    ws.Route(ws.DELETE("/credentials/{id}").
        To(cr.delete).
        Doc("删除凭证").
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_credentials_delete").
        Metadata(RouteKindName, kindName).
        Metadata(restfulspec.KeyOpenAPITags, tags).
        Param(ws.PathParameter("id", "凭证ID").DataType("integer")).
        Returns(http.StatusOK, "OK", nil))
    
    return []*restful.WebService{ws}
}

// list 获取凭证列表
func (cr *credentialRouter) list(req *restful.Request, resp *restful.Response) {
    page, _ := strconv.Atoi(req.QueryParameter("page"))
    if page <= 0 {
        page = 1
    }
    perPage, _ := strconv.Atoi(req.QueryParameter("per_page"))
    if perPage <= 0 {
        perPage = 20
    }
    keyword := req.QueryParameter("keyword")
    
    opts := &model.ListOptions{
        Page:    page,
        PerPage: perPage,
        Keyword: keyword,
    }
    
    credentialSet, err := cr.services.Credentials.List(req.Request.Context(), opts)
    if err != nil {
        log.Error().Err(err).Msg("list credentials failed")
        _ = resp.WriteHeaderAndJson(http.StatusInternalServerError, map[string]string{"error": "获取凭证列表失败"}, restful.MIME_JSON)
        return
    }
    
    _ = resp.WriteAsJson(credentialSet)
}

// create 创建凭证
func (cr *credentialRouter) create(req *restful.Request, resp *restful.Response) {
    var credential model.Credential
    if err := req.ReadEntity(&credential); err != nil {
        _ = resp.WriteHeaderAndJson(http.StatusBadRequest, map[string]string{"error": "无效的请求参数"}, restful.MIME_JSON)
        return
    }
    
    // 从上下文获取当前用户 ID
    userID := session.GetUserIDFromContext(req)
    
    // 初始化 Meta（如果为 nil）
    if credential.Meta == nil {
        credential.Meta = &model.Meta{}
    }
    
    // 设置创建者信息
    credential.CreatedBy = userID
    credential.UpdatedBy = userID
    
    if err := cr.services.Credentials.Create(req.Request.Context(), &credential); err != nil {
        log.Error().Err(err).Msg("create credential failed")
        _ = resp.WriteHeaderAndJson(http.StatusInternalServerError, map[string]string{"error": err.Error()}, restful.MIME_JSON)
        return
    }
    
    // 更新缓存
    if cr.services.CredentialCache != nil {
        _ = cr.services.CredentialCache.UpdateCredential(req.Request.Context(), credential.Name)
    }
    
    log.Info().
        Int64("id", credential.ID).
        Str("name", credential.Name).
        Str("type", credential.Type).
        Int64("created_by", userID).
        Msg("Credential created successfully")
    
    _ = resp.WriteAsJson(credential)
}

// get 获取单个凭证
func (cr *credentialRouter) get(req *restful.Request, resp *restful.Response) {
    id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
    if err != nil {
        _ = resp.WriteHeaderAndJson(http.StatusBadRequest, map[string]string{"error": "无效的凭证ID"}, restful.MIME_JSON)
        return
    }
    
    credential, err := cr.services.Credentials.Find(req.Request.Context(), &model.CredentialFindOptions{
        ID: id,
    })
    if err != nil {
        log.Error().Err(err).Int64("id", id).Msg("find credential failed")
        _ = resp.WriteHeaderAndJson(http.StatusNotFound, map[string]string{"error": "凭证不存在"}, restful.MIME_JSON)
        return
    }
    
    _ = resp.WriteAsJson(credential)
}

// update 更新凭证
func (cr *credentialRouter) update(req *restful.Request, resp *restful.Response) {
    id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
    if err != nil {
        _ = resp.WriteHeaderAndJson(http.StatusBadRequest, map[string]string{"error": "无效的凭证ID"}, restful.MIME_JSON)
        return
    }
    
    var credential model.Credential
    if err := req.ReadEntity(&credential); err != nil {
        _ = resp.WriteHeaderAndJson(http.StatusBadRequest, map[string]string{"error": "无效的请求参数"}, restful.MIME_JSON)
        return
    }
    
    credential.ID = id
    
    // 从上下文获取当前用户 ID，设置更新者
    userID := session.GetUserIDFromContext(req)
    
    // 初始化 Meta（如果为 nil）
    if credential.Meta == nil {
        credential.Meta = &model.Meta{}
    }
    credential.UpdatedBy = userID
    
    if err := cr.services.Credentials.Update(req.Request.Context(), &credential); err != nil {
        log.Error().Err(err).Int64("id", id).Msg("update credential failed")
        _ = resp.WriteHeaderAndJson(http.StatusInternalServerError, map[string]string{"error": "更新凭证失败"}, restful.MIME_JSON)
        return
    }
    
    // 更新缓存
    if cr.services.CredentialCache != nil {
        _ = cr.services.CredentialCache.UpdateCredential(req.Request.Context(), credential.Name)
    }
    
    log.Info().
        Int64("id", id).
        Str("name", credential.Name).
        Int64("updated_by", userID).
        Msg("Credential updated successfully")
    
    _ = resp.WriteAsJson(map[string]string{"message": "更新成功"})
}

// delete 删除凭证
func (cr *credentialRouter) delete(req *restful.Request, resp *restful.Response) {
    id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
    if err != nil {
        _ = resp.WriteHeaderAndJson(http.StatusBadRequest, map[string]string{"error": "无效的凭证ID"}, restful.MIME_JSON)
        return
    }
    
    // 先查询凭证（用于删除和缓存失效）
    credential, err := cr.services.Credentials.Find(req.Request.Context(), &model.CredentialFindOptions{
        ID: id,
    })
    if err != nil {
        log.Error().Err(err).Int64("id", id).Msg("find credential failed")
        _ = resp.WriteHeaderAndJson(http.StatusNotFound, map[string]string{"error": "凭证不存在"}, restful.MIME_JSON)
        return
    }
    
    if err := cr.services.Credentials.Delete(req.Request.Context(), credential); err != nil {
        log.Error().Err(err).Int64("id", id).Msg("delete credential failed")
        _ = resp.WriteHeaderAndJson(http.StatusInternalServerError, map[string]string{"error": "删除凭证失败"}, restful.MIME_JSON)
        return
    }
    
    // 从缓存中删除
    if cr.services.CredentialCache != nil {
        cr.services.CredentialCache.InvalidateCredential(credential.Name)
    }
    
    log.Info().Int64("id", id).Str("name", credential.Name).Msg("Credential deleted successfully")
    
    _ = resp.WriteAsJson(map[string]string{"message": "删除成功"})
}

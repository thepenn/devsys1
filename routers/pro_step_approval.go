package routers

import (
    "net/http"
    "strconv"
    
    restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
    "github.com/emicklei/go-restful/v3"
    "github.com/kuzane/devops/routers/middleware"
    "github.com/kuzane/devops/routers/middleware/session"
    "github.com/kuzane/devops/services"
    "github.com/rs/zerolog/log"
)

type stepApprovalRouter struct {
    services *services.Services
}

func (s *stepApprovalRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
    stepApprovalWs := register("/pro/builds")
    kindName := "步骤审批"
    
    // 同意审批步骤
    stepApprovalWs.Route(stepApprovalWs.POST("/{buildId}/steps/{stepId}/approve").To(s.approve).Doc("同意审批步骤").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_step_approval_approve").
        Metadata(RouteKindName, kindName).
        Param(stepApprovalWs.PathParameter("buildId", "构建ID").DataType("integer")).
        Param(stepApprovalWs.PathParameter("stepId", "步骤ID").DataType("integer")).
        Returns(http.StatusOK, "OK", nil).
        Returns(http.StatusBadRequest, "Bad Request", nil).
        Returns(http.StatusNotFound, "Not Found", nil).
        Returns(http.StatusUnauthorized, "Unauthorized", nil).
        Returns(http.StatusInternalServerError, "Internal Server Error", nil))
    
    // 拒绝审批步骤
    stepApprovalWs.Route(stepApprovalWs.POST("/{buildId}/steps/{stepId}/reject").To(s.reject).Doc("拒绝审批步骤").
        Metadata(restfulOpenapi.KeyOpenAPITags, tags).
        Metadata(middleware.AuthEnable, true).
        Metadata(RouteStorage, "pro_step_approval_reject").
        Metadata(RouteKindName, kindName).
        Param(stepApprovalWs.PathParameter("buildId", "构建ID").DataType("integer")).
        Param(stepApprovalWs.PathParameter("stepId", "步骤ID").DataType("integer")).
        Returns(http.StatusOK, "OK", nil).
        Returns(http.StatusBadRequest, "Bad Request", nil).
        Returns(http.StatusNotFound, "Not Found", nil).
        Returns(http.StatusUnauthorized, "Unauthorized", nil).
        Returns(http.StatusInternalServerError, "Internal Server Error", nil))
    
    return []*restful.WebService{stepApprovalWs}
}

// approve 同意审批步骤
func (s *stepApprovalRouter) approve(req *restful.Request, resp *restful.Response) {
    buildID, err := strconv.ParseInt(req.PathParameter("buildId"), 10, 64)
    if err != nil {
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    stepID, err := strconv.ParseInt(req.PathParameter("stepId"), 10, 64)
    if err != nil {
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 获取当前用户 ID
    userID := session.GetUserIDFromContext(req)
    if userID <= 0 {
        resp.WriteError(http.StatusUnauthorized, nil)
        return
    }
    
    // 读取请求体（可选的评论）
    type ApproveRequest struct {
        Comment string `json:"comment"`
    }
    var approveReq ApproveRequest
    if err := req.ReadEntity(&approveReq); err != nil {
        // 忽略错误，评论是可选的
        log.Debug().Err(err).Msg("Failed to read approve request body")
    }
    
    // 执行审批
    if err := s.services.StepApproval.ApproveStep(req.Request.Context(), buildID, stepID, userID, approveReq.Comment); err != nil {
        log.Error().
            Err(err).
            Int64("build_id", buildID).
            Int64("step_id", stepID).
            Int64("user_id", userID).
            Msg("Failed to approve step")
        
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(map[string]interface{}{
        "success": true,
        "message": "审批已通过",
    })
}

// reject 拒绝审批步骤
func (s *stepApprovalRouter) reject(req *restful.Request, resp *restful.Response) {
    buildID, err := strconv.ParseInt(req.PathParameter("buildId"), 10, 64)
    if err != nil {
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    stepID, err := strconv.ParseInt(req.PathParameter("stepId"), 10, 64)
    if err != nil {
        resp.WriteError(http.StatusBadRequest, err)
        return
    }
    
    // 获取当前用户 ID
    userID := session.GetUserIDFromContext(req)
    if userID <= 0 {
        resp.WriteError(http.StatusUnauthorized, nil)
        return
    }
    
    // 读取请求体（可选的评论）
    type RejectRequest struct {
        Comment string `json:"comment"`
    }
    var rejectReq RejectRequest
    if err := req.ReadEntity(&rejectReq); err != nil {
        // 忽略错误，评论是可选的
        log.Debug().Err(err).Msg("Failed to read reject request body")
    }
    
    // 执行拒绝
    if err := s.services.StepApproval.RejectStep(req.Request.Context(), buildID, stepID, userID, rejectReq.Comment); err != nil {
        log.Error().
            Err(err).
            Int64("build_id", buildID).
            Int64("step_id", stepID).
            Int64("user_id", userID).
            Msg("Failed to reject step")
        
        resp.WriteError(http.StatusInternalServerError, err)
        return
    }
    
    resp.WriteEntity(map[string]interface{}{
        "success": true,
        "message": "审批已拒绝",
    })
}

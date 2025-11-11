package routers

import (
	"net/http"
	"strconv"

	restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware"
	"github.com/kuzane/devops/routers/middleware/session"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
)

type pipelineRouter struct {
	services *services.Services
}

func (p *pipelineRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	pipelineWs := register("/pro/pipelines")
	kindName := "流水线管理"

	// ==================== Pipeline 配置管理 ====================
	// 流水线配置列表
	pipelineWs.Route(pipelineWs.GET("").To(p.list).Doc("流水线配置列表").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_list").
		Metadata(RouteKindName, kindName).
		Returns(http.StatusOK, "OK", model.PipelineSet{}).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 创建流水线
	pipelineWs.Route(pipelineWs.POST("").To(p.create).Doc("创建流水线").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_create").
		Metadata(RouteKindName, kindName).
		Reads(model.Pipeline{}).
		Returns(http.StatusOK, "OK", model.Pipeline{}).
		Returns(http.StatusBadRequest, "Bad Request", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 流水线配置详情
	pipelineWs.Route(pipelineWs.GET("/{id}").To(p.detail).Doc("流水线配置详情").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_detail").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("id", "流水线ID").DataType("integer")).
		Returns(http.StatusOK, "OK", model.Pipeline{}).
		Returns(http.StatusNotFound, "Not Found", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 更新流水线配置
	pipelineWs.Route(pipelineWs.PUT("/{id}").To(p.update).Doc("更新流水线配置").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_update").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("id", "流水线ID").DataType("integer")).
		Reads(model.Pipeline{}).
		Returns(http.StatusOK, "OK", nil).
		Returns(http.StatusBadRequest, "Bad Request", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 删除流水线
	pipelineWs.Route(pipelineWs.DELETE("/{id}").To(p.delete).Doc("删除流水线").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_delete").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("id", "流水线ID").DataType("integer")).
		Returns(http.StatusOK, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// ==================== Pipeline 构建管理 ====================
	// 触发构建（核心接口）
	pipelineWs.Route(pipelineWs.POST("/trigger").To(p.trigger).Doc("触发构建").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipelines_trigger").
		Metadata(RouteKindName, kindName).
		Reads(model.TriggerBuildRequest{}).
		Returns(http.StatusOK, "OK", model.PipelineBuild{}).
		Returns(http.StatusBadRequest, "Bad Request", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 构建记录列表
	pipelineWs.Route(pipelineWs.GET("/builds").To(p.listBuilds).Doc("构建记录列表").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipeline_builds_list").
		Metadata(RouteKindName, kindName).
		Returns(http.StatusOK, "OK", model.PipelineBuildSet{}).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 构建记录详情
	pipelineWs.Route(pipelineWs.GET("/builds/{id}").To(p.getBuild).Doc("构建记录详情").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipeline_builds_detail").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("id", "构建ID").DataType("integer")).
		Returns(http.StatusOK, "OK", model.PipelineBuild{}).
		Returns(http.StatusNotFound, "Not Found", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 取消构建
	pipelineWs.Route(pipelineWs.POST("/builds/{id}/cancel").To(p.cancelBuild).Doc("取消构建").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipeline_builds_cancel").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("id", "构建ID").DataType("integer")).
		Returns(http.StatusOK, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	// 获取 Step 日志
	pipelineWs.Route(pipelineWs.GET("/steps/{uuid}/logs").To(p.getStepLogs).Doc("获取步骤日志").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "pro_pipeline_steps_logs").
		Metadata(RouteKindName, kindName).
		Param(pipelineWs.PathParameter("uuid", "步骤UUID").DataType("string")).
		Returns(http.StatusOK, "OK", map[string]string{}).
		Returns(http.StatusNotFound, "Not Found", nil).
		Returns(http.StatusInternalServerError, "Internal Server Error", nil))

	return []*restful.WebService{pipelineWs}
}

// list 流水线配置列表
func (p *pipelineRouter) list(req *restful.Request, resp *restful.Response) {
	options := model.GetListOptions(req)
	ctx := req.Request.Context()

	pipelines, err := p.services.Pipelines.List(ctx, options)
	if err != nil {
		log.Error().Err(err).Msg("list pipelines failed")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	resp.WriteEntity(map[string]interface{}{
		"pipelines": pipelines,
		"projects":  []string{},
	})
}

// create 创建流水线
func (p *pipelineRouter) create(req *restful.Request, resp *restful.Response) {
	ctx := req.Request.Context()

	var requestData struct {
		Name        string            `json:"name"`
		DisplayName string            `json:"display_name"`
		Description string            `json:"description"`
		Repository  string            `json:"repository"`
		Enabled     bool              `json:"enabled"`
		YamlConfig  string            `json:"yaml_config"`
		Variables   map[string]string `json:"variables"`
	}

	if err := req.ReadEntity(&requestData); err != nil {
		log.Error().Err(err).Msg("Failed to read request")
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	// 验证必填字段
	if requestData.Name == "" {
		resp.WriteErrorString(http.StatusBadRequest, "name is required")
		return
	}

	// 创建 Pipeline 对象
	pipeline := &model.Pipeline{
		Name:        requestData.Name,
		DisplayName: requestData.DisplayName,
		Description: requestData.Description,
		Repository:  requestData.Repository,
		Enabled:     requestData.Enabled,
		Variables:   requestData.Variables,
		Stages:      []model.PipelineStageConfig{}, // 默认空
		Timeout:     3600,                          // 默认超时时间（可通过变量 TIMEOUT 覆盖）
	}

	// 保存到数据库（先创建基础记录）
	if err := p.services.Pipelines.Create(ctx, pipeline); err != nil {
		log.Error().Err(err).Msg("Failed to create pipeline")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	// 如果提供了 YAML 配置，解析并更新
	if requestData.YamlConfig != "" {
		if err := p.services.Pipelines.UpdateFromYaml(ctx, pipeline.Meta.ID, requestData.YamlConfig); err != nil {
			log.Error().Err(err).Int64("id", pipeline.Meta.ID).Msg("Failed to update pipeline from yaml")
			// 删除刚创建的记录
			err := p.services.Pipelines.Delete(ctx, pipeline)
			if err != nil {
				return
			}
			resp.WriteError(http.StatusBadRequest, err)
			return
		}
	}

	log.Info().
		Int64("pipeline_id", pipeline.Meta.ID).
		Str("name", pipeline.Name).
		Msg("Pipeline created successfully")

	resp.WriteEntity(pipeline)
}

// detail 流水线配置详情
func (p *pipelineRouter) detail(req *restful.Request, resp *restful.Response) {
	idStr := req.PathParameter("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.WriteErrorString(http.StatusBadRequest, "invalid id")
		return
	}

	pipeline, err := p.services.Pipelines.Find(req.Request.Context(), &model.PipelineFindOptions{
		ID: id,
	})
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to find pipeline")
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	resp.WriteEntity(pipeline)
}

// update 更新流水线配置
func (p *pipelineRouter) update(req *restful.Request, resp *restful.Response) {
	idStr := req.PathParameter("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.WriteErrorString(http.StatusBadRequest, "invalid id")
		return
	}

	// 前端发送的是 yaml_config、variables 和基础信息
	var requestData struct {
		Name        string            `json:"name"`
		DisplayName string            `json:"display_name"`
		Description string            `json:"description"`
		Repository  string            `json:"repository"`
		Enabled     bool              `json:"enabled"`
		YamlConfig  string            `json:"yaml_config"`
		Variables   map[string]string `json:"variables"`
	}
	if err := req.ReadEntity(&requestData); err != nil {
		log.Error().Err(err).Msg("Failed to read request")
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	ctx := req.Request.Context()

	// 更新基础信息
	pipeline, err := p.services.Pipelines.Find(ctx, &model.PipelineFindOptions{
		ID: id,
	})
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to find pipeline")
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	updateFields := []string{"updated_at"}
	if requestData.Name != "" {
		pipeline.Name = requestData.Name
		updateFields = append(updateFields, "name")
	}
	if requestData.DisplayName != "" {
		pipeline.DisplayName = requestData.DisplayName
		updateFields = append(updateFields, "display_name")
	}
	if requestData.Description != "" {
		pipeline.Description = requestData.Description
		updateFields = append(updateFields, "description")
	}
	if requestData.Repository != "" {
		pipeline.Repository = requestData.Repository
		updateFields = append(updateFields, "repository")
	}
	pipeline.Enabled = requestData.Enabled
	updateFields = append(updateFields, "enabled")

	if err := p.services.Pipelines.Update(ctx, pipeline, updateFields...); err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to update pipeline basic info")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	// 调试：打印前端发送的原始 YAML 和变量
	if requestData.YamlConfig != "" {
		log.Info().
			Int64("pipeline_id", id).
			Str("yaml_config", requestData.YamlConfig).
			Interface("variables", requestData.Variables).
			Msg("========== Received YAML and variables from frontend ==========")

		// 解析 YAML 配置（简化处理，直接调用 service 层）
		if err := p.services.Pipelines.UpdateFromYaml(ctx, id, requestData.YamlConfig); err != nil {
			log.Error().Err(err).Int64("id", id).Msg("Failed to update pipeline")
			resp.WriteError(http.StatusInternalServerError, err)
			return
		}
	}

	// 更新变量（单独更新）
	if requestData.Variables != nil {
		if err := p.services.Pipelines.UpdateVariables(ctx, id, requestData.Variables); err != nil {
			log.Error().Err(err).Int64("id", id).Msg("Failed to update pipeline variables")
			resp.WriteError(http.StatusInternalServerError, err)
			return
		}
	}

	resp.WriteEntity(map[string]string{"message": "updated"})
}

// delete 删除流水线
func (p *pipelineRouter) delete(req *restful.Request, resp *restful.Response) {
	idStr := req.PathParameter("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.WriteErrorString(http.StatusBadRequest, "invalid id")
		return
	}

	ctx := req.Request.Context()

	// 先查询流水线是否存在
	pipeline, err := p.services.Pipelines.Find(ctx, &model.PipelineFindOptions{
		ID: id,
	})
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to find pipeline")
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	// 删除流水线
	if err := p.services.Pipelines.Delete(ctx, pipeline); err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to delete pipeline")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	log.Info().
		Int64("pipeline_id", id).
		Str("name", pipeline.Name).
		Msg("Pipeline deleted successfully")

	resp.WriteHeader(http.StatusOK)
}

// trigger 触发构建（核心接口）
func (p *pipelineRouter) trigger(req *restful.Request, resp *restful.Response) {
	var triggerReq model.TriggerBuildRequest
	if err := req.ReadEntity(&triggerReq); err != nil {
		log.Error().Err(err).Msg("Failed to read trigger request")
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	// 验证必填字段
	if triggerReq.PipelineID == 0 {
		resp.WriteErrorString(http.StatusBadRequest, "pipeline_id is required")
		return
	}

	// 获取当前用户（触发人）
	user := session.GetUserFromContext(req)
	triggeredBy := "anonymous"
	if user != nil {
		triggeredBy = user.Username
	}

	// 触发构建
	build, err := p.services.Pipelines.TriggerBuild(req.Request.Context(), &triggerReq, triggeredBy)
	if err != nil {
		log.Error().Err(err).Msg("Failed to trigger build")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	resp.WriteEntity(build)
}

// listBuilds 构建记录列表
func (p *pipelineRouter) listBuilds(req *restful.Request, resp *restful.Response) {
	listOpts := model.GetListOptions(req)

	// 解析查询参数
	findOpts := &model.PipelineBuildFindOptions{}
	if pipelineID := req.QueryParameter("pipeline_id"); pipelineID != "" {
		if id, err := strconv.ParseInt(pipelineID, 10, 64); err == nil {
			findOpts.PipelineID = id
		}
	}
	if status := req.QueryParameter("status"); status != "" {
		findOpts.Status = model.PipelineStatus(status)
	}
	if branch := req.QueryParameter("branch"); branch != "" {
		findOpts.Branch = branch
	}

	builds, err := p.services.Pipelines.ListBuilds(req.Request.Context(), findOpts, listOpts)
	if err != nil {
		log.Error().Err(err).Msg("list builds failed")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	resp.WriteEntity(builds)
}

// getBuild 构建记录详情
func (p *pipelineRouter) getBuild(req *restful.Request, resp *restful.Response) {
	idStr := req.PathParameter("id")
	log.Debug().Str("id_str", idStr).Msg("Received getBuild request")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		log.Error().Err(err).Str("id_str", idStr).Msg("Failed to parse build ID")
		resp.WriteErrorString(http.StatusBadRequest, "invalid id")
		return
	}

	build, err := p.services.Pipelines.GetBuild(req.Request.Context(), id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to get build")
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	resp.WriteEntity(build)
}

// cancelBuild 取消构建
func (p *pipelineRouter) cancelBuild(req *restful.Request, resp *restful.Response) {
	idStr := req.PathParameter("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.WriteErrorString(http.StatusBadRequest, "invalid id")
		return
	}

	if err := p.services.Pipelines.CancelBuild(req.Request.Context(), id); err != nil {
		log.Error().Err(err).Int64("id", id).Msg("Failed to cancel build")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	resp.WriteEntity(map[string]string{"status": "cancelled"})
}

// getStepLogs 获取步骤日志（从独立的 log_entries 表读取）
func (p *pipelineRouter) getStepLogs(req *restful.Request, resp *restful.Response) {
	uuid := req.PathParameter("uuid")

	// 查询 Step
	step, err := p.services.Steps.Find(req.Request.Context(), &model.StepFindOptions{
		UUID: uuid,
	})
	if err != nil {
		log.Error().Err(err).Str("uuid", uuid).Msg("Failed to get step")
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	// 查询日志条目（从独立的 log_entries 表）
	logEntries, err := p.services.Logs.Find(req.Request.Context(), step.ID)
	if err != nil {
		log.Error().Err(err).Int64("step_id", step.ID).Msg("Failed to get log entries")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	// 将日志条目转换为纯文本格式（兼容前端）
	var logsText string
	for _, entry := range logEntries {
		logsText += string(entry.Data) + "\n"
	}

	// 返回日志
	resp.WriteEntity(map[string]interface{}{
		"uuid":   step.UUID,
		"name":   step.Name,
		"status": step.Status,
		"logs":   logsText,
	})
}

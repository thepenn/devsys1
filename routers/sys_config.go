package routers

import (
	"net/http"

	restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/routers/middleware"

	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/services"
)

type sysConfig struct {
	services *services.Services
}

func (s *sysConfig) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	configWs := register("/sys/config")
	kindName := "系统配置"

	// 获取配置模板
	configWs.Route(configWs.GET("/templates").To(s.getTemplates).Doc("获取配置模板").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteKindName, kindName).
		Metadata(RouteStorage, "sys_config_list").
		Returns(200, "OK", map[string]model.ConfigTemplate{}).
		Returns(500, "Internal Server Error", nil))

	// 获取配置列表
	configWs.Route(configWs.GET("").To(s.list).Doc("获取配置列表").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteKindName, kindName).
		Metadata(RouteStorage, "sys_config_list").
		Returns(200, "OK", model.ConfigSet{}).
		Returns(500, "Internal Server Error", nil))

	// 获取单个配置
	configWs.Route(configWs.GET("/{key}").To(s.get).Doc("获取单个配置").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(RouteStorage, "sys_config_get").
		Metadata(RouteKindName, kindName).
		Param(configWs.PathParameter("key", "配置键").DataType("string")).
		Returns(200, "OK", model.SysConfig{}).
		Returns(404, "Not Found", nil).
		Returns(500, "Internal Server Error", nil))

	// 设置配置
	configWs.Route(configWs.POST("").To(s.set).Doc("设置配置").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(RouteStorage, "sys_config_set").
		Metadata(RouteKindName, kindName).
		Reads(model.SysConfig{}).
		Returns(200, "OK", model.SysConfig{}).
		Returns(400, "Bad Request", nil).
		Returns(500, "Internal Server Error", nil))

	// 更新配置
	configWs.Route(configWs.PUT("/{key}").To(s.update).Doc("更新配置").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(RouteStorage, "sys_config_update").
		Metadata(RouteKindName, kindName).
		Param(configWs.PathParameter("key", "配置键").DataType("string")).
		Reads(model.SysConfig{}).
		Returns(200, "OK", model.SysConfig{}).
		Returns(400, "Bad Request", nil).
		Returns(404, "Not Found", nil).
		Returns(500, "Internal Server Error", nil))

	// 删除配置
	configWs.Route(configWs.DELETE("/{key}").To(s.delete).Doc("删除配置").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Metadata(RouteStorage, "sys_config_delete").
		Metadata(RouteKindName, kindName).
		Param(configWs.PathParameter("key", "配置键").DataType("string")).
		Returns(200, "OK", map[string]string{"message": "删除成功"}).
		Returns(404, "Not Found", nil).
		Returns(500, "Internal Server Error", nil))

	return []*restful.WebService{configWs}
}

// getTemplates 获取配置模板
func (s *sysConfig) getTemplates(req *restful.Request, resp *restful.Response) {
	templates := model.GetConfigTemplates()
	resp.WriteAsJson(templates)
}

// list 获取配置列表
func (s *sysConfig) list(req *restful.Request, resp *restful.Response) {
	// 使用标准的 ListOptions 构建器
	options := model.GetListOptions(req)

	// 调用服务获取配置列表
	configSet, err := s.services.Configs.List(req.Request.Context(), options)
	if err != nil {
		s.writeError(resp, http.StatusInternalServerError, "获取配置列表失败", err)
		return
	}

	// 返回配置列表
	_ = resp.WriteAsJson(configSet)
}

// get 获取单个配置
func (s *sysConfig) get(req *restful.Request, resp *restful.Response) {
	key := req.PathParameter("key")
	if key == "" {
		s.writeError(resp, http.StatusBadRequest, "配置键不能为空", nil)
		return
	}

	// 调用服务获取配置
	configValue, err := s.services.Configs.Get(req.Request.Context(), key)
	if err != nil {
		if err.Error() == "配置项不存在: "+key {
			s.writeError(resp, http.StatusNotFound, "配置不存在", err)
			return
		}
		s.writeError(resp, http.StatusInternalServerError, "获取配置失败", err)
		return
	}

	// 构建响应
	config := &model.SysConfig{
		ConfigKey:   key,
		ConfigValue: configValue,
	}

	// 返回配置
	resp.WriteAsJson(config)
}

// set 设置配置
func (s *sysConfig) set(req *restful.Request, resp *restful.Response) {
	var config model.SysConfig
	if err := req.ReadEntity(&config); err != nil {
		s.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 验证必填字段
	if config.ConfigKey == "" {
		s.writeError(resp, http.StatusBadRequest, "配置键不能为空", nil)
		return
	}

	// 调用服务设置配置
	if err := s.services.Configs.Set(req.Request.Context(), &config); err != nil {
		s.writeError(resp, http.StatusInternalServerError, "设置配置失败", err)
		return
	}

	// 返回设置后的配置
	_ = resp.WriteAsJson(config)
}

// update 更新配置
func (s *sysConfig) update(req *restful.Request, resp *restful.Response) {
	key := req.PathParameter("key")
	if key == "" {
		s.writeError(resp, http.StatusBadRequest, "配置键不能为空", nil)
		return
	}

	var config model.SysConfig
	if err := req.ReadEntity(&config); err != nil {
		s.writeError(resp, http.StatusBadRequest, "请求参数错误", err)
		return
	}

	// 设置配置键
	config.ConfigKey = key

	// 调用服务更新配置
	if err := s.services.Configs.Set(req.Request.Context(), &config); err != nil {
		s.writeError(resp, http.StatusInternalServerError, "更新配置失败", err)
		return
	}

	// 返回更新后的配置
	resp.WriteAsJson(config)
}

// delete 删除配置
func (s *sysConfig) delete(req *restful.Request, resp *restful.Response) {
	key := req.PathParameter("key")
	if key == "" {
		s.writeError(resp, http.StatusBadRequest, "配置键不能为空", nil)
		return
	}

	// 构建删除对象
	config := &model.SysConfig{
		ConfigKey: key,
	}

	// 调用服务删除配置
	if err := s.services.Configs.Delete(req.Request.Context(), config); err != nil {
		s.writeError(resp, http.StatusInternalServerError, "删除配置失败", err)
		return
	}

	// 返回成功响应
	resp.WriteAsJson(map[string]string{"message": "删除成功"})
}

// writeError 写入错误响应
func (s *sysConfig) writeError(resp *restful.Response, statusCode int, message string, err error) {
	resp.WriteHeader(statusCode)
	errorResp := map[string]interface{}{
		"error":   http.StatusText(statusCode),
		"message": message,
		"code":    statusCode,
	}
	if err != nil {
		errorResp["details"] = err.Error()
	}
	resp.WriteAsJson(errorResp)
}

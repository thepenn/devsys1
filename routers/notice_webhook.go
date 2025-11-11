package routers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware"
	"github.com/kuzane/devops/routers/middleware/session"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
	"github.com/xeipuuv/gojsonschema"
)

type webhookSchemaCache struct {
	mu    sync.RWMutex
	items map[int64]*gojsonschema.Schema
}

func newWebhookSchemaCache() *webhookSchemaCache {
	return &webhookSchemaCache{
		items: make(map[int64]*gojsonschema.Schema),
	}
}

func (c *webhookSchemaCache) Get(id int64) (*gojsonschema.Schema, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.items[id]
	return s, ok
}

func (c *webhookSchemaCache) Set(id int64, schema *gojsonschema.Schema) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[id] = schema
}

func (c *webhookSchemaCache) Delete(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, id)
}

type noticeWebhookRouter struct {
	services *services.Services
	cache    *webhookSchemaCache
}

func (n *noticeWebhookRouter) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	ws := register("/notice/webhooks")
	kindName := "Webhook 配置"

	ws.Route(ws.GET("").
		To(n.list).
		Doc("Webhook 配置列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "notice_webhooks_list").
		Metadata(RouteKindName, kindName).
		Returns(http.StatusOK, "OK", noticeWebhookListResponse{}))

	ws.Route(ws.POST("").
		To(n.create).
		Doc("创建 Webhook 配置").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "notice_webhooks_create").
		Metadata(RouteKindName, kindName).
		Reads(noticeWebhookRequest{}).
		Returns(http.StatusOK, "OK", noticeWebhookResponse{}))

	ws.Route(ws.GET("/{id}").
		To(n.detail).
		Doc("Webhook 配置详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "notice_webhooks_detail").
		Metadata(RouteKindName, kindName).
		Param(ws.PathParameter("id", "配置ID").DataType("integer")).
		Returns(http.StatusOK, "OK", noticeWebhookResponse{}))

	ws.Route(ws.PUT("/{id}").
		To(n.update).
		Doc("更新 Webhook 配置").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "notice_webhooks_update").
		Metadata(RouteKindName, kindName).
		Param(ws.PathParameter("id", "配置ID").DataType("integer")).
		Reads(noticeWebhookRequest{}).
		Returns(http.StatusOK, "OK", noticeWebhookResponse{}))

	ws.Route(ws.DELETE("/{id}").
		To(n.delete).
		Doc("删除 Webhook 配置").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.AuthEnable, true).
		Metadata(RouteStorage, "notice_webhooks_delete").
		Metadata(RouteKindName, kindName).
		Param(ws.PathParameter("id", "配置ID").DataType("integer")).
		Returns(http.StatusOK, "OK", nil))

	return []*restful.WebService{ws}
}

func (n *noticeWebhookRouter) list(req *restful.Request, resp *restful.Response) {
	options := model.GetListOptions(req)
	data, err := n.services.NoticeWebhooks.List(req.Request.Context(), options)
	if err != nil {
		log.Error().Err(err).Msg("list notice webhooks failed")
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	items := make([]*noticeWebhookResponse, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, toNoticeWebhookResponse(item))
	}

	resp.WriteAsJson(noticeWebhookListResponse{
		Total: data.Total,
		Items: items,
	})
}

func (n *noticeWebhookRouter) create(req *restful.Request, resp *restful.Response) {
	var payload noticeWebhookRequest
	if err := req.ReadEntity(&payload); err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	webhook, compiled, err := n.buildModelFromRequest(req, payload, true)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	if err := n.services.NoticeWebhooks.Create(req.Request.Context(), webhook); err != nil {
		if errors.Is(err, services.ErrWebhookPathExists) {
			resp.WriteErrorString(http.StatusBadRequest, "webhook path already exists")
			return
		}
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	n.cache.Set(webhook.ID, compiled)
	resp.WriteAsJson(toNoticeWebhookResponse(webhook))
}

func (n *noticeWebhookRouter) detail(req *restful.Request, resp *restful.Response) {
	id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	data, err := n.services.NoticeWebhooks.Find(req.Request.Context(), &model.NoticeWebhookFindOptions{ID: id})
	if err != nil {
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	resp.WriteAsJson(toNoticeWebhookResponse(data))
}

func (n *noticeWebhookRouter) update(req *restful.Request, resp *restful.Response) {
	id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	webhook, err := n.services.NoticeWebhooks.Find(req.Request.Context(), &model.NoticeWebhookFindOptions{ID: id})
	if err != nil {
		resp.WriteError(http.StatusNotFound, err)
		return
	}

	var payload noticeWebhookRequest
	if err := req.ReadEntity(&payload); err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	if strings.TrimSpace(payload.Path) == "" {
		payload.Path = webhook.Path
	}

	updatedWebhook, compiled, err := n.buildModelFromRequest(req, payload, false)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	webhook.Name = updatedWebhook.Name
	webhook.Path = updatedWebhook.Path
	webhook.Description = updatedWebhook.Description
	webhook.Type = updatedWebhook.Type
	webhook.IsActive = updatedWebhook.IsActive
	webhook.Schema = updatedWebhook.Schema
	webhook.Sample = updatedWebhook.Sample
	webhook.UpdatedBy = updatedWebhook.UpdatedBy

	if err := n.services.NoticeWebhooks.Update(req.Request.Context(), webhook, "name", "description", "type", "is_active", "schema", "sample", "path"); err != nil {
		if errors.Is(err, services.ErrWebhookPathExists) {
			resp.WriteErrorString(http.StatusBadRequest, "webhook path already exists")
			return
		}
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	n.cache.Set(webhook.ID, compiled)
	resp.WriteAsJson(toNoticeWebhookResponse(webhook))
}

func (n *noticeWebhookRouter) delete(req *restful.Request, resp *restful.Response) {
	id, err := strconv.ParseInt(req.PathParameter("id"), 10, 64)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, err)
		return
	}

	if err := n.services.NoticeWebhooks.Delete(req.Request.Context(), &model.NoticeWebhook{Meta: &model.Meta{ID: id}}); err != nil {
		resp.WriteError(http.StatusInternalServerError, err)
		return
	}

	n.cache.Delete(id)
	resp.WriteHeader(http.StatusOK)
}

type noticeWebhookRequest struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
	Type        string `json:"type"`
	IsActive    bool   `json:"is_active"`
	Schema      string `json:"schema"`
	Sample      string `json:"sample"`
}

type noticeWebhookResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	Description   string `json:"description"`
	Type          string `json:"type"`
	IsActive      bool   `json:"is_active"`
	Schema        string `json:"schema"`
	Sample        string `json:"sample"`
	TriggerCount  int64  `json:"trigger_count"`
	LastTriggered int64  `json:"last_triggered"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

type noticeWebhookListResponse struct {
	Total int64                    `json:"total"`
	Items []*noticeWebhookResponse `json:"items"`
}

func toNoticeWebhookResponse(webhook *model.NoticeWebhook) *noticeWebhookResponse {
	schema := ""
	if len(webhook.Schema) > 0 {
		schema = string(webhook.Schema)
	}
	return &noticeWebhookResponse{
		ID:            webhook.ID,
		Name:          webhook.Name,
		Path:          webhook.Path,
		Description:   webhook.Description,
		Type:          webhook.Type,
		IsActive:      webhook.IsActive,
		Schema:        schema,
		Sample:        webhook.Sample,
		TriggerCount:  webhook.TriggerCount,
		LastTriggered: webhook.LastTriggered,
		CreatedAt:     webhook.CreatedAt,
		UpdatedAt:     webhook.UpdatedAt,
	}
}

func (n *noticeWebhookRouter) buildModelFromRequest(req *restful.Request, payload noticeWebhookRequest, isCreate bool) (*model.NoticeWebhook, *gojsonschema.Schema, error) {
	if payload.Path == "" {
		return nil, nil, errors.New("path is required")
	}

	path := normalizeWebhookPath(payload.Path)
	if path == "" || !isValidWebhookPath(path) {
		return nil, nil, errors.New("invalid webhook path")
	}

	if strings.TrimSpace(payload.Schema) == "" {
		return nil, nil, errors.New("schema is required")
	}

	schemaRaw, compiled, err := compileAndNormalizeSchema(payload.Schema)
	if err != nil {
		return nil, nil, err
	}

	userID := session.GetUserIDFromContext(req)

	webhook := &model.NoticeWebhook{
		Meta: &model.Meta{},

		Name:        strings.TrimSpace(payload.Name),
		Path:        path,
		Description: strings.TrimSpace(payload.Description),
		Type:        strings.TrimSpace(payload.Type),
		IsActive:    payload.IsActive,
		Schema:      schemaRaw,
		Sample:      payload.Sample,
	}

	if isCreate {
		webhook.CreatedBy = userID
	}
	webhook.UpdatedBy = userID

	return webhook, compiled, nil
}

var pathMultiSlash = regexp.MustCompile(`/+`)
var pathPattern = regexp.MustCompile(`^/[A-Za-z0-9_\-/]*$`)

func normalizeWebhookPath(path string) string {
	value := strings.TrimSpace(path)
	if value == "" {
		return ""
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	value = pathMultiSlash.ReplaceAllString(value, "/")
	return value
}

func isValidWebhookPath(path string) bool {
	return pathPattern.MatchString(path)
}

func compileAndNormalizeSchema(schemaText string) (json.RawMessage, *gojsonschema.Schema, error) {
	var schemaObj interface{}
	if err := json.Unmarshal([]byte(schemaText), &schemaObj); err != nil {
		return nil, nil, fmt.Errorf("invalid JSON schema: %w", err)
	}

	normalized, err := json.Marshal(schemaObj)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to normalize schema: %w", err)
	}

	compiled, err := gojsonschema.NewSchema(gojsonschema.NewBytesLoader(normalized))
	if err != nil {
		return nil, nil, fmt.Errorf("compile schema failed: %w", err)
	}

	return normalized, compiled, nil
}

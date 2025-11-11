package routers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
	"github.com/xeipuuv/gojsonschema"
)

type noticeWebhookReceiver struct {
	services *services.Services
	cache    *webhookSchemaCache
}

func (n *noticeWebhookReceiver) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	ws := register("/webhook")

	ws.Route(ws.POST("/{path:*}").
		To(n.handle).
		Doc("Webhook Receiver").
		Metadata(middleware.AuthEnable, false).
		Returns(http.StatusOK, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil))

	return []*restful.WebService{ws}
}

func (n *noticeWebhookReceiver) handle(req *restful.Request, resp *restful.Response) {
	fullPath := req.Request.URL.Path
	webhook, err := n.services.NoticeWebhooks.Find(req.Request.Context(), &model.NoticeWebhookFindOptions{Path: fullPath})
	if err != nil {
		resp.WriteError(http.StatusNotFound, fmt.Errorf("webhook not found"))
		return
	}

	if !webhook.IsActive {
		resp.WriteErrorString(http.StatusForbidden, "webhook disabled")
		return
	}

	if len(webhook.Schema) == 0 {
		resp.WriteErrorString(http.StatusInternalServerError, "webhook schema not configured")
		return
	}

	schema, ok := n.cache.Get(webhook.ID)
	if !ok {
		compiled, err := gojsonschema.NewSchema(gojsonschema.NewBytesLoader(webhook.Schema))
		if err != nil {
			log.Error().Err(err).Int64("id", webhook.ID).Msg("compile webhook schema failed")
			resp.WriteErrorString(http.StatusInternalServerError, "schema compile failed")
			return
		}
		schema = compiled
		n.cache.Set(webhook.ID, schema)
	}

	body, err := io.ReadAll(req.Request.Body)
	if err != nil {
		resp.WriteError(http.StatusBadRequest, fmt.Errorf("read payload failed: %w", err))
		return
	}

	result, err := schema.Validate(gojsonschema.NewBytesLoader(body))
	if err != nil {
		resp.WriteError(http.StatusBadRequest, fmt.Errorf("schema validation error: %w", err))
		return
	}
	if !result.Valid() {
		resp.WriteErrorString(http.StatusBadRequest, formatSchemaErrors(result.Errors()))
		return
	}

	var payload interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		resp.WriteError(http.StatusBadRequest, fmt.Errorf("payload decode failed: %w", err))
		return
	}

	log.Info().
		Str("webhook_path", webhook.Path).
		Interface("payload", payload).
		Msg("webhook payload accepted")

	webhook.TriggerCount += 1
	webhook.LastTriggered = time.Now().Unix()
	if err := n.services.NoticeWebhooks.Update(req.Request.Context(), webhook, "trigger_count", "last_triggered"); err != nil {
		log.Warn().Err(err).Int64("id", webhook.ID).Msg("update webhook stats failed")
	}

	resp.WriteHeader(http.StatusAccepted)
	resp.WriteEntity(map[string]interface{}{
		"status":  "accepted",
		"payload": payload,
	})
}

func formatSchemaErrors(errors []gojsonschema.ResultError) string {
	if len(errors) == 0 {
		return "payload does not conform to schema"
	}

	messages := make([]string, 0, len(errors))
	for _, e := range errors {
		messages = append(messages, e.String())
	}
	return strings.Join(messages, "; ")
}

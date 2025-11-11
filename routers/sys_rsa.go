package routers

import (
	"net/http"

	restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"

	"github.com/kuzane/devops/services"
)

type sysRSA struct {
	services *services.Services
}

func (s *sysRSA) router(register func(string) *restful.WebService, tags []string) []*restful.WebService {
	rsaWs := register("/sys/rsa")

	// 获取RSA公钥
	rsaWs.Route(rsaWs.GET("/public-key").To(s.getPublicKey).Doc("获取RSA公钥").
		Metadata(restfulOpenapi.KeyOpenAPITags, tags).
		Returns(200, "OK", map[string]string{"public_key": "string"}).
		Returns(500, "Internal Server Error", nil))

	return []*restful.WebService{rsaWs}
}

// getPublicKey 获取RSA公钥
func (s *sysRSA) getPublicKey(req *restful.Request, resp *restful.Response) {
	// 从配置中获取RSA公钥
	publicKey, err := s.services.Configs.Get(req.Request.Context(), "rsa_public_key")
	if err != nil {
		s.writeError(resp, http.StatusInternalServerError, "获取RSA公钥失败", err)
		return
	}

	// 返回公钥
	_ = resp.WriteAsJson(map[string]string{
		"public_key": publicKey,
	})
}

// writeError 写入错误响应
func (s *sysRSA) writeError(resp *restful.Response, statusCode int, message string, err error) {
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

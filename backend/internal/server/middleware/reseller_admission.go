package middleware

import (
	"net/http"
	"strings"

	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func TenantTaskLookup(c *gin.Context) reseller.Lookup {
	route := c.FullPath()
	method := c.Request.Method
	if method == http.MethodGet {
		if route == "/v1/images/tasks/:task_id" || route == "/images/tasks/:task_id" {
			return reseller.Lookup{Kind: "image", ID: c.Param("task_id")}
		}
		if route == "/v1/images/batches" || strings.HasPrefix(route, "/v1/images/batches/:id") {
			return reseller.Lookup{Kind: "batch", ID: c.Param("id")}
		}
		if (strings.HasPrefix(route, "/v1/videos/") || strings.HasPrefix(route, "/videos/")) && c.Param("request_id") != "" {
			return reseller.Lookup{Kind: "video", ID: c.Param("request_id")}
		}
		if strings.HasSuffix(route, "/contents/generations/tasks/:task_id") {
			return reseller.Lookup{Kind: "video", ID: service.SeedanceTaskKey(c.Param("task_id"))}
		}
	}
	return reseller.Lookup{}
}
func resolveTenantAdmission(c *gin.Context, s *service.APIKeyService, k *service.APIKey) (*service.APIKey, error) {
	ctx := c.Request.Context()
	if reseller.ID(ctx) == 0 {
		return resolveSmartRouteKey(c, s, k), nil
	}
	if reseller.TaskLookup(ctx).Kind != "" {
		return k, nil
	}
	model := groupModelAllowlistModelFromParams(c)
	spec := ""
	if (c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPatch) && !isStagedFilesUploadRoute(c) {
		body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
		if err != nil {
			return nil, err
		}
		requestmodel.ResetRequestBody(c.Request, body)
		if model == "" {
			model = requestmodel.FromBodyForRoute(c.FullPath(), c.GetHeader("Content-Type"), body)
		}
		if gjson.ValidBytes(body) {
			if size, ok := service.ClassifyImageBillingTier(gjson.GetBytes(body, "size").String()); ok {
				spec = size
			}
			if res, ok := service.LookupVideoBillingResolution(gjson.GetBytes(body, "resolution").String()); ok {
				spec = res
			}
			if strings.Contains(c.FullPath(), "/contents/generations/tasks") || strings.Contains(c.FullPath(), "/videos") {
				for _, item := range gjson.GetBytes(body, "content").Array() {
					if item.Get("type").String() == "video_url" {
						spec = service.VideoTokenPriceWithReference
						break
					}
				}
			}
		}
	}
	if model == "" {
		model = strings.TrimSpace(c.Query("model"))
	}
	ctx = reseller.WithRequestSpec(ctx, spec)
	c.Request = c.Request.WithContext(ctx)
	key := resolveSmartRouteKey(c, s, k)
	if key == nil {
		return nil, reseller.ErrPrice
	}
	if err := service.FreezeTenantRequest(ctx, key, model, spec); err != nil {
		return nil, err
	}
	return key, nil
}

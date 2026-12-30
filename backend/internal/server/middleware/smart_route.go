package middleware

import (
	"net/http"
	"strconv"
	"strings"

	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RouteGroupHeader reports which candidate group served a smart-routing
// request, so clients (and tests) can see failover happen.
const RouteGroupHeader = "X-Sub2API-Route-Group-ID"

// resolveSmartRouteKey swaps a smart-routing key onto its effective group for
// this request. It runs inside API-key auth, before group availability,
// subscription and balance checks, so every downstream consumer (platform
// dispatch, model allowlist, billing multiplier, subscription limits) sees
// the group that will actually serve the request. Non-smart keys and
// model-less reads (GET /models, usage, billing info) pass through untouched.
func resolveSmartRouteKey(c *gin.Context, apiKeyService *service.APIKeyService, apiKey *service.APIKey) *service.APIKey {
	if c == nil || c.Request == nil || apiKeyService == nil || !apiKey.SmartRoutingEnabled() {
		return apiKey
	}
	switch c.Request.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
	default:
		return apiKey
	}
	model := groupModelAllowlistModelFromParams(c)
	if model == "" {
		body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
		if err != nil {
			// Body read failures are reported by the existing downstream
			// readers with their established error envelopes; do not invent
			// a new one here, and do not route on a guess.
			return apiKey
		}
		requestmodel.ResetRequestBody(c.Request, body)
		model = requestmodel.FromBodyForRoute(c.FullPath(), c.GetHeader("Content-Type"), body)
	}
	if model == "" {
		model = strings.TrimSpace(c.Query("model"))
	}
	routed, decision := apiKeyService.ResolveSmartRoute(c.Request.Context(), apiKey, model)
	if decision != nil && decision.Group != nil {
		c.Header(RouteGroupHeader, strconv.FormatInt(decision.Group.ID, 10))
	}
	return routed
}

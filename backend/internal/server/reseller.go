package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// Scope is derived only from the HTTP Host at the trusted site ingress. Do not
// use a tenant query string, Origin, or any client-provided forwarding header.
func resellerHost(store *reseller.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/health" {
			c.Next()
			return
		}
		site, err := store.Resolve(c.Request.Context(), c.Request.Host)
		if err != nil {
			response.Error(c, 503, "站点信息暂不可用。")
			c.Abort()
			return
		}
		c.Request = c.Request.WithContext(reseller.WithScope(c.Request.Context(), reseller.Scope{Store: store, Site: site}))
		if site.Mode == "unbound" && path != "/api/v1/reseller/site" {
			response.NotFound(c, "域名未开通。")
			c.Abort()
			return
		}
		if site.ID > 0 {
			if site.Status != "active" && (strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1beta/") || path == "/messages" || path == "/responses") {
				response.Error(c, 402, reseller.ErrUnavailable.Message)
				c.Abort()
				return
			}
			if !customerRoute(c.FullPath()) || (site.Status == "sealed" && (path == "/api/v1/auth/register" || path == "/api/v1/auth/send-verify-code")) {
				response.NotFound(c, "当前站点没有此功能。")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
func customerRoute(path string) bool {
	switch path {
	case "/api/v1/reseller/site", "/api/v1/settings/public", "/setup/status", "/api/v1/auth/register", "/api/v1/auth/send-verify-code", "/api/v1/auth/login", "/api/v1/auth/login/2fa", "/api/v1/auth/me", "/api/v1/auth/logout", "/api/v1/auth/refresh", "/api/v1/auth/revoke-all-sessions",
		"/api/v1/user", "/api/v1/user/profile", "/api/v1/user/password", "/api/v1/user/platform-quotas", "/api/v1/user/totp/status", "/api/v1/user/passkeys", "/api/v1/user/account-bindings/email/send-code", "/api/v1/user/account-bindings/email",
		"/api/v1/groups/available", "/api/v1/groups/rates", "/api/v1/groups/:id/models", "/api/v1/keys", "/api/v1/keys/:id", "/api/v1/redeem", "/api/v1/redeem/history", "/api/v1/subscriptions/active", "/api/v1/subscriptions/progress":
		return true
	}
	return path == "/api/v1/usage" || strings.HasPrefix(path, "/api/v1/usage/") || strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1beta/") || path == "/models" || path == "/responses" || path == "/messages"
}

func registerReseller(v1 *gin.RouterGroup, store *reseller.Store, jwt middleware.JWTAuthMiddleware, admin middleware.AdminAuthMiddleware, audit middleware.AuditLogMiddleware, step middleware.StepUpAuthMiddleware, settings *service.SettingService, limit *middleware.PanelRateLimiter) {
	v1.GET("/reseller/site", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		site := reseller.From(c.Request.Context()).Site
		site.Enabled = settings.IsResellerEnabled(c.Request.Context())
		response.Success(c, site)
	})
	resellerGate := func(c *gin.Context) {
		if !settings.IsResellerEnabled(c.Request.Context()) {
			response.NotFound(c, "当前站点没有此功能。")
			c.Abort()
			return
		}
		c.Next()
	}
	owner := v1.Group("/reseller", resellerGate, gin.HandlerFunc(jwt), middleware.BackendModeUserGuard(settings), limit.Global(), gin.HandlerFunc(audit))
	console := v1.Group("/admin/resellers", resellerGate, gin.HandlerFunc(admin), limit.Global(), gin.HandlerFunc(audit), middleware.AdminComplianceGuard(settings), func(c *gin.Context) {
		if c.GetString("auth_method") != "jwt" {
			response.Forbidden(c, "请用管理员账号登录。")
			c.Abort()
			return
		}
		c.Next()
	})
	for _, route := range []struct {
		method, path string
		sensitive    bool
	}{
		{"GET", "/me", false}, {"POST", "/unlock", false}, {"PUT", "/pricing", false}, {"PUT", "/brand", false}, {"POST", "/domains", false}, {"DELETE", "/domains", false}, {"POST", "/domains/verify", false}, {"POST", "/codes/sold", false}, {"GET", "/codes/export", false}, {"GET", "/customers/:id", false}, {"POST", "/funds", true},
	} {
		h := []gin.HandlerFunc{}
		if route.sensitive {
			h = append(h, gin.HandlerFunc(step))
		}
		owner.Handle(route.method, route.path, append(h, resellerHandler(store, false, route.path))...)
	}
	for _, route := range []struct {
		method, path string
		sensitive    bool
	}{
		{"GET", "/tenants", false}, {"GET", "/tenants/:tenant", false}, {"GET", "/candidates", false}, {"GET", "/groups", false}, {"GET", "/codes", false}, {"GET", "/stats", false}, {"GET", "/tenants/:tenant/customers/:id", false},
		{"POST", "/tenants", true}, {"POST", "/rates", true}, {"POST", "/status", true}, {"POST", "/codes", true}, {"POST", "/codes/void", true}, {"POST", "/withdrawals", true},
	} {
		h := []gin.HandlerFunc{}
		if route.sensitive {
			h = append(h, gin.HandlerFunc(step))
		}
		console.Handle(route.method, route.path, append(h, resellerHandler(store, true, route.path))...)
	}
}

type resellerInput struct {
	reseller.Brand
	User      int64
	Tenant    int64
	ID        int64
	Host      string
	Status    string
	Batch     string
	Rates     map[int64]decimal.Decimal
	Count     int
	Face      int
	Action    string
	Operation string
	Method    string
	Amount    decimal.Decimal
	Remark    string
	Reason    string
}

func resellerHandler(s *reseller.Store, admin bool, route string) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := middleware.GetAuthSubjectFromContext(c)
		role, _ := middleware.GetUserRoleFromContext(c)
		ctx := c.Request.Context()
		if !ok || reseller.ID(ctx) != 0 || admin && role != service.RoleAdmin {
			response.Forbidden(c, "没有操作权限。")
			return
		}
		c.Header("Cache-Control", "private, no-store")
		var b resellerInput
		if c.Request.Method != http.MethodGet && c.Request.ContentLength != 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
			if err := c.ShouldBindJSON(&b); err != nil {
				response.BadRequest(c, "请检查提交的字段和金额。")
				return
			}
		}
		result, err := dispatchReseller(ctx, c, s, subject.UserID, admin, route, b)
		if err != nil {
			var problem *reseller.Error
			if errors.As(err, &problem) {
				response.Error(c, problem.Status, problem.Message)
				return
			}
			slog.Error("reseller operation failed", "route", route, "actor", subject.UserID, "error_type", fmt.Sprintf("%T", err))
			response.InternalError(c, "操作未完成，请稍后重试。")
			return
		}
		response.Success(c, result)
	}
}
func positiveID(raw string) int64 {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0
	}
	return id
}
func dispatchReseller(ctx context.Context, c *gin.Context, s *reseller.Store, uid int64, admin bool, route string, b resellerInput) (any, error) {
	if admin {
		return adminReseller(ctx, c, s, uid, route, b)
	}
	if route == "/me" {
		return s.Account(ctx, uid)
	}
	if route == "/unlock" {
		if strings.TrimSpace(b.Name) == "" || strings.TrimSpace(b.Reason) == "" {
			return nil, &reseller.Error{Status: 400, Message: "请填写分站名称和申请理由。"}
		}
		if _, err := s.OpenApplication(ctx, uid, uid, b.Rates, b.Name, b.Reason); err != nil {
			return nil, err
		}
		return s.Account(ctx, uid)
	}
	tid, err := s.Owned(ctx, uid)
	if err != nil {
		return nil, err
	}
	switch route {
	case "/pricing":
		err = s.SetPrices(ctx, tid, uid, b.Rates, false)
	case "/brand":
		err = s.Brand(ctx, tid, b.Brand)
	case "/domains":
		if c.Request.Method == "DELETE" {
			err = s.Unbind(ctx, tid, b.Host)
		} else {
			err = s.Bind(ctx, tid, b.Host)
		}
	case "/domains/verify":
		err = s.Verify(ctx, tid, b.Host)
	case "/codes/sold":
		err = s.MarkCodes(ctx, tid, b.ID, "", true)
	case "/codes/export":
		return s.Codes(ctx, tid, c.Query("batch"), true)
	case "/customers/:id":
		return s.Customer(ctx, tid, positiveID(c.Param("id")))
	case "/funds":
		err = s.Move(ctx, tid, uid, b.Action, b.Operation, b.Method, b.Amount)
	default:
		return nil, reseller.ErrMissing
	}
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, tid)
}
func adminReseller(ctx context.Context, c *gin.Context, s *reseller.Store, uid int64, route string, b resellerInput) (any, error) {
	var err error
	switch route {
	case "/tenants":
		if c.Request.Method == "GET" {
			return s.List(ctx)
		}
		b.Tenant, err = s.Open(ctx, b.User, uid, b.Rates)
	case "/tenants/:tenant":
		return s.Detail(ctx, positiveID(c.Param("tenant")))
	case "/tenants/:tenant/customers/:id":
		return s.Customer(ctx, positiveID(c.Param("tenant")), positiveID(c.Param("id")))
	case "/candidates":
		return s.Candidates(ctx, c.Query("search"))
	case "/groups":
		return s.ProspectiveGroups(ctx, positiveID(c.Query("user")))
	case "/stats":
		return s.Stats(ctx, c.Query("start"), c.Query("end"))
	case "/rates":
		err = s.SetPrices(ctx, b.Tenant, uid, b.Rates, true)
	case "/status":
		err = s.SetStatus(ctx, b.Tenant, b.Status)
	case "/codes":
		if c.Request.Method == "GET" {
			return s.Codes(ctx, 0, "", false)
		}
		batch, e := s.Issue(ctx, b.Tenant, b.Face, b.Count)
		if e != nil {
			return nil, e
		}
		return s.Codes(ctx, b.Tenant, batch, true)
	case "/codes/void":
		err = s.MarkCodes(ctx, b.Tenant, b.ID, b.Batch, false)
	case "/withdrawals":
		err = s.ResolveWithdrawal(ctx, b.Tenant, b.ID, uid, b.Status, b.Remark)
	default:
		return nil, reseller.ErrMissing
	}
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, b.Tenant)
}

package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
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
		if site.ID > 0 {
			allowRechargeFrame(c, site.Brand.RechargeURL)
		}
		if site.Mode == "unbound" && path != "/api/v1/reseller/site" {
			response.NotFound(c, "域名未开通。")
			c.Abort()
			return
		}
		if site.ID > 0 {
			if site.Status != "active" && (site.Status == "sealed" || middleware.TenantTaskLookup(c).Kind == "") && (strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1beta/") || path == "/messages" || path == "/responses") {
				response.Error(c, 402, reseller.ErrUnavailable.Message)
				c.Abort()
				return
			}
			// SPA 页面与静态资源不是 API，交给前端托管（线上 nginx / 本地 embed）。
			isAPI := strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1beta/") || path == "/models" || path == "/responses" || path == "/messages" || path == "/setup/status"
			if isAPI && (!customerRoute(c.FullPath()) || (site.Status == "sealed" && (path == "/api/v1/auth/register" || path == "/api/v1/auth/send-verify-code"))) {
				response.NotFound(c, "当前站点没有此功能。")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// allowRechargeFrame 把子站充值域名加入 CSP frame-src，充值页直接 iframe
// 嵌入（用户自己 IP 加载）。主站充值域名已由 custom_menu_items 注入。
func allowRechargeFrame(c *gin.Context, rechargeURL string) {
	u, err := url.Parse(strings.TrimSpace(rechargeURL))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return
	}
	origin := "https://" + u.Host
	policy := c.Writer.Header().Get("Content-Security-Policy")
	if policy == "" || strings.Contains(policy, origin) {
		return
	}
	if i := strings.Index(policy, "frame-src "); i >= 0 {
		c.Writer.Header().Set("Content-Security-Policy", policy[:i+len("frame-src ")]+origin+" "+policy[i+len("frame-src "):])
	}
}

// customerRoute 是子站（租户域名）可达的 API 白名单，与前端子站导航对齐：
// 主站用户页全套。租户隔离不在这里做：JWT 带 tenant 且 auth 中间件校验
// user.TenantID 与站点一致，用户维度接口只操作本人数据，分组/倍率走
// 零售价（GetAvailableGroups/GetUserGroupRates 的租户分支）。
// 不放行：主站支付（payment/orders）、账号托管（进主站池子）、代理面板
// （reseller/admin）、公告与首页定价（主站内容/主站倍率）、OAuth 第三方登录。
func customerRoute(path string) bool {
	switch path {
	case "/api/v1/reseller/site", "/api/v1/settings/public", "/setup/status",
		// 认证：注册/登录/找回密码/Passkey 登录
		"/api/v1/auth/register", "/api/v1/auth/send-verify-code", "/api/v1/auth/login", "/api/v1/auth/login/2fa",
		"/api/v1/auth/me", "/api/v1/auth/logout", "/api/v1/auth/refresh", "/api/v1/auth/revoke-all-sessions",
		"/api/v1/auth/forgot-password", "/api/v1/auth/reset-password",
		"/api/v1/auth/validate-promo-code", "/api/v1/auth/validate-invitation-code",
		"/api/v1/auth/passkey/login/begin", "/api/v1/auth/passkey/login/finish",
		// 个人主页：资料/密码/配额/邀请返利/邮箱绑定/通知邮箱/TOTP/Passkey/MCP 授权
		"/api/v1/user", "/api/v1/user/profile", "/api/v1/user/password", "/api/v1/user/platform-quotas",
		"/api/v1/user/aff", "/api/v1/user/aff/transfer",
		"/api/v1/user/account-bindings/email/send-code", "/api/v1/user/account-bindings/email",
		"/api/v1/user/account-bindings/:provider",
		"/api/v1/user/api-keys/:id/usage/daily",
		"/api/v1/user/notify-email/send-code", "/api/v1/user/notify-email/verify",
		"/api/v1/user/notify-email/toggle", "/api/v1/user/notify-email",
		"/api/v1/user/totp/status", "/api/v1/user/totp/verification-method", "/api/v1/user/totp/send-code",
		"/api/v1/user/totp/setup", "/api/v1/user/totp/enable", "/api/v1/user/totp/disable", "/api/v1/user/totp/step-up",
		"/api/v1/user/passkeys", "/api/v1/user/passkeys/register/begin", "/api/v1/user/passkeys/register/finish",
		"/api/v1/user/passkeys/:id",
		"/api/v1/user/mcp/config", "/api/v1/user/mcp/grants", "/api/v1/user/mcp/grants/:id", "/api/v1/user/mcp/authorize",
		// 分组/密钥（含批量密钥）/可用渠道/模型广场
		"/api/v1/groups/available", "/api/v1/groups/rates", "/api/v1/groups/:id/models",
		"/api/v1/keys", "/api/v1/keys/:id", "/api/v1/batch-keys", "/api/v1/batch-keys/:batch_id",
		"/api/v1/channels/available", "/api/v1/model-plaza",
		// 兑换/订阅/渠道状态
		"/api/v1/redeem", "/api/v1/redeem/history",
		"/api/v1/subscriptions", "/api/v1/subscriptions/active", "/api/v1/subscriptions/progress", "/api/v1/subscriptions/summary",
		"/api/v1/channel-monitors", "/api/v1/channel-monitors/:id/status":
		return true
	}
	// 用量全套、Agent、抽奖、渠道状态 v2 均为本人维度接口，整组放行。
	// 网关（/v1 等）走密钥认证，租户密钥在 GetByKey 校验租户并套零售报价。
	return strings.HasPrefix(path, "/api/v3/contents/generations/tasks") || path == "/api/v1/usage" || strings.HasPrefix(path, "/api/v1/usage/") ||
		strings.HasPrefix(path, "/api/v1/agent/") ||
		strings.HasPrefix(path, "/api/v1/lottery/") ||
		strings.HasPrefix(path, "/api/v1/channel-monitor-v2/") ||
		strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1beta/") ||
		path == "/models" || path == "/responses" || path == "/messages"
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
		{"GET", "/me", false}, {"GET", "/summary", false},
		{"GET", "/catalog", false}, {"GET", "/catalog/:group/items", false}, {"GET", "/catalog/changes", false}, {"POST", "/catalog/preview", false}, {"PATCH", "/catalog", false}, {"POST", "/catalog/quick-list", false}, {"POST", "/unlock", false}, {"PUT", "/pricing", false}, {"PUT", "/brand", false}, {"POST", "/domains", false}, {"DELETE", "/domains", false}, {"POST", "/domains/verify", false}, {"POST", "/codes/sold", false}, {"GET", "/codes/export", false}, {"GET", "/customers/:id", false}, {"POST", "/funds", true},
		// Customer management, bound to the owner's own tenant. Money
		// movement and password reset are step-up sensitive like /funds.
		{"POST", "/customers/:id/balance", true}, {"POST", "/customers/:id/password", true},
		{"POST", "/customers/:id/status", false}, {"POST", "/customers/:id/limits", false},
		{"POST", "/customers/:id/notes", false}, {"POST", "/customers/:id/group-rates", false},
		{"POST", "/customers/:id/keys/:keyId/status", false},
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
		{"GET", "/catalog", false}, {"GET", "/catalog/:group/items", false}, {"GET", "/catalog/changes", false}, {"POST", "/catalog/preview", false}, {"PATCH", "/catalog", true},
		{"GET", "/tenants/:tenant/catalog", false}, {"GET", "/tenants/:tenant/catalog/:group/items", false}, {"GET", "/tenants/:tenant/catalog/changes", false}, {"POST", "/tenants/:tenant/catalog/preview", false}, {"PATCH", "/tenants/:tenant/catalog", true},
		{"POST", "/tenants", true}, {"POST", "/rates", true}, {"POST", "/status", true}, {"POST", "/codes", true}, {"POST", "/codes/void", true}, {"POST", "/withdrawals", true},
		// Admin mirror of customer management; all writes step-up sensitive.
		{"POST", "/tenants/:tenant/customers/:id/balance", true}, {"POST", "/tenants/:tenant/customers/:id/password", true},
		{"POST", "/tenants/:tenant/customers/:id/status", true}, {"POST", "/tenants/:tenant/customers/:id/limits", true},
		{"POST", "/tenants/:tenant/customers/:id/notes", true}, {"POST", "/tenants/:tenant/customers/:id/group-rates", true},
		{"POST", "/tenants/:tenant/customers/:id/keys/:keyId/status", true},
	} {
		h := []gin.HandlerFunc{}
		if route.sensitive {
			h = append(h, gin.HandlerFunc(step))
		}
		console.Handle(route.method, route.path, append(h, resellerHandler(store, true, route.path))...)
	}
}

type resellerInput struct {
	Patch reseller.CatalogPatch `json:"patch"`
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
	// Admin opening mode: "direct" (no fee) or "charge" (standard fee).
	// Empty keeps the legacy charged opening.
	Mode string `json:"mode"`
	// Customer management. Amounts and rates accept JSON strings or numbers.
	Direction   string                     `json:"direction"`
	OperationID string                     `json:"operationId"`
	Password    string                     `json:"password"`
	Concurrency *int                       `json:"concurrency"`
	RPMLimit    *int                       `json:"rpmLimit"`
	RPMLimitAlt *int                       `json:"rpm_limit"`
	Notes       *string                    `json:"notes"`
	GroupRates  map[int64]*decimal.Decimal `json:"groupRates"`
}

func (b resellerInput) operationID() string {
	if b.OperationID != "" {
		return b.OperationID
	}
	return b.Operation
}
func (b resellerInput) rpmLimit() *int {
	if b.RPMLimit != nil {
		return b.RPMLimit
	}
	return b.RPMLimitAlt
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
	if strings.HasPrefix(route, "/catalog") || strings.HasPrefix(route, "/tenants/:tenant/catalog") {
		var tid int64
		var err error
		if !admin {
			tid, err = s.Owned(ctx, uid)
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(route, "/tenants/") {
			tid = positiveID(c.Param("tenant"))
			if tid == 0 {
				return nil, reseller.ErrMissing
			}
		}
		switch strings.TrimPrefix(route, "/tenants/:tenant") {
		case "/catalog/changes":
			return s.CatalogHistory(ctx, tid, admin, queryInt(c, "page"))
		case "/catalog/preview":
			return s.ChangeCatalog(ctx, uid, tid, admin, false, b.Patch)
		case "/catalog/quick-list":
			if admin {
				return nil, reseller.ErrMissing
			}
			return s.QuickList(ctx, uid, tid, b.operationID())
		case "/catalog":
			if c.Request.Method == http.MethodPatch {
				return s.ChangeCatalog(ctx, uid, tid, admin, true, b.Patch)
			}
		case "/catalog/:group/items":
			if positiveID(c.Param("group")) == 0 {
				return nil, reseller.ErrMissing
			}
		default:
			return nil, reseller.ErrMissing
		}
		return s.Catalog(ctx, tid, admin, reseller.CatalogFilter{Page: queryInt(c, "page"), Limit: queryInt(c, "limit"), Group: positiveID(c.Param("group")), Provider: c.Query("provider"), Capability: c.Query("capability"), Unit: c.Query("unit"), Search: c.Query("search"), Status: c.Query("status")})
	}
	if admin {
		return adminReseller(ctx, c, s, uid, route, b)
	}
	if route == "/summary" {
		return s.Summary(ctx, uid)
	}
	if route == "/me" {
		return s.Account(ctx, uid)
	}
	if route == "/unlock" {
		if strings.TrimSpace(b.Name) == "" {
			return nil, &reseller.Error{Status: 400, Message: "请填写分站名称。"}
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
		return s.CustomerPage(ctx, tid, positiveID(c.Param("id")), queryInt(c, "limit"), queryInt(c, "offset"))
	case "/customers/:id/balance", "/customers/:id/password", "/customers/:id/status",
		"/customers/:id/limits", "/customers/:id/notes", "/customers/:id/group-rates",
		"/customers/:id/keys/:keyId/status":
		return customerAction(ctx, c, s, tid, positiveID(c.Param("id")), uid, route, b)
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
		switch b.Mode {
		case "", "charge":
			b.Tenant, err = s.OpenAdmin(ctx, b.User, uid, b.Rates, true)
		case "direct":
			b.Tenant, err = s.OpenAdmin(ctx, b.User, uid, b.Rates, false)
		default:
			return nil, &reseller.Error{Status: 400, Message: "开通方式仅支持直接开通或扣费开通。"}
		}
	case "/tenants/:tenant":
		return s.Detail(ctx, positiveID(c.Param("tenant")))
	case "/tenants/:tenant/customers/:id":
		return s.CustomerPage(ctx, positiveID(c.Param("tenant")), positiveID(c.Param("id")), queryInt(c, "limit"), queryInt(c, "offset"))
	case "/tenants/:tenant/customers/:id/balance", "/tenants/:tenant/customers/:id/password",
		"/tenants/:tenant/customers/:id/status", "/tenants/:tenant/customers/:id/limits",
		"/tenants/:tenant/customers/:id/notes", "/tenants/:tenant/customers/:id/group-rates",
		"/tenants/:tenant/customers/:id/keys/:keyId/status":
		return customerAction(ctx, c, s, positiveID(c.Param("tenant")), positiveID(c.Param("id")), uid, route, b)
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

func queryInt(c *gin.Context, name string) int {
	n, _ := strconv.Atoi(c.Query(name))
	return n
}

// customerAction runs one customer-management write and returns the refreshed
// customer detail, plus action-specific extras (transfer outcome, generated
// temporary password). The tenant ID is owner-derived on owner routes and
// path-derived on admin routes; the store binds every write to it.
func customerAction(ctx context.Context, c *gin.Context, s *reseller.Store, tid, cid, actor int64, route string, b resellerInput) (any, error) {
	if tid <= 0 || cid <= 0 {
		return nil, reseller.ErrMissing
	}
	extra := reseller.Row{}
	var err error
	switch {
	case strings.HasSuffix(route, "/balance"):
		var transfer reseller.TransferResult
		transfer, err = s.CustomerBalance(ctx, tid, cid, actor, b.Direction, b.operationID(), b.Remark, b.Amount)
		if err == nil {
			extra["transfer"] = transfer
		}
	case strings.HasSuffix(route, "/password"):
		var generated string
		generated, err = s.ResetCustomerPassword(ctx, tid, cid, actor, b.Password)
		if err == nil && generated != "" {
			extra["temporaryPassword"] = generated
		}
	case strings.HasSuffix(route, "/keys/:keyId/status"):
		err = s.SetCustomerKeyStatus(ctx, tid, cid, actor, positiveID(c.Param("keyId")), b.Status)
	case strings.HasSuffix(route, "/status"):
		err = s.SetCustomerStatus(ctx, tid, cid, actor, b.Status)
	case strings.HasSuffix(route, "/limits"):
		err = s.SetCustomerLimits(ctx, tid, cid, actor, b.Concurrency, b.rpmLimit())
	case strings.HasSuffix(route, "/notes"):
		if b.Notes == nil {
			return nil, &reseller.Error{Status: 400, Message: "请填写备注。"}
		}
		err = s.SetCustomerNotes(ctx, tid, cid, actor, *b.Notes)
	case strings.HasSuffix(route, "/group-rates"):
		err = s.SetCustomerGroupRates(ctx, tid, cid, actor, b.GroupRates)
	default:
		return nil, reseller.ErrMissing
	}
	if err != nil {
		return nil, err
	}
	detail, err := s.CustomerPage(ctx, tid, cid, queryInt(c, "limit"), queryInt(c, "offset"))
	if err != nil {
		return nil, err
	}
	for key, value := range extra {
		detail[key] = value
	}
	return detail, nil
}

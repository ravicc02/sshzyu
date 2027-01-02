// Package handler provides HTTP request handlers for the application.
package handler

import (
	"context"
	"errors"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// APIKeyHandler handles API key-related requests
type APIKeyHandler struct {
	apiKeyService *service.APIKeyService
}

// NewAPIKeyHandler creates a new APIKeyHandler
func NewAPIKeyHandler(apiKeyService *service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: apiKeyService,
	}
}

// CreateAPIKeyRequest represents the create API key request payload
type CreateAPIKeyRequest struct {
	AllowedModels     []string `json:"allowed_models" binding:"max=200"`
	QuotaTokens       int64    `json:"quota_tokens" binding:"gte=0"`
	RateLimit5hTokens int64    `json:"rate_limit_5h_tokens" binding:"gte=0"`
	RateLimit1dTokens int64    `json:"rate_limit_1d_tokens" binding:"gte=0"`
	RateLimit7dTokens int64    `json:"rate_limit_7d_tokens" binding:"gte=0"`
	Name              string   `json:"name" binding:"required"`
	GroupID           *int64   `json:"group_id"` // nullable
	SmartRouting      bool     `json:"smart_routing"`
	RouteGroupIDs     []int64  `json:"route_group_ids" binding:"max=10"`
	CustomKey         *string  `json:"custom_key"`      // 可选的自定义key
	IPWhitelist       []string `json:"ip_whitelist"`    // IP 白名单
	IPBlacklist       []string `json:"ip_blacklist"`    // IP 黑名单
	Quota             *float64 `json:"quota"`           // 配额限制 (USD)
	ExpiresInDays     *int     `json:"expires_in_days"` // 过期天数

	// Rate limit fields (0 = unlimited)
	RateLimit5h *float64 `json:"rate_limit_5h"`
	RateLimit1d *float64 `json:"rate_limit_1d"`
	RateLimit7d *float64 `json:"rate_limit_7d"`
}

type CreateAPIKeyBatchRequest struct {
	AllowedModels []string `json:"allowed_models" binding:"max=200"`
	Name          string   `json:"name" binding:"max=100"`
	GroupID       int64    `json:"group_id" binding:"required,gt=0"`
	Count         int      `json:"count" binding:"required,min=1,max=50"`
	Quota         float64  `json:"quota" binding:"gte=0"`
	QuotaTokens   int64    `json:"quota_tokens" binding:"gte=0"`
}

type apiKeyBatchSummaryResponse struct {
	BatchID              string     `json:"batch_id"`
	BatchName            string     `json:"batch_name"`
	GroupID              *int64     `json:"group_id"`
	GroupName            string     `json:"group_name"`
	GroupPlatform        string     `json:"group_platform"`
	KeyCount             int64      `json:"key_count"`
	ActiveKeyCount       int64      `json:"active_key_count"`
	QuotaPerKey          float64    `json:"quota_per_key"`
	QuotaTotal           float64    `json:"quota_total"`
	QuotaUsedTotal       float64    `json:"quota_used_total"`
	QuotaTokensPerKey    int64      `json:"quota_tokens_per_key"`
	QuotaTokensTotal     int64      `json:"quota_tokens_total"`
	QuotaTokensUsedTotal int64      `json:"quota_tokens_used_total"`
	CreatedAt            time.Time  `json:"created_at"`
	LastUsedAt           *time.Time `json:"last_used_at"`
}

func apiKeyBatchSummaryToResponse(item service.APIKeyBatchSummary) apiKeyBatchSummaryResponse {
	return apiKeyBatchSummaryResponse{
		BatchID:              item.BatchID,
		BatchName:            item.BatchName,
		GroupID:              item.GroupID,
		GroupName:            item.GroupName,
		GroupPlatform:        item.GroupPlatform,
		KeyCount:             item.KeyCount,
		ActiveKeyCount:       item.ActiveKeyCount,
		QuotaPerKey:          item.QuotaPerKey,
		QuotaTotal:           item.QuotaTotal,
		QuotaUsedTotal:       item.QuotaUsedTotal,
		QuotaTokensPerKey:    item.QuotaTokensPerKey,
		QuotaTokensTotal:     item.QuotaTokensTotal,
		QuotaTokensUsedTotal: item.QuotaTokensUsedTotal,
		CreatedAt:            item.CreatedAt,
		LastUsedAt:           item.LastUsedAt,
	}
}

// UpdateAPIKeyRequest represents the update API key request payload
type UpdateAPIKeyRequest struct {
	AllowedModels     *[]string `json:"allowed_models" binding:"omitempty,max=200"`
	QuotaTokens       *int64    `json:"quota_tokens" binding:"omitempty,gte=0"`
	RateLimit5hTokens *int64    `json:"rate_limit_5h_tokens" binding:"omitempty,gte=0"`
	RateLimit1dTokens *int64    `json:"rate_limit_1d_tokens" binding:"omitempty,gte=0"`
	RateLimit7dTokens *int64    `json:"rate_limit_7d_tokens" binding:"omitempty,gte=0"`
	Name              string    `json:"name"`
	GroupID           *int64    `json:"group_id"`
	SmartRouting      *bool     `json:"smart_routing"`
	RouteGroupIDs     *[]int64  `json:"route_group_ids" binding:"omitempty,max=10"`
	Status            string    `json:"status" binding:"omitempty,oneof=active inactive"`
	IPWhitelist       *[]string `json:"ip_whitelist"` // IP 白名单（nil 不修改，空数组清空）
	IPBlacklist       *[]string `json:"ip_blacklist"` // IP 黑名单（nil 不修改，空数组清空）
	Quota             *float64  `json:"quota"`        // 配额限制 (USD), 0=无限制
	ExpiresAt         *string   `json:"expires_at"`   // 过期时间 (ISO 8601)
	ResetQuota        *bool     `json:"reset_quota"`  // 重置已用配额

	// Rate limit fields (nil = no change, 0 = unlimited)
	RateLimit5h         *float64 `json:"rate_limit_5h"`
	RateLimit1d         *float64 `json:"rate_limit_1d"`
	RateLimit7d         *float64 `json:"rate_limit_7d"`
	ResetRateLimitUsage *bool    `json:"reset_rate_limit_usage"` // 重置限速用量
}

func validAPIKeyLimit(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 }

func validateAPIKeyCreateRequest(req CreateAPIKeyRequest) error {
	if req.Quota != nil && !validAPIKeyLimit(*req.Quota) {
		return errors.New("invalid quota")
	}
	if req.RateLimit5h != nil && !validAPIKeyLimit(*req.RateLimit5h) {
		return errors.New("invalid rate_limit_5h")
	}
	if req.RateLimit1d != nil && !validAPIKeyLimit(*req.RateLimit1d) {
		return errors.New("invalid rate_limit_1d")
	}
	if req.RateLimit7d != nil && !validAPIKeyLimit(*req.RateLimit7d) {
		return errors.New("invalid rate_limit_7d")
	}
	if req.ExpiresInDays != nil && *req.ExpiresInDays <= 0 {
		return errors.New("invalid expires_in_days")
	}
	return nil
}

func validateAPIKeyUpdateRequest(req UpdateAPIKeyRequest) error {
	if req.Quota != nil && !validAPIKeyLimit(*req.Quota) {
		return errors.New("invalid quota")
	}
	if req.RateLimit5h != nil && !validAPIKeyLimit(*req.RateLimit5h) {
		return errors.New("invalid rate_limit_5h")
	}
	if req.RateLimit1d != nil && !validAPIKeyLimit(*req.RateLimit1d) {
		return errors.New("invalid rate_limit_1d")
	}
	if req.RateLimit7d != nil && !validAPIKeyLimit(*req.RateLimit7d) {
		return errors.New("invalid rate_limit_7d")
	}
	return nil
}

// List handles listing user's API keys with pagination
// GET /api/v1/api-keys
func (h *APIKeyHandler) List(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{
		Page:      page,
		PageSize:  pageSize,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Parse filter parameters
	var filters service.APIKeyListFilters
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		if len(search) > 100 {
			search = search[:100]
		}
		filters.Search = search
	}
	filters.Status = c.Query("status")
	if groupIDStr := c.Query("group_id"); groupIDStr != "" {
		gid, err := strconv.ParseInt(groupIDStr, 10, 64)
		if err == nil {
			filters.GroupID = &gid
		}
	}

	keys, result, err := h.apiKeyService.List(c.Request.Context(), subject.UserID, params, filters)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.APIKey, 0, len(keys))
	if scope := reseller.From(c.Request.Context()); scope.Site.ID > 0 {
		prices, err := scope.Store.CustomerRatesFor(c.Request.Context(), scope.Site.ID, subject.UserID)
		if err != nil {
			response.InternalError(c, "无法读取分组价格")
			return
		}
		c.Set("reseller_retail_rates", prices)
	}
	for i := range keys {
		out = append(out, customerKey(c, &keys[i]))
	}
	response.Paginated(c, out, result.Total, page, pageSize)
}

// GetByID handles getting a single API key
// GET /api/v1/api-keys/:id
func (h *APIKeyHandler) GetByID(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	key, err := h.apiKeyService.GetByID(c.Request.Context(), keyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// 验证所有权
	if key.UserID != subject.UserID {
		response.NotFound(c, "API key not found")
		return
	}

	response.Success(c, customerKey(c, key))
}

// Create handles creating a new API key
// POST /api/v1/api-keys
func (h *APIKeyHandler) Create(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := validateAPIKeyCreateRequest(req); err != nil {
		response.BadRequest(c, "Invalid request: numeric limits must be finite and non-negative, and expires_in_days must be greater than zero")
		return
	}

	svcReq := service.CreateAPIKeyRequest{
		AllowedModels: req.AllowedModels, QuotaTokens: req.QuotaTokens,
		RateLimit5hTokens: req.RateLimit5hTokens, RateLimit1dTokens: req.RateLimit1dTokens, RateLimit7dTokens: req.RateLimit7dTokens,
		Name:          req.Name,
		GroupID:       req.GroupID,
		SmartRouting:  req.SmartRouting,
		RouteGroupIDs: req.RouteGroupIDs,
		CustomKey:     req.CustomKey,
		IPWhitelist:   req.IPWhitelist,
		IPBlacklist:   req.IPBlacklist,
		ExpiresInDays: req.ExpiresInDays,
	}
	if req.Quota != nil {
		svcReq.Quota = *req.Quota
	}
	if req.RateLimit5h != nil {
		svcReq.RateLimit5h = *req.RateLimit5h
	}
	if req.RateLimit1d != nil {
		svcReq.RateLimit1d = *req.RateLimit1d
	}
	if req.RateLimit7d != nil {
		svcReq.RateLimit7d = *req.RateLimit7d
	}

	executeUserIdempotentJSON(c, "user.api_keys.create", req, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		key, err := h.apiKeyService.Create(ctx, subject.UserID, svcReq)
		if err != nil {
			return nil, err
		}
		return customerKey(c, key), nil
	})
}

// ListBatches lists the current user's batch-generated API key sets.
// GET /api/v1/batch-keys
func (h *APIKeyHandler) ListBatches(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.apiKeyService.ListBatches(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]apiKeyBatchSummaryResponse, 0, len(items))
	for _, item := range items {
		out = append(out, apiKeyBatchSummaryToResponse(item))
	}
	response.Success(c, gin.H{"items": out})
}

// CreateBatch creates a set of independent keys in one batch.
// POST /api/v1/batch-keys
func (h *APIKeyHandler) CreateBatch(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req CreateAPIKeyBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if !validAPIKeyLimit(req.Quota) || (req.Quota > 0) == (req.QuotaTokens > 0) {
		response.BadRequest(c, "Invalid request: select exactly one of balance quota or token quota")
		return
	}
	executeUserIdempotentJSON(c, "user.api_key_batches.create", req, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		keys, err := h.apiKeyService.CreateBatch(ctx, subject.UserID, service.CreateAPIKeyBatchRequest{
			Name: req.Name, GroupID: req.GroupID, Count: req.Count, Quota: req.Quota, QuotaTokens: req.QuotaTokens, AllowedModels: req.AllowedModels,
		})
		if err != nil {
			return nil, err
		}
		out := make([]dto.APIKey, 0, len(keys))
		for i := range keys {
			out = append(out, customerKey(c, &keys[i]))
		}
		return gin.H{"items": out}, nil
	})
}

// GetBatch lists every key in one batch owned by the current user.
// GET /api/v1/batch-keys/:batch_id
func (h *APIKeyHandler) GetBatch(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	keys, err := h.apiKeyService.ListBatchKeys(c.Request.Context(), subject.UserID, c.Param("batch_id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.APIKey, 0, len(keys))
	for i := range keys {
		out = append(out, customerKey(c, &keys[i]))
	}
	response.Success(c, gin.H{"items": out})
}

// Update handles updating an API key
// PUT /api/v1/api-keys/:id
func (h *APIKeyHandler) Update(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := validateAPIKeyUpdateRequest(req); err != nil {
		response.BadRequest(c, "Invalid request: numeric limits must be finite and non-negative")
		return
	}

	svcReq := service.UpdateAPIKeyRequest{
		AllowedModels: req.AllowedModels, QuotaTokens: req.QuotaTokens,
		RateLimit5hTokens: req.RateLimit5hTokens, RateLimit1dTokens: req.RateLimit1dTokens, RateLimit7dTokens: req.RateLimit7dTokens,
		SmartRouting:        req.SmartRouting,
		RouteGroupIDs:       req.RouteGroupIDs,
		IPWhitelist:         req.IPWhitelist,
		IPBlacklist:         req.IPBlacklist,
		Quota:               req.Quota,
		ResetQuota:          req.ResetQuota,
		RateLimit5h:         req.RateLimit5h,
		RateLimit1d:         req.RateLimit1d,
		RateLimit7d:         req.RateLimit7d,
		ResetRateLimitUsage: req.ResetRateLimitUsage,
	}
	if req.Name != "" {
		svcReq.Name = &req.Name
	}
	svcReq.GroupID = req.GroupID
	if req.Status != "" {
		svcReq.Status = &req.Status
	}
	// Parse expires_at if provided
	if req.ExpiresAt != nil {
		if *req.ExpiresAt == "" {
			// Empty string means clear expiration
			svcReq.ExpiresAt = nil
			svcReq.ClearExpiration = true
		} else {
			t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
			if err != nil {
				response.BadRequest(c, "Invalid expires_at format: "+err.Error())
				return
			}
			svcReq.ExpiresAt = &t
		}
	}

	key, err := h.apiKeyService.Update(c.Request.Context(), keyID, subject.UserID, svcReq)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, customerKey(c, key))
}

// Delete handles deleting an API key
// DELETE /api/v1/api-keys/:id
func (h *APIKeyHandler) Delete(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	err = h.apiKeyService.Delete(c.Request.Context(), keyID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"message": "API key deleted successfully"})
}

// GetAvailableGroups 获取用户可以绑定的分组列表
// GET /api/v1/groups/available
func (h *APIKeyHandler) GetAvailableGroups(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	groups, err := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	var quotes map[int64]reseller.Quote
	if scope := reseller.From(c.Request.Context()); scope.Site.ID > 0 {
		quotes, err = scope.Store.CustomerQuotes(c.Request.Context(), scope.Site.ID, subject.UserID, nil)
		if err != nil {
			response.InternalError(c, "无法读取本站报价。")
			return
		}
		c.Header("Cache-Control", "private, no-store")
	}
	out := make([]dto.Group, 0, len(groups))
	for i := range groups {
		g := dto.GroupFromService(&groups[i]).Localized(c.GetHeader("Accept-Language"))
		if quotes != nil {
			q, ok := quotes[g.ID]
			if !ok {
				continue
			}
			g = retailGroup(g, q.Retail.InexactFloat64(), q.Offers())
		}
		out = append(out, *g)
	}
	response.Success(c, out)
}

// GetUserGroupRates 获取当前用户的专属分组倍率配置
// GET /api/v1/groups/rates
func (h *APIKeyHandler) GetUserGroupRates(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	rates, err := h.apiKeyService.GetUserGroupRates(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, rates)
}

func customerKey(c *gin.Context, key *service.APIKey) dto.APIKey {
	out := dto.APIKeyFromService(key).Localized(c.GetHeader("Accept-Language"))
	// 子站与主站同套：本人密钥完整返回（复制/使用/生图都依赖完整密钥），
	// 仅分组倍率换成零售价。
	if scope := reseller.From(c.Request.Context()); scope.Site.ID > 0 {
		if out.Group != nil && key.GroupID != nil {
			cached, _ := c.Get("reseller_retail_rates")
			rates, ok := cached.(map[int64]float64)
			if !ok {
				rates, _ = scope.Store.CustomerRatesFor(c.Request.Context(), scope.Site.ID, key.UserID)
				c.Set("reseller_retail_rates", rates)
			}
			if retail, available := rates[*key.GroupID]; available {
				out.Group = retailGroup(out.Group, retail, nil)
			} else {
				out.Group = nil
			}
		}
	}
	return *out
}

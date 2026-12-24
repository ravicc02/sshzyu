package service

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Subscription model limit types. The unit of a model limit follows the
// subscription group's primary quota type at assign time (see
// Group.PrimaryQuotaType); the type is snapshotted on the limit row so a
// later group quota-mode change does not silently reinterpret stored values.
const (
	SubscriptionModelLimitTypeUSD      = "usd"
	SubscriptionModelLimitTypeTokens   = "tokens"
	SubscriptionModelLimitTypeRequests = "requests"
)

// MaxSubscriptionModelLimits caps how many available models one subscription
// assignment may carry.
const MaxSubscriptionModelLimits = 100

var (
	ErrInvalidSubscriptionModelLimits = infraerrors.BadRequest(
		"INVALID_MODEL_LIMITS", "invalid available models")
	// ErrSubscriptionModelNotAvailable is the gateway 404 for a requested
	// model outside the subscription's configured available models, mirroring
	// the group model allowlist's `Model %q is not available for this group`.
	ErrSubscriptionModelNotAvailable = infraerrors.NotFound(
		"SUBSCRIPTION_MODEL_NOT_AVAILABLE", "model is not available for this subscription")
)

// SubscriptionModelNotAvailableError builds the 404 naming the requested
// model that is not among the subscription's available models.
func SubscriptionModelNotAvailableError(model string) error {
	model = strings.TrimSpace(model)
	return infraerrors.Newf(http.StatusNotFound, "SUBSCRIPTION_MODEL_NOT_AVAILABLE",
		"Model %q is not available for this subscription", model).
		WithMetadata(map[string]string{"model": model})
}

func invalidAvailableModelsError(metadata map[string]string, format string, args ...any) error {
	return infraerrors.Newf(http.StatusBadRequest, "INVALID_MODEL_LIMITS", format, args...).
		WithMetadata(metadata)
}

// SubscriptionModelLimitInput is one entry of the assign/bulk-assign
// model_limits field: one available model plus its per-window limits. A nil
// limit means unlimited for that window; at least one window must be set
// to a value > 0, and an explicit 0 is invalid.
type SubscriptionModelLimitInput struct {
	Model        string   `json:"model"`
	DailyLimit   *float64 `json:"daily_limit"`
	WeeklyLimit  *float64 `json:"weekly_limit"`
	MonthlyLimit *float64 `json:"monthly_limit"`
}

// SubscriptionModelLimit is a stored per-model limit plus its current window
// usage. Limit and usage values are expressed in LimitType units.
type SubscriptionModelLimit struct {
	Model        string
	LimitType    string
	DailyLimit   *float64
	WeeklyLimit  *float64
	MonthlyLimit *float64
	DailyUsage   float64
	WeeklyUsage  float64
	MonthlyUsage float64
}

// PrimaryQuotaType infers the group's primary subscription quota type,
// mirroring the admin UI's inferSubscriptionQuotaMode: request quotas only
// when they are the sole family present, token quotas when present without
// USD quotas, USD otherwise (including no quotas at all and mixed families,
// where USD wins). Group-level limits of the other families keep being
// enforced at group scope; per-model limits only track this primary type.
func (g *Group) PrimaryQuotaType() string {
	if g == nil {
		return SubscriptionModelLimitTypeUSD
	}
	hasUSD := g.DailyLimitUSD != nil || g.WeeklyLimitUSD != nil || g.MonthlyLimitUSD != nil
	hasTokens := g.DailyTokenLimit != nil || g.WeeklyTokenLimit != nil || g.MonthlyTokenLimit != nil
	hasRequests := g.DailyRequestLimit != nil || g.WeeklyRequestLimit != nil || g.MonthlyRequestLimit != nil
	if hasRequests && !hasUSD && !hasTokens {
		return SubscriptionModelLimitTypeRequests
	}
	if hasTokens && !hasUSD {
		return SubscriptionModelLimitTypeTokens
	}
	return SubscriptionModelLimitTypeUSD
}

// NormalizeSubscriptionModelLimits validates assign-time model_limits for the
// given limit type and returns the rows to store (usage zeroed; the
// repository preserves existing usage when replacing). Rules: model must be
// non-empty after trimming, duplicates are rejected case-insensitively, each
// available model must set at least one of the daily/weekly/monthly limits,
// a set limit must be finite and > 0 (leave a window empty for unlimited;
// an explicit 0 or negative value is invalid), and token/request limits
// must be whole numbers.
func NormalizeSubscriptionModelLimits(inputs []SubscriptionModelLimitInput, limitType string) ([]SubscriptionModelLimit, error) {
	return normalizeSubscriptionModelLimits(inputs, limitType, nil)
}

// NormalizeSubscriptionModelLimitsForGroup additionally enforces that no
// single available model's window limit exceeds the group's total quota for
// the same window (in the group's primary quota type). A group window quota
// that is unset, null or 0 does not constrain the per-model limit, and the
// sum across models may exceed the group total.
func NormalizeSubscriptionModelLimitsForGroup(inputs []SubscriptionModelLimitInput, group *Group) ([]SubscriptionModelLimit, error) {
	limitType := group.PrimaryQuotaType()
	quotas := groupWindowQuotas(group, limitType)
	return normalizeSubscriptionModelLimits(inputs, limitType, &quotas)
}

// groupWindowQuotas returns the group's daily/weekly/monthly total quotas in
// the given limit type; a nil entry means that window has no total quota.
func groupWindowQuotas(group *Group, limitType string) [3]*float64 {
	var quotas [3]*float64
	if group == nil {
		return quotas
	}
	switch limitType {
	case SubscriptionModelLimitTypeTokens:
		for i, v := range []*int64{group.DailyTokenLimit, group.WeeklyTokenLimit, group.MonthlyTokenLimit} {
			if v != nil {
				quota := float64(*v)
				quotas[i] = &quota
			}
		}
	case SubscriptionModelLimitTypeRequests:
		for i, v := range []*int64{group.DailyRequestLimit, group.WeeklyRequestLimit, group.MonthlyRequestLimit} {
			if v != nil {
				quota := float64(*v)
				quotas[i] = &quota
			}
		}
	default:
		quotas = [3]*float64{group.DailyLimitUSD, group.WeeklyLimitUSD, group.MonthlyLimitUSD}
	}
	return quotas
}

var modelLimitWindowNames = [3]string{"daily", "weekly", "monthly"}

func normalizeSubscriptionModelLimits(inputs []SubscriptionModelLimitInput, limitType string, groupQuotas *[3]*float64) ([]SubscriptionModelLimit, error) {
	if len(inputs) > MaxSubscriptionModelLimits {
		return nil, invalidAvailableModelsError(map[string]string{
			"reason": "too_many_model_limits",
		}, "available models exceed the maximum of %d models", MaxSubscriptionModelLimits)
	}
	out := make([]SubscriptionModelLimit, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		model := strings.TrimSpace(in.Model)
		if model == "" {
			return nil, invalidAvailableModelsError(map[string]string{
				"reason": "model_required",
			}, "available model name is required")
		}
		if len(model) > 255 {
			return nil, invalidAvailableModelsError(map[string]string{
				"reason": "model_too_long",
				"model":  model,
			}, "available model %q name is too long", model)
		}
		key := strings.ToLower(model)
		if _, dup := seen[key]; dup {
			return nil, invalidAvailableModelsError(map[string]string{
				"reason": "duplicate_model",
				"model":  model,
			}, "available model %q is configured more than once", model)
		}
		seen[key] = struct{}{}
		raw := [3]*float64{in.DailyLimit, in.WeeklyLimit, in.MonthlyLimit}
		var values [3]*float64
		configured := 0
		for i, window := range modelLimitWindowNames {
			value, err := normalizeModelLimitValue(raw[i], limitType, model, window)
			if err != nil {
				return nil, err
			}
			values[i] = value
			if value != nil {
				configured++
			}
		}
		if configured == 0 {
			return nil, invalidAvailableModelsError(map[string]string{
				"reason": "model_limit_required",
				"model":  model,
				"window": "daily/weekly/monthly",
			}, "available model %q must set at least one of the daily, weekly or monthly limits", model)
		}
		if groupQuotas != nil {
			for i, window := range modelLimitWindowNames {
				quota := groupQuotas[i]
				if values[i] == nil || quota == nil || *quota <= 0 {
					continue
				}
				if *values[i] > *quota {
					return nil, invalidAvailableModelsError(map[string]string{
						"reason":      "model_limit_exceeds_group_quota",
						"model":       model,
						"window":      window,
						"limit":       formatModelLimitValue(*values[i]),
						"group_limit": formatModelLimitValue(*quota),
					}, "available model %q %s limit %s exceeds the group %s total quota %s",
						model, window, formatModelLimitValue(*values[i]), window, formatModelLimitValue(*quota))
				}
			}
		}
		out = append(out, SubscriptionModelLimit{
			Model:        model,
			LimitType:    limitType,
			DailyLimit:   values[0],
			WeeklyLimit:  values[1],
			MonthlyLimit: values[2],
		})
	}
	return out, nil
}

func formatModelLimitValue(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func normalizeModelLimitValue(v *float64, limitType, model, window string) (*float64, error) {
	if v == nil {
		return nil, nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v <= 0 {
		return nil, invalidAvailableModelsError(map[string]string{
			"reason": "limit_must_be_positive",
			"model":  model,
			"window": window,
		}, "available model %q %s limit must be greater than 0 (leave it empty for unlimited)", model, window)
	}
	if limitType != SubscriptionModelLimitTypeUSD && *v != math.Trunc(*v) {
		return nil, invalidAvailableModelsError(map[string]string{
			"reason": "limit_must_be_integer",
			"model":  model,
			"window": window,
		}, "available model %q %s limit must be a whole number", model, window)
	}
	value := *v
	return &value, nil
}

// FindModelLimit returns the limit matching the client-requested model name
// (exact match after trimming, case-insensitive), or nil. Matching is by
// requested model only: channel/account mapping aliases never widen or
// narrow which limit applies.
func FindModelLimit(limits []SubscriptionModelLimit, model string) *SubscriptionModelLimit {
	model = strings.TrimSpace(model)
	if model == "" {
		return nil
	}
	for i := range limits {
		if strings.EqualFold(strings.TrimSpace(limits[i].Model), model) {
			return &limits[i]
		}
	}
	return nil
}

// CheckSubscriptionModelAvailable enforces the available-models whitelist:
// when the subscription has any configured model rows, only those models
// (matched case-insensitively against the client-requested, pre-mapping
// model name) may be requested; anything else is a 404. No rows means no
// restriction, and an empty requested model keeps the existing behavior
// (the handler decides whether a model is required).
func CheckSubscriptionModelAvailable(limits []SubscriptionModelLimit, model string) error {
	model = strings.TrimSpace(model)
	if len(limits) == 0 || model == "" {
		return nil
	}
	if FindModelLimit(limits, model) == nil {
		return SubscriptionModelNotAvailableError(model)
	}
	return nil
}

// CheckModelLimitUsage returns the window limit-exceeded error when the
// model's recorded usage has reached any configured window limit, mirroring
// the group-level subscription checks (>= limit rejects the next request).
func CheckModelLimitUsage(limit *SubscriptionModelLimit) error {
	if limit == nil {
		return nil
	}
	metadata := map[string]string{"model": limit.Model, "limit_type": limit.LimitType}
	if limit.DailyLimit != nil && limit.DailyUsage >= *limit.DailyLimit {
		return ErrDailyLimitExceeded.WithMetadata(metadata)
	}
	if limit.WeeklyLimit != nil && limit.WeeklyUsage >= *limit.WeeklyLimit {
		return ErrWeeklyLimitExceeded.WithMetadata(metadata)
	}
	if limit.MonthlyLimit != nil && limit.MonthlyUsage >= *limit.MonthlyLimit {
		return ErrMonthlyLimitExceeded.WithMetadata(metadata)
	}
	return nil
}

type requestedModelContextKey struct{}

// WithRequestedModel records the client-requested model name (before any
// channel/account mapping) for downstream billing eligibility checks.
func WithRequestedModel(ctx context.Context, model string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, requestedModelContextKey{}, strings.TrimSpace(model))
}

// RequestedModelFromContext returns the model recorded by WithRequestedModel.
func RequestedModelFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	model, _ := ctx.Value(requestedModelContextKey{}).(string)
	return model
}

// subscriptionModelLimitRepository is implemented by the user subscription
// repository; kept as an optional interface so existing repository fakes do
// not need to grow these methods.
type subscriptionModelLimitRepository interface {
	ReplaceModelLimits(ctx context.Context, subscriptionID int64, limits []SubscriptionModelLimit) error
	GetModelLimit(ctx context.Context, subscriptionID int64, model string) (*SubscriptionModelLimit, error)
	ResetModelLimitUsage(ctx context.Context, subscriptionID int64, resetDaily, resetWeekly, resetMonthly bool) error
}

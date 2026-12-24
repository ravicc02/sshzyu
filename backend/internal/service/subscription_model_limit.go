package service

import (
	"context"
	"math"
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

// MaxSubscriptionModelLimits caps how many per-model limits one subscription
// assignment may carry.
const MaxSubscriptionModelLimits = 100

var ErrInvalidSubscriptionModelLimits = infraerrors.BadRequest(
	"INVALID_MODEL_LIMITS", "invalid model_limits")

// SubscriptionModelLimitInput is one entry of the assign/bulk-assign
// model_limits field. A nil or 0 limit means unlimited for that window.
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
// non-empty after trimming, duplicates are rejected case-insensitively,
// limits must be finite and >= 0 (0/nil = unlimited, stored as nil), and
// token/request limits must be whole numbers.
func NormalizeSubscriptionModelLimits(inputs []SubscriptionModelLimitInput, limitType string) ([]SubscriptionModelLimit, error) {
	if len(inputs) > MaxSubscriptionModelLimits {
		return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
			"reason": "too_many_model_limits",
		})
	}
	out := make([]SubscriptionModelLimit, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		model := strings.TrimSpace(in.Model)
		if model == "" {
			return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
				"reason": "model_required",
			})
		}
		if len(model) > 255 {
			return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
				"reason": "model_too_long",
			})
		}
		key := strings.ToLower(model)
		if _, dup := seen[key]; dup {
			return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
				"reason": "duplicate_model",
				"model":  model,
			})
		}
		seen[key] = struct{}{}
		daily, err := normalizeModelLimitValue(in.DailyLimit, limitType)
		if err != nil {
			return nil, err
		}
		weekly, err := normalizeModelLimitValue(in.WeeklyLimit, limitType)
		if err != nil {
			return nil, err
		}
		monthly, err := normalizeModelLimitValue(in.MonthlyLimit, limitType)
		if err != nil {
			return nil, err
		}
		out = append(out, SubscriptionModelLimit{
			Model:        model,
			LimitType:    limitType,
			DailyLimit:   daily,
			WeeklyLimit:  weekly,
			MonthlyLimit: monthly,
		})
	}
	return out, nil
}

func normalizeModelLimitValue(v *float64, limitType string) (*float64, error) {
	if v == nil || *v == 0 {
		return nil, nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 {
		return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
			"reason": "limit_must_be_non_negative",
		})
	}
	if limitType != SubscriptionModelLimitTypeUSD && *v != math.Trunc(*v) {
		return nil, ErrInvalidSubscriptionModelLimits.WithMetadata(map[string]string{
			"reason": "limit_must_be_integer",
		})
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

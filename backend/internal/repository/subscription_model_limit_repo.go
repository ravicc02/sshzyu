package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/lib/pq"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// subscription_model_limits is managed with raw SQL (no ent entity), keyed by
// (subscription_id, lower(model)). All helpers go through clientFromContext
// so they join an ambient ent transaction when one is present.

const subscriptionModelLimitColumns = `model, limit_type, daily_limit, weekly_limit, monthly_limit, daily_usage, weekly_usage, monthly_usage`

func scanSubscriptionModelLimit(rows interface {
	Scan(dest ...any) error
}) (service.SubscriptionModelLimit, error) {
	var (
		limit                       service.SubscriptionModelLimit
		daily, weekly, monthly      sql.NullFloat64
		dailyUse, weeklyUse, monUse float64
	)
	err := rows.Scan(&limit.Model, &limit.LimitType, &daily, &weekly, &monthly, &dailyUse, &weeklyUse, &monUse)
	if err != nil {
		return limit, err
	}
	if daily.Valid {
		limit.DailyLimit = &daily.Float64
	}
	if weekly.Valid {
		limit.WeeklyLimit = &weekly.Float64
	}
	if monthly.Valid {
		limit.MonthlyLimit = &monthly.Float64
	}
	limit.DailyUsage = dailyUse
	limit.WeeklyUsage = weeklyUse
	limit.MonthlyUsage = monUse
	return limit, nil
}

// attachModelLimits loads model limits for the given subscriptions in one
// query and assigns them (empty slice when none, never nil).
func (r *userSubscriptionRepository) attachModelLimits(ctx context.Context, subs []service.UserSubscription) error {
	if len(subs) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(subs))
	for i := range subs {
		subs[i].ModelLimits = []service.SubscriptionModelLimit{}
		ids = append(ids, subs[i].ID)
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		SELECT subscription_id, `+subscriptionModelLimitColumns+`
		FROM subscription_model_limits
		WHERE subscription_id = ANY($1::bigint[])
		ORDER BY subscription_id, id
	`, pq.Array(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	byID := make(map[int64]int, len(subs))
	for i := range subs {
		byID[subs[i].ID] = i
	}
	for rows.Next() {
		var subscriptionID int64
		// Scan the id together with the limit columns via a shim.
		limit, err := scanSubscriptionModelLimitWithID(rows, &subscriptionID)
		if err != nil {
			return err
		}
		if idx, ok := byID[subscriptionID]; ok {
			subs[idx].ModelLimits = append(subs[idx].ModelLimits, limit)
		}
	}
	return rows.Err()
}

func scanSubscriptionModelLimitWithID(rows interface {
	Scan(dest ...any) error
}, subscriptionID *int64) (service.SubscriptionModelLimit, error) {
	var (
		limit                       service.SubscriptionModelLimit
		daily, weekly, monthly      sql.NullFloat64
		dailyUse, weeklyUse, monUse float64
	)
	err := rows.Scan(subscriptionID, &limit.Model, &limit.LimitType, &daily, &weekly, &monthly, &dailyUse, &weeklyUse, &monUse)
	if err != nil {
		return limit, err
	}
	if daily.Valid {
		limit.DailyLimit = &daily.Float64
	}
	if weekly.Valid {
		limit.WeeklyLimit = &weekly.Float64
	}
	if monthly.Valid {
		limit.MonthlyLimit = &monthly.Float64
	}
	limit.DailyUsage = dailyUse
	limit.WeeklyUsage = weeklyUse
	limit.MonthlyUsage = monUse
	return limit, nil
}

func (r *userSubscriptionRepository) attachModelLimitsOne(ctx context.Context, sub *service.UserSubscription) (*service.UserSubscription, error) {
	if sub == nil {
		return sub, nil
	}
	subs := []service.UserSubscription{*sub}
	if err := r.attachModelLimits(ctx, subs); err != nil {
		return nil, err
	}
	sub.ModelLimits = subs[0].ModelLimits
	return sub, nil
}

// GetModelLimit returns the stored limit for one requested model, or
// (nil, nil) when the subscription has no limit for it.
func (r *userSubscriptionRepository) GetModelLimit(ctx context.Context, subscriptionID int64, model string) (*service.SubscriptionModelLimit, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		SELECT `+subscriptionModelLimitColumns+`
		FROM subscription_model_limits
		WHERE subscription_id = $1 AND lower(model) = lower($2)
	`, subscriptionID, strings.TrimSpace(model))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	limit, err := scanSubscriptionModelLimit(rows)
	if err != nil {
		return nil, err
	}
	return &limit, rows.Err()
}

// ReplaceModelLimits replaces the subscription's whole model-limit set.
// Usage of a model that stays configured with the same limit type is
// preserved, so re-assigning limits cannot reset consumption; removed
// models and type changes start from zero.
func (r *userSubscriptionRepository) ReplaceModelLimits(ctx context.Context, subscriptionID int64, limits []service.SubscriptionModelLimit) error {
	client := clientFromContext(ctx, r.client)

	existing := []service.UserSubscription{{ID: subscriptionID}}
	if err := r.attachModelLimits(ctx, existing); err != nil {
		return err
	}
	preserved := make(map[string]service.SubscriptionModelLimit, len(existing[0].ModelLimits))
	for _, limit := range existing[0].ModelLimits {
		preserved[strings.ToLower(limit.Model)+"\x00"+limit.LimitType] = limit
	}

	if _, err := client.ExecContext(ctx,
		`DELETE FROM subscription_model_limits WHERE subscription_id = $1`, subscriptionID); err != nil {
		return err
	}
	for _, limit := range limits {
		dailyUsage, weeklyUsage, monthlyUsage := limit.DailyUsage, limit.WeeklyUsage, limit.MonthlyUsage
		if prev, ok := preserved[strings.ToLower(limit.Model)+"\x00"+limit.LimitType]; ok {
			dailyUsage, weeklyUsage, monthlyUsage = prev.DailyUsage, prev.WeeklyUsage, prev.MonthlyUsage
		}
		if _, err := client.ExecContext(ctx, `
			INSERT INTO subscription_model_limits
				(subscription_id, model, limit_type, daily_limit, weekly_limit, monthly_limit,
				 daily_usage, weekly_usage, monthly_usage, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		`, subscriptionID, limit.Model, limit.LimitType,
			limit.DailyLimit, limit.WeeklyLimit, limit.MonthlyLimit,
			dailyUsage, weeklyUsage, monthlyUsage); err != nil {
			return err
		}
	}
	return nil
}

// ResetModelLimitUsage zeroes the selected windows' model usage, in step
// with the subscription-level window resets.
func (r *userSubscriptionRepository) ResetModelLimitUsage(ctx context.Context, subscriptionID int64, resetDaily, resetWeekly, resetMonthly bool) error {
	if !resetDaily && !resetWeekly && !resetMonthly {
		return nil
	}
	sets := make([]string, 0, 4)
	if resetDaily {
		sets = append(sets, "daily_usage = 0")
	}
	if resetWeekly {
		sets = append(sets, "weekly_usage = 0")
	}
	if resetMonthly {
		sets = append(sets, "monthly_usage = 0")
	}
	sets = append(sets, "updated_at = NOW()")
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(ctx,
		`UPDATE subscription_model_limits SET `+strings.Join(sets, ", ")+` WHERE subscription_id = $1`,
		subscriptionID)
	return err
}

// IncrementModelLimitUsage adds one billed request to the matching model
// limit row (no-op when the model has no limit). The amount added depends on
// the row's limit type: USD cost, total tokens, or request count.
func (r *userSubscriptionRepository) IncrementModelLimitUsage(ctx context.Context, subscriptionID int64, model string, costUSD float64, tokens, requests int64) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(ctx, incrementSubscriptionModelLimitUsageSQL,
		subscriptionID, strings.TrimSpace(model), costUSD, tokens, requests)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

const incrementSubscriptionModelLimitUsageSQL = `
	UPDATE subscription_model_limits
	SET daily_usage = daily_usage + CASE limit_type
			WHEN 'usd' THEN $3::numeric
			WHEN 'tokens' THEN $4::numeric
			ELSE $5::numeric END,
		weekly_usage = weekly_usage + CASE limit_type
			WHEN 'usd' THEN $3::numeric
			WHEN 'tokens' THEN $4::numeric
			ELSE $5::numeric END,
		monthly_usage = monthly_usage + CASE limit_type
			WHEN 'usd' THEN $3::numeric
			WHEN 'tokens' THEN $4::numeric
			ELSE $5::numeric END,
		updated_at = NOW()
	WHERE subscription_id = $1 AND lower(model) = lower($2)
`

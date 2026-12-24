package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/lib/pq"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// subscription_model_limit_presets is managed with raw SQL (no ent entity).
// model_limits stores the normalized []service.SubscriptionModelLimitInput
// as JSONB (nil limits serialize as null = unlimited). All helpers go
// through clientFromContext so they join an ambient ent transaction.

const subscriptionModelLimitPresetColumns = `id, name, group_id, model_limits, created_at, updated_at`

func scanSubscriptionModelLimitPreset(rows interface {
	Scan(dest ...any) error
}) (service.SubscriptionModelLimitPreset, error) {
	var (
		preset     service.SubscriptionModelLimitPreset
		limitsJSON []byte
	)
	err := rows.Scan(&preset.ID, &preset.Name, &preset.GroupID, &limitsJSON, &preset.CreatedAt, &preset.UpdatedAt)
	if err != nil {
		return preset, err
	}
	preset.ModelLimits = []service.SubscriptionModelLimitInput{}
	if len(limitsJSON) > 0 {
		if err := json.Unmarshal(limitsJSON, &preset.ModelLimits); err != nil {
			return preset, err
		}
		if preset.ModelLimits == nil {
			preset.ModelLimits = []service.SubscriptionModelLimitInput{}
		}
	}
	return preset, nil
}

func marshalModelLimitPresetLimits(limits []service.SubscriptionModelLimitInput) ([]byte, error) {
	if limits == nil {
		limits = []service.SubscriptionModelLimitInput{}
	}
	return json.Marshal(limits)
}

func translateModelLimitPresetError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return service.ErrInvalidModelLimitPreset.WithMetadata(map[string]string{
			"reason": "duplicate_name",
		})
	}
	return err
}

func (r *userSubscriptionRepository) ListModelLimitPresets(ctx context.Context, groupID *int64) ([]service.SubscriptionModelLimitPreset, error) {
	var groupArg any
	if groupID != nil {
		groupArg = *groupID
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		SELECT `+subscriptionModelLimitPresetColumns+`
		FROM subscription_model_limit_presets
		WHERE $1::bigint IS NULL OR group_id = $1
		ORDER BY group_id, lower(name), id
	`, groupArg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	presets := []service.SubscriptionModelLimitPreset{}
	for rows.Next() {
		preset, err := scanSubscriptionModelLimitPreset(rows)
		if err != nil {
			return nil, err
		}
		presets = append(presets, preset)
	}
	return presets, rows.Err()
}

// GetModelLimitPreset returns (nil, nil) when the preset does not exist.
func (r *userSubscriptionRepository) GetModelLimitPreset(ctx context.Context, id int64) (*service.SubscriptionModelLimitPreset, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		SELECT `+subscriptionModelLimitPresetColumns+`
		FROM subscription_model_limit_presets
		WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	preset, err := scanSubscriptionModelLimitPreset(rows)
	if err != nil {
		return nil, err
	}
	return &preset, rows.Err()
}

func (r *userSubscriptionRepository) CreateModelLimitPreset(ctx context.Context, preset *service.SubscriptionModelLimitPreset) error {
	limitsJSON, err := marshalModelLimitPresetLimits(preset.ModelLimits)
	if err != nil {
		return err
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		INSERT INTO subscription_model_limit_presets (name, group_id, model_limits, created_at, updated_at)
		VALUES ($1, $2, $3::jsonb, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`, preset.Name, preset.GroupID, limitsJSON)
	if err != nil {
		return translateModelLimitPresetError(err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return translateModelLimitPresetError(err)
		}
		return errors.New("create model configuration preset: no row returned")
	}
	if err := rows.Scan(&preset.ID, &preset.CreatedAt, &preset.UpdatedAt); err != nil {
		return err
	}
	return rows.Err()
}

func (r *userSubscriptionRepository) UpdateModelLimitPreset(ctx context.Context, preset *service.SubscriptionModelLimitPreset) (bool, error) {
	limitsJSON, err := marshalModelLimitPresetLimits(preset.ModelLimits)
	if err != nil {
		return false, err
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
		UPDATE subscription_model_limit_presets
		SET name = $2, group_id = $3, model_limits = $4::jsonb, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`, preset.ID, preset.Name, preset.GroupID, limitsJSON)
	if err != nil {
		return false, translateModelLimitPresetError(err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, translateModelLimitPresetError(rows.Err())
	}
	if err := rows.Scan(&preset.UpdatedAt); err != nil {
		return false, err
	}
	return true, rows.Err()
}

// DeleteModelLimitPreset removes only the preset row; limits already
// snapshotted into subscription_model_limits are unaffected.
func (r *userSubscriptionRepository) DeleteModelLimitPreset(ctx context.Context, id int64) (bool, error) {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(ctx,
		`DELETE FROM subscription_model_limit_presets WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

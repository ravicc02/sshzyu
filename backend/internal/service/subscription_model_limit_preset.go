package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Model configuration presets are named per-group templates for the
// assign-time model_limits (available models) field. Assigning with a
// preset snapshots its limits into subscription_model_limits; editing or
// deleting a preset never changes
// already-assigned subscriptions. The limit unit is not stored on the
// preset: it follows the group's current primary quota type, exactly like
// a fresh assignment would.
var (
	ErrModelLimitPresetNotFound = infraerrors.NotFound(
		"MODEL_LIMIT_PRESET_NOT_FOUND", "model configuration preset not found")
	ErrInvalidModelLimitPreset = infraerrors.BadRequest(
		"INVALID_MODEL_LIMIT_PRESET", "invalid model configuration preset")
)

// MaxModelLimitPresetNameLength caps preset names (in runes).
const MaxModelLimitPresetNameLength = 100

type SubscriptionModelLimitPreset struct {
	ID          int64
	Name        string
	GroupID     int64
	LimitType   string
	ModelLimits []SubscriptionModelLimitInput
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type SubscriptionModelLimitPresetInput struct {
	Name        string
	GroupID     int64
	ModelLimits []SubscriptionModelLimitInput
}

// subscriptionModelLimitPresetRepository is implemented by the user
// subscription repository; kept as an optional interface so existing
// repository fakes do not need to grow these methods. Get returns
// (nil, nil) when the preset does not exist; Create/Update translate the
// per-group unique-name index violation to ErrInvalidModelLimitPreset.
type subscriptionModelLimitPresetRepository interface {
	ListModelLimitPresets(ctx context.Context, groupID *int64) ([]SubscriptionModelLimitPreset, error)
	GetModelLimitPreset(ctx context.Context, id int64) (*SubscriptionModelLimitPreset, error)
	CreateModelLimitPreset(ctx context.Context, preset *SubscriptionModelLimitPreset) error
	UpdateModelLimitPreset(ctx context.Context, preset *SubscriptionModelLimitPreset) (bool, error)
	DeleteModelLimitPreset(ctx context.Context, id int64) (bool, error)
}

func (s *SubscriptionService) modelLimitPresetRepo() (subscriptionModelLimitPresetRepository, error) {
	repo, ok := s.userSubRepo.(subscriptionModelLimitPresetRepository)
	if !ok {
		return nil, fmt.Errorf("subscription repository does not support model configuration presets")
	}
	return repo, nil
}

// ListModelLimitPresets returns presets ordered by group and name, or only
// one group's presets when groupID is set.
func (s *SubscriptionService) ListModelLimitPresets(ctx context.Context, groupID *int64) ([]SubscriptionModelLimitPreset, error) {
	if groupID != nil && *groupID <= 0 {
		return nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "group_id_invalid"})
	}
	repo, err := s.modelLimitPresetRepo()
	if err != nil {
		return nil, err
	}
	presets, err := repo.ListModelLimitPresets(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if presets == nil {
		presets = []SubscriptionModelLimitPreset{}
	}
	groups := make(map[int64]*Group)
	for i := range presets {
		if presets[i].ModelLimits == nil {
			presets[i].ModelLimits = []SubscriptionModelLimitInput{}
		}
		group, ok := groups[presets[i].GroupID]
		if !ok {
			group, err = s.groupRepo.GetByID(ctx, presets[i].GroupID)
			if err != nil {
				return nil, err
			}
			groups[presets[i].GroupID] = group
		}
		presets[i].LimitType = group.PrimaryQuotaType()
	}
	return presets, nil
}

func (s *SubscriptionService) CreateModelLimitPreset(ctx context.Context, input *SubscriptionModelLimitPresetInput) (*SubscriptionModelLimitPreset, error) {
	preset, group, err := s.validateModelLimitPresetInput(ctx, input)
	if err != nil {
		return nil, err
	}
	repo, err := s.modelLimitPresetRepo()
	if err != nil {
		return nil, err
	}
	if err := repo.CreateModelLimitPreset(ctx, preset); err != nil {
		return nil, err
	}
	preset.LimitType = group.PrimaryQuotaType()
	return preset, nil
}

func (s *SubscriptionService) UpdateModelLimitPreset(ctx context.Context, id int64, input *SubscriptionModelLimitPresetInput) (*SubscriptionModelLimitPreset, error) {
	repo, err := s.modelLimitPresetRepo()
	if err != nil {
		return nil, err
	}
	existing, err := repo.GetModelLimitPreset(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrModelLimitPresetNotFound
	}
	preset, group, err := s.validateModelLimitPresetInput(ctx, input)
	if err != nil {
		return nil, err
	}
	preset.ID = id
	preset.CreatedAt = existing.CreatedAt
	updated, err := repo.UpdateModelLimitPreset(ctx, preset)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrModelLimitPresetNotFound
	}
	preset.LimitType = group.PrimaryQuotaType()
	return preset, nil
}

// DeleteModelLimitPreset removes only the preset; available models already
// snapshotted onto subscriptions are untouched.
func (s *SubscriptionService) DeleteModelLimitPreset(ctx context.Context, id int64) error {
	repo, err := s.modelLimitPresetRepo()
	if err != nil {
		return err
	}
	deleted, err := repo.DeleteModelLimitPreset(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrModelLimitPresetNotFound
	}
	return nil
}

func (s *SubscriptionService) validateModelLimitPresetInput(ctx context.Context, input *SubscriptionModelLimitPresetInput) (*SubscriptionModelLimitPreset, *Group, error) {
	if input == nil {
		return nil, nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "input_required"})
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "name_required"})
	}
	if utf8.RuneCountInString(name) > MaxModelLimitPresetNameLength {
		return nil, nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "name_too_long"})
	}
	if input.GroupID <= 0 {
		return nil, nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "group_id_invalid"})
	}
	if len(input.ModelLimits) == 0 {
		return nil, nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "model_limits_required"})
	}
	group, err := s.groupRepo.GetByID(ctx, input.GroupID)
	if err != nil {
		return nil, nil, err
	}
	if !group.IsSubscriptionType() {
		return nil, nil, ErrGroupNotSubscriptionType
	}
	normalized, err := NormalizeSubscriptionModelLimitsForGroup(input.ModelLimits, group)
	if err != nil {
		return nil, nil, err
	}
	limits := make([]SubscriptionModelLimitInput, 0, len(normalized))
	for _, limit := range normalized {
		limits = append(limits, SubscriptionModelLimitInput{
			Model:        limit.Model,
			DailyLimit:   limit.DailyLimit,
			WeeklyLimit:  limit.WeeklyLimit,
			MonthlyLimit: limit.MonthlyLimit,
		})
	}
	return &SubscriptionModelLimitPreset{
		Name:        name,
		GroupID:     input.GroupID,
		ModelLimits: limits,
	}, group, nil
}

// resolveAssignModelLimitPreset expands an assign-time preset reference
// into concrete model_limits. Explicit model_limits always win (the admin
// UI sends the preset plus tweaked limits); the preset is only loaded when
// model_limits was omitted entirely.
func (s *SubscriptionService) resolveAssignModelLimitPreset(ctx context.Context, presetID *int64, groupID int64, modelLimits []SubscriptionModelLimitInput) ([]SubscriptionModelLimitInput, error) {
	if presetID == nil || modelLimits != nil {
		return modelLimits, nil
	}
	if *presetID <= 0 {
		return nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "preset_id_invalid"})
	}
	repo, err := s.modelLimitPresetRepo()
	if err != nil {
		return nil, err
	}
	preset, err := repo.GetModelLimitPreset(ctx, *presetID)
	if err != nil {
		return nil, err
	}
	if preset == nil {
		return nil, ErrModelLimitPresetNotFound
	}
	if preset.GroupID != groupID {
		return nil, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "preset_group_mismatch"})
	}
	limits := make([]SubscriptionModelLimitInput, 0, len(preset.ModelLimits))
	for _, limit := range preset.ModelLimits {
		limits = append(limits, SubscriptionModelLimitInput{
			Model:        limit.Model,
			DailyLimit:   copyFloat64Ptr(limit.DailyLimit),
			WeeklyLimit:  copyFloat64Ptr(limit.WeeklyLimit),
			MonthlyLimit: copyFloat64Ptr(limit.MonthlyLimit),
		})
	}
	return limits, nil
}

func copyFloat64Ptr(v *float64) *float64 {
	if v == nil {
		return nil
	}
	copied := *v
	return &copied
}

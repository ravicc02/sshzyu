package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type presetGroupRepoStub struct {
	groupRepoNoop
	groups map[int64]*Group
}

func (s *presetGroupRepoStub) GetByID(_ context.Context, id int64) (*Group, error) {
	group, ok := s.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	return group, nil
}

// presetSubRepoStub adds an in-memory preset store (with the per-group
// case-insensitive unique-name rule) on top of the model-limit stub.
type presetSubRepoStub struct {
	modelLimitSubRepoStub
	presets map[int64]*SubscriptionModelLimitPreset
	nextID  int64
}

func newPresetSubRepoStub() *presetSubRepoStub {
	return &presetSubRepoStub{presets: map[int64]*SubscriptionModelLimitPreset{}, nextID: 1}
}

// assignOrExtendSubscription treats a GetByUserIDAndGroupID error as
// "no existing subscription"; the embedded stub dereferences a nil sub.
func (s *presetSubRepoStub) GetByUserIDAndGroupID(ctx context.Context, userID, groupID int64) (*UserSubscription, error) {
	if s.sub == nil {
		return nil, ErrSubscriptionNotFound
	}
	return s.modelLimitSubRepoStub.GetByUserIDAndGroupID(ctx, userID, groupID)
}

func (s *presetSubRepoStub) duplicateName(groupID int64, name string, excludeID int64) bool {
	for _, preset := range s.presets {
		if preset.ID != excludeID && preset.GroupID == groupID && strings.EqualFold(preset.Name, name) {
			return true
		}
	}
	return false
}

func (s *presetSubRepoStub) ListModelLimitPresets(_ context.Context, groupID *int64) ([]SubscriptionModelLimitPreset, error) {
	out := []SubscriptionModelLimitPreset{}
	for _, preset := range s.presets {
		if groupID == nil || preset.GroupID == *groupID {
			out = append(out, *preset)
		}
	}
	return out, nil
}

func (s *presetSubRepoStub) GetModelLimitPreset(_ context.Context, id int64) (*SubscriptionModelLimitPreset, error) {
	preset, ok := s.presets[id]
	if !ok {
		return nil, nil
	}
	cp := *preset
	return &cp, nil
}

func (s *presetSubRepoStub) CreateModelLimitPreset(_ context.Context, preset *SubscriptionModelLimitPreset) error {
	if s.duplicateName(preset.GroupID, preset.Name, 0) {
		return ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "duplicate_name"})
	}
	preset.ID = s.nextID
	s.nextID++
	preset.CreatedAt = time.Now()
	preset.UpdatedAt = preset.CreatedAt
	cp := *preset
	s.presets[preset.ID] = &cp
	return nil
}

func (s *presetSubRepoStub) UpdateModelLimitPreset(_ context.Context, preset *SubscriptionModelLimitPreset) (bool, error) {
	if _, ok := s.presets[preset.ID]; !ok {
		return false, nil
	}
	if s.duplicateName(preset.GroupID, preset.Name, preset.ID) {
		return false, ErrInvalidModelLimitPreset.WithMetadata(map[string]string{"reason": "duplicate_name"})
	}
	preset.UpdatedAt = time.Now()
	cp := *preset
	s.presets[preset.ID] = &cp
	return true, nil
}

func (s *presetSubRepoStub) DeleteModelLimitPreset(_ context.Context, id int64) (bool, error) {
	if _, ok := s.presets[id]; !ok {
		return false, nil
	}
	delete(s.presets, id)
	return true, nil
}

func newPresetTestService() (*SubscriptionService, *presetSubRepoStub) {
	repo := newPresetSubRepoStub()
	svc := &SubscriptionService{
		groupRepo: &presetGroupRepoStub{groups: map[int64]*Group{
			9:  {ID: 9, SubscriptionType: SubscriptionTypeSubscription, DailyTokenLimit: mlI64(1_000_000)},
			10: {ID: 10, SubscriptionType: SubscriptionTypeSubscription, DailyLimitUSD: mlF64(10)},
			11: {ID: 11, SubscriptionType: SubscriptionTypeStandard},
		}},
		userSubRepo: repo,
		now:         time.Now,
	}
	return svc, repo
}

func TestModelLimitPresetCRUD(t *testing.T) {
	svc, _ := newPresetTestService()
	ctx := context.Background()

	created, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name:    "  标准档 ",
		GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{
			{Model: " gpt-5 ", DailyLimit: mlF64(100000)},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "标准档", created.Name)
	require.Equal(t, SubscriptionModelLimitTypeTokens, created.LimitType)
	require.Equal(t, "gpt-5", created.ModelLimits[0].Model)
	require.Nil(t, created.ModelLimits[0].WeeklyLimit, "empty window stays nil (unlimited)")

	other, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 10,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(5)}},
	})
	require.NoError(t, err, "same name in another group is allowed")
	require.Equal(t, SubscriptionModelLimitTypeUSD, other.LimitType)

	all, err := svc.ListModelLimitPresets(ctx, nil)
	require.NoError(t, err)
	require.Len(t, all, 2)
	groupID := int64(9)
	filtered, err := svc.ListModelLimitPresets(ctx, &groupID)
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, SubscriptionModelLimitTypeTokens, filtered[0].LimitType)

	updated, err := svc.UpdateModelLimitPreset(ctx, created.ID, &SubscriptionModelLimitPresetInput{
		Name: "高配档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "claude-opus-4", DailyLimit: mlF64(50000)}},
	})
	require.NoError(t, err)
	require.Equal(t, "高配档", updated.Name)
	require.Equal(t, created.CreatedAt, updated.CreatedAt)

	_, err = svc.UpdateModelLimitPreset(ctx, 999, &SubscriptionModelLimitPresetInput{
		Name: "x", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5"}},
	})
	require.ErrorIs(t, err, ErrModelLimitPresetNotFound)

	require.NoError(t, svc.DeleteModelLimitPreset(ctx, created.ID))
	require.ErrorIs(t, svc.DeleteModelLimitPreset(ctx, created.ID), ErrModelLimitPresetNotFound)
}

func TestModelLimitPresetValidation(t *testing.T) {
	svc, _ := newPresetTestService()
	ctx := context.Background()
	validLimits := []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100)}}

	cases := []struct {
		name  string
		input *SubscriptionModelLimitPresetInput
		want  error
	}{
		{"empty name", &SubscriptionModelLimitPresetInput{Name: " ", GroupID: 9, ModelLimits: validLimits}, ErrInvalidModelLimitPreset},
		{"name too long", &SubscriptionModelLimitPresetInput{Name: strings.Repeat("档", 101), GroupID: 9, ModelLimits: validLimits}, ErrInvalidModelLimitPreset},
		{"group id zero", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 0, ModelLimits: validLimits}, ErrInvalidModelLimitPreset},
		{"no model limits", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 9}, ErrInvalidModelLimitPreset},
		{"group missing", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 404, ModelLimits: validLimits}, ErrGroupNotFound},
		{"group not subscription", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 11, ModelLimits: validLimits}, ErrGroupNotSubscriptionType},
		{"fractional token limit", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 9, ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(1.5)}}}, ErrInvalidSubscriptionModelLimits},
		{"model without any limit", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 9, ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5"}}}, ErrInvalidSubscriptionModelLimits},
		{"zero limit", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 9, ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(0)}}}, ErrInvalidSubscriptionModelLimits},
		{"limit above group total", &SubscriptionModelLimitPresetInput{Name: "a", GroupID: 9, ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(1_000_001)}}}, ErrInvalidSubscriptionModelLimits},
	}
	for _, tc := range cases {
		_, err := svc.CreateModelLimitPreset(ctx, tc.input)
		require.ErrorIs(t, err, tc.want, tc.name)
	}

	_, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "Standard", GroupID: 9, ModelLimits: validLimits,
	})
	require.NoError(t, err)
	_, err = svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "standard", GroupID: 9, ModelLimits: validLimits,
	})
	require.ErrorIs(t, err, ErrInvalidModelLimitPreset, "duplicate name in group (case-insensitive)")
}

func TestAssignSubscriptionWithModelLimitPresetSnapshot(t *testing.T) {
	svc, repo := newPresetTestService()
	ctx := context.Background()

	preset, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)

	sub, err := svc.AssignSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &preset.ID,
	})
	require.NoError(t, err)
	require.Len(t, sub.ModelLimits, 1)
	require.Equal(t, "gpt-5", sub.ModelLimits[0].Model)
	require.Equal(t, SubscriptionModelLimitTypeTokens, sub.ModelLimits[0].LimitType)
	require.Equal(t, 100000.0, *sub.ModelLimits[0].DailyLimit)

	// Editing then deleting the preset must not touch the snapshot.
	_, err = svc.UpdateModelLimitPreset(ctx, preset.ID, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(1)}},
	})
	require.NoError(t, err)
	require.NoError(t, svc.DeleteModelLimitPreset(ctx, preset.ID))
	require.Len(t, repo.limits, 1)
	require.Equal(t, 100000.0, *repo.limits[0].DailyLimit)
}

func TestAssignSubscriptionModelLimitPresetSemantics(t *testing.T) {
	svc, repo := newPresetTestService()
	ctx := context.Background()

	preset, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)

	// Group mismatch -> 400, nothing assigned.
	_, err = svc.AssignSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 10, ValidityDays: 30, ModelLimitPresetID: &preset.ID,
	})
	require.ErrorIs(t, err, ErrInvalidModelLimitPreset)
	require.False(t, repo.created)

	// Missing preset -> 404.
	missing := int64(999)
	_, err = svc.AssignSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &missing,
	})
	require.ErrorIs(t, err, ErrModelLimitPresetNotFound)
	require.False(t, repo.created)

	// Explicit model_limits win over the preset (even a missing one: the
	// preset is not loaded at all).
	sub, err := svc.AssignSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &missing,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "claude-opus-4", DailyLimit: mlF64(50000)}},
	})
	require.NoError(t, err)
	require.Len(t, sub.ModelLimits, 1)
	require.Equal(t, "claude-opus-4", sub.ModelLimits[0].Model)
}

func TestBulkAssignSubscriptionWithModelLimitPreset(t *testing.T) {
	svc, repo := newPresetTestService()
	ctx := context.Background()

	preset, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)

	result, err := svc.BulkAssignSubscription(ctx, &BulkAssignSubscriptionInput{
		UserIDs: []int64{1, 2}, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &preset.ID,
	})
	require.NoError(t, err)
	require.Equal(t, 2, result.SuccessCount)
	require.Len(t, repo.limits, 1)
	require.Equal(t, "gpt-5", repo.limits[0].Model)

	// A bad preset fails the whole bulk request up front.
	svc2, repo2 := newPresetTestService()
	missing := int64(999)
	_, err = svc2.BulkAssignSubscription(ctx, &BulkAssignSubscriptionInput{
		UserIDs: []int64{1, 2}, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &missing,
	})
	require.ErrorIs(t, err, ErrModelLimitPresetNotFound)
	require.False(t, repo2.created)

	preset2, err := svc2.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)
	_, err = svc2.BulkAssignSubscription(ctx, &BulkAssignSubscriptionInput{
		UserIDs: []int64{1, 2}, GroupID: 10, ValidityDays: 30, ModelLimitPresetID: &preset2.ID,
	})
	require.ErrorIs(t, err, ErrInvalidModelLimitPreset)
	require.False(t, repo2.created)
}

func TestAssignOrExtendSubscriptionWithModelLimitPreset(t *testing.T) {
	svc, repo := newPresetTestService()
	ctx := context.Background()

	preset, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)

	sub, extended, err := svc.AssignOrExtendSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &preset.ID,
	})
	require.NoError(t, err)
	require.False(t, extended)
	require.Len(t, sub.ModelLimits, 1)
	require.Equal(t, "gpt-5", sub.ModelLimits[0].Model)
	require.Len(t, repo.limits, 1)
}

func TestAssignSubscriptionWithModelLimitPresetSnapshotRevalidatesGroupQuota(t *testing.T) {
	svc, repo := newPresetTestService()
	ctx := context.Background()

	preset, err := svc.CreateModelLimitPreset(ctx, &SubscriptionModelLimitPresetInput{
		Name: "标准档", GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(100000)}},
	})
	require.NoError(t, err)

	// The group daily token total drops below the preset's per-model limit:
	// assigning the snapshot must now fail instead of storing an over-quota
	// available model.
	svc.groupRepo.(*presetGroupRepoStub).groups[9].DailyTokenLimit = mlI64(50000)
	_, err = svc.AssignSubscription(ctx, &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30, ModelLimitPresetID: &preset.ID,
	})
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)
	require.Contains(t, err.Error(), "gpt-5")
	require.Contains(t, err.Error(), "total quota 50000")
	require.False(t, repo.created)
}

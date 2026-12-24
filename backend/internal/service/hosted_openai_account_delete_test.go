package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// 托管账号删除残留回归：用户端删除后管理端仍显示残留行，
// 管理员再删/归档报 account not found。

type fakeHostedRepo struct {
	record          *HostedOpenAIAccountRecord
	deletedBinding  bool
	deletedSubIDs   []int64
	updatedStatuses []string
}

func (r *fakeHostedRepo) Create(context.Context, *HostedOpenAIAccountRecord) error { return nil }
func (r *fakeHostedRepo) GetByID(_ context.Context, id int64) (*HostedOpenAIAccountRecord, error) {
	if r.record == nil || r.record.ID != id || r.deletedBinding {
		return nil, ErrHostedOpenAIAccountNotFound
	}
	cp := *r.record
	return &cp, nil
}
func (r *fakeHostedRepo) GetByIDForUser(ctx context.Context, id, userID int64) (*HostedOpenAIAccountRecord, error) {
	rec, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec.UserID != userID {
		return nil, ErrHostedOpenAIAccountNotFound
	}
	return rec, nil
}
func (r *fakeHostedRepo) ListByUser(context.Context, int64) ([]HostedOpenAIAccountRecord, error) {
	return nil, nil
}
func (r *fakeHostedRepo) List(context.Context, string, string) ([]HostedOpenAIAccountRecord, error) {
	return nil, nil
}
func (r *fakeHostedRepo) UpdateConfig(context.Context, int64, *int64, string, []string, bool) error {
	return nil
}
func (r *fakeHostedRepo) UpdateStatus(_ context.Context, _ int64, status string) error {
	r.updatedStatuses = append(r.updatedStatuses, status)
	if r.record != nil {
		r.record.Status = status
	}
	return nil
}
func (r *fakeHostedRepo) UpdateQuotaMeta(context.Context, int64, string, time.Time) error {
	return nil
}
func (r *fakeHostedRepo) UpdateIdentity(context.Context, int64, string, string) error { return nil }
func (r *fakeHostedRepo) Delete(_ context.Context, id int64) error {
	if r.record == nil || r.record.ID != id || r.deletedBinding {
		return ErrHostedOpenAIAccountNotFound
	}
	r.deletedBinding = true
	return nil
}
func (r *fakeHostedRepo) DeleteSubscription(_ context.Context, subscriptionID int64) error {
	r.deletedSubIDs = append(r.deletedSubIDs, subscriptionID)
	return nil
}

type fakeHostedAdmin struct {
	AdminService
	deleteAccountErr  error
	deletedAccountIDs []int64
	deletedGroupIDs   []int64
	setSchedulableErr error
}

func (a *fakeHostedAdmin) DeleteAccount(_ context.Context, id int64) error {
	a.deletedAccountIDs = append(a.deletedAccountIDs, id)
	return a.deleteAccountErr
}
func (a *fakeHostedAdmin) DeleteGroupIfEmpty(_ context.Context, id int64) error {
	a.deletedGroupIDs = append(a.deletedGroupIDs, id)
	return nil
}
func (a *fakeHostedAdmin) SetAccountSchedulable(_ context.Context, _ int64, _ bool) (*Account, error) {
	if a.setSchedulableErr != nil {
		return nil, a.setSchedulableErr
	}
	return &Account{}, nil
}
func (a *fakeHostedAdmin) GetAccountsByIDs(context.Context, []int64) ([]*Account, error) {
	return nil, nil
}

type fakeHostedUserRepo struct {
	UserRepository
	removedGroupIDs []int64
}

func (u *fakeHostedUserRepo) RemoveGroupFromAllowedGroups(_ context.Context, groupID int64) (int64, error) {
	u.removedGroupIDs = append(u.removedGroupIDs, groupID)
	return 1, nil
}

func newHostedDeleteFixture(status string) (*HostedOpenAIAccountService, *fakeHostedRepo, *fakeHostedAdmin) {
	subID := int64(44)
	repo := &fakeHostedRepo{record: &HostedOpenAIAccountRecord{
		ID: 11, UserID: 22, AccountID: 33, GroupID: 55, SubscriptionID: &subID,
		AccountName: "hosted", Model: "gpt-5", Models: []string{"gpt-5"}, Status: status,
	}}
	admin := &fakeHostedAdmin{}
	svc := &HostedOpenAIAccountService{
		repo:         repo,
		adminService: admin,
		userRepo:     &fakeHostedUserRepo{},
	}
	return svc, repo, admin
}

// 账号删除失败时不能先删绑定再吞错：绑定没了账号还在，
// 账号会以普通账号身份冒进管理端列表且再无绑定可重试清理。
func TestDeleteForUserAccountFailureKeepsBinding(t *testing.T) {
	svc, repo, admin := newHostedDeleteFixture("active")
	admin.deleteAccountErr = errors.New("fk violation")

	err := svc.DeleteForUser(context.Background(), 22, 11)
	require.Error(t, err)
	require.False(t, repo.deletedBinding, "binding must survive so deletion can be retried")
}

// 账号已不存在（残留绑定）时用户删除应幂等清理绑定，而不是报错卡死。
func TestDeleteForUserOrphanBindingCleansUp(t *testing.T) {
	svc, repo, admin := newHostedDeleteFixture("active")
	admin.deleteAccountErr = ErrAccountNotFound

	require.NoError(t, svc.DeleteForUser(context.Background(), 22, 11))
	require.True(t, repo.deletedBinding)
	require.Equal(t, []int64{44}, repo.deletedSubIDs)
	require.Equal(t, []int64{55}, admin.deletedGroupIDs)
}

// 已归档记录用户端看不到，彻底删除不应被 archived 冲突挡住，
// 否则管理端永远留一行谁都删不掉。
func TestDeleteForUserArchivedRecord(t *testing.T) {
	svc, repo, _ := newHostedDeleteFixture("archived")
	require.NoError(t, svc.DeleteForUser(context.Background(), 22, 11))
	require.True(t, repo.deletedBinding)
}

// 管理员删除残留绑定（账号已删）应成功清理；重复删除幂等成功。
func TestDeleteForAdminOrphanAndIdempotent(t *testing.T) {
	svc, repo, admin := newHostedDeleteFixture("active")
	admin.deleteAccountErr = ErrAccountNotFound

	require.NoError(t, svc.DeleteForAdmin(context.Background(), 11))
	require.True(t, repo.deletedBinding)
	require.NoError(t, svc.DeleteForAdmin(context.Background(), 11), "second delete must be idempotent")
	require.NoError(t, svc.DeleteForAdmin(context.Background(), 999), "deleting a missing record must be idempotent")
}

// 管理员归档残留绑定不应报 account not found。
func TestSetStatusForAdminArchiveOrphanBinding(t *testing.T) {
	svc, repo, admin := newHostedDeleteFixture("active")
	admin.setSchedulableErr = ErrAccountNotFound

	view, err := svc.SetStatusForAdmin(context.Background(), 11, "archived")
	require.NoError(t, err)
	require.Equal(t, "archived", view.Status)
	require.Equal(t, []string{"archived"}, repo.updatedStatuses)
}

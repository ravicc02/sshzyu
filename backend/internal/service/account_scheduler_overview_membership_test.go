package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type schedulerMembershipRepo struct {
	AccountSchedulerRepository
	accounts []AccountSchedulerAccount
	probes   []AccountDegradationProbe
}

func (r *schedulerMembershipRepo) ListGroups(context.Context) ([]AccountSchedulerGroup, error) {
	return []AccountSchedulerGroup{{ID: 1, Name: "g1", Platform: "deepseek", Status: StatusActive}}, nil
}
func (r *schedulerMembershipRepo) ListGroupSettings(context.Context) (map[int64]AccountSchedulerGroupSetting, error) {
	return map[int64]AccountSchedulerGroupSetting{}, nil
}
func (r *schedulerMembershipRepo) ListGroupAccounts(context.Context, []int64) ([]AccountSchedulerAccount, error) {
	return r.accounts, nil
}
func (r *schedulerMembershipRepo) ListDegradationStats(context.Context, time.Time) ([]AccountDegradationStat, error) {
	return nil, nil
}
func (r *schedulerMembershipRepo) ListRecentProbes(context.Context, int64, int) ([]AccountDegradationProbe, error) {
	return r.probes, nil
}

// 已移出分组的账号（成员关系不在当前分组集合内）不得残留在调度列表与探测记录中，
// 同一分组内的重复成员行只展示一次。
func TestAccountSchedulerOverviewOnlyCurrentGroupMembers(t *testing.T) {
	member := AccountSchedulerAccount{ID: 10, GroupID: 1, Name: "member", Platform: "deepseek", Status: StatusActive, Schedulable: true}
	repo := &schedulerMembershipRepo{
		accounts: []AccountSchedulerAccount{
			member,
			member, // 重复成员行
			{ID: 11, GroupID: 99, Name: "removed", Platform: "deepseek", Status: StatusActive, Schedulable: true},
		},
		probes: []AccountDegradationProbe{
			{ID: 1, GroupID: 1, AccountID: 10, AccountName: "member", Status: AccountDegradationStatusPass},
			{ID: 2, GroupID: 1, AccountID: 11, AccountName: "removed", Status: AccountDegradationStatusPass},
		},
	}
	svc := NewAccountSchedulerService(repo, nil, nil, nil)
	overview, err := svc.Overview(context.Background())
	require.NoError(t, err)
	require.Len(t, overview.Groups, 1)
	require.Len(t, overview.Groups[0].Accounts, 1)
	require.Equal(t, int64(10), overview.Groups[0].Accounts[0].ID)
	require.Equal(t, int64(1), overview.Groups[0].Accounts[0].GroupID)
	require.Equal(t, 1, overview.TotalAccounts)
	require.Len(t, overview.RecentProbes, 1)
	require.Equal(t, int64(10), overview.RecentProbes[0].AccountID)
}

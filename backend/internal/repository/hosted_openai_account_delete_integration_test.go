//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// 托管账号删除必须真正移除绑定记录，否则管理端列表会一直显示用户已删除的账号。
func TestHostedOpenAIAccountDeleteRemovesBinding(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := NewHostedOpenAIAccountRepository(integrationDB)
	suffix := time.Now().UnixNano()

	user, err := client.User.Create().
		SetEmail(fmt.Sprintf("hosted-delete-%d@example.com", suffix)).
		SetPasswordHash("test-password-hash").
		SetStatus(service.StatusActive).
		SetRole(service.RoleUser).
		Save(ctx)
	require.NoError(t, err)

	group, err := client.Group.Create().
		SetName(fmt.Sprintf("hosted-delete-group-%d", suffix)).
		SetPlatform(service.PlatformOpenAI).
		Save(ctx)
	require.NoError(t, err)

	account, err := client.Account.Create().
		SetName(fmt.Sprintf("hosted-delete-account-%d", suffix)).
		SetPlatform(service.PlatformOpenAI).
		SetType(service.AccountTypeOAuth).
		SetStatus(service.StatusActive).
		SetCredentials(map[string]any{"access_token": "x"}).
		SetExtra(map[string]any{"hosted_managed": true}).
		Save(ctx)
	require.NoError(t, err)

	record := &service.HostedOpenAIAccountRecord{
		UserID:      user.ID,
		AccountID:   account.ID,
		GroupID:     group.ID,
		AccountName: "delete-check",
		Model:       "gpt-5",
		Models:      []string{"gpt-5"},
		Status:      "active",
	}
	require.NoError(t, repo.Create(ctx, record))

	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM hosted_openai_accounts WHERE account_id = $1", account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM accounts WHERE id = $1", account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM groups WHERE id = $1", group.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM users WHERE id = $1", user.ID)
	})

	require.NoError(t, repo.Delete(ctx, record.ID))

	_, err = repo.GetByID(ctx, record.ID)
	require.ErrorIs(t, err, service.ErrHostedOpenAIAccountNotFound)

	// 重复删除应返回 not found，而不是静默成功。
	require.ErrorIs(t, repo.Delete(ctx, record.ID), service.ErrHostedOpenAIAccountNotFound)
}

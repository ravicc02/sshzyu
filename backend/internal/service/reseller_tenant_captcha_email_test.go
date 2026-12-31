//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/stretchr/testify/require"
)

func tenantCtx() context.Context {
	return reseller.WithScope(context.Background(), reseller.Scope{Site: reseller.Site{
		ID: 7, Mode: "tenant", Brand: reseller.Brand{Name: "云杉 API"},
	}})
}

func TestVerifyCaptchaSkippedOnTenantStorefront(t *testing.T) {
	settings := map[string]string{
		SettingKeyTurnstileEnabled:   "true",
		SettingKeyTurnstileSecretKey: "turnstile-secret",
	}
	verifier := &turnstileVerifierSpy{}
	svc := newAuthServiceForCaptchaTest(settings, true, verifier, nil)

	require.NoError(t, svc.VerifyCaptcha(tenantCtx(), CaptchaProof{}, "203.0.113.10"))
	require.Zero(t, verifier.called)

	// Main site keeps the check.
	require.Error(t, svc.VerifyCaptcha(context.Background(), CaptchaProof{}, "203.0.113.10"))
}

func TestPublicSettingsCaptchaDisabledOnTenantStorefront(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{
		SettingKeyTurnstileEnabled:      "true",
		SettingKeyTurnstileSiteKey:      "site-key",
		SettingKeyTencentCaptchaEnabled: "true",
		SettingKeyAliyunCaptchaEnabled:  "true",
	}}
	svc := NewSettingService(repo, nil)

	tenant, err := svc.GetPublicSettings(tenantCtx())
	require.NoError(t, err)
	require.False(t, tenant.TurnstileEnabled)
	require.False(t, tenant.TencentCaptchaEnabled)
	require.False(t, tenant.AliyunCaptchaEnabled)

	main, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, main.TurnstileEnabled)
	require.True(t, main.TencentCaptchaEnabled)
	require.True(t, main.AliyunCaptchaEnabled)
}

func TestEmailBrandNameFollowsTenant(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{SettingKeySiteName: "时雨API"}}
	settings := NewSettingService(repo, nil)
	require.Equal(t, "云杉 API", settings.GetSiteName(tenantCtx()))
	require.Equal(t, "时雨API", settings.GetSiteName(context.Background()))

	notify := &NotificationEmailService{settingRepo: repo}
	require.Equal(t, "云杉 API", notify.siteName(tenantCtx()))
	require.Equal(t, "时雨API", notify.siteName(context.Background()))
}

func TestEmailQueueCarriesTenantBrand(t *testing.T) {
	queue := &EmailQueueService{taskChan: make(chan EmailTask, 2)}
	require.NoError(t, queue.EnqueueScopedVerifyCode(tenantCtx(), "a@example.com", "云杉 API"))
	require.NoError(t, queue.EnqueueScopedPasswordReset(tenantCtx(), "a@example.com", "云杉 API", "https://shop.example.com/reset-password"))

	verify := <-queue.taskChan
	require.EqualValues(t, 7, verify.TenantID)
	require.Equal(t, "云杉 API", verify.BrandName)
	reset := <-queue.taskChan
	require.EqualValues(t, 7, reset.TenantID)
	require.Equal(t, "云杉 API", reset.BrandName)
}

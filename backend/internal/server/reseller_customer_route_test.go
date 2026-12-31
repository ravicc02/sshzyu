package server

import "testing"

func TestCustomerRouteStorefrontFullUserSurface(t *testing.T) {
	allowed := []string{
		"/api/v1/auth/forgot-password", "/api/v1/auth/reset-password",
		"/api/v1/auth/passkey/login/begin",
		"/api/v1/user/aff", "/api/v1/user/aff/transfer",
		"/api/v1/user/totp/setup", "/api/v1/user/passkeys/register/begin",
		"/api/v1/user/mcp/config", "/api/v1/user/mcp/grants/:id",
		"/api/v1/batch-keys", "/api/v1/batch-keys/:batch_id",
		"/api/v1/channels/available", "/api/v1/model-plaza",
		"/api/v1/subscriptions", "/api/v1/subscriptions/summary",
		"/api/v1/channel-monitors", "/api/v1/channel-monitors/:id/status",
		"/api/v1/channel-monitor-v2/snapshot",
		"/api/v1/agent/conversations", "/api/v1/agent/runs/:run_id/events",
		"/api/v1/lottery/activity", "/api/v1/lottery/draw",
		"/api/v1/usage", "/api/v1/usage/dashboard/stats",
		"/v1/images/batches", "/v1/chat/completions",
	}
	for _, path := range allowed {
		if !customerRoute(path) {
			t.Errorf("customerRoute(%q) = false, want true", path)
		}
	}
	denied := []string{
		"/api/v1/payment/orders", "/api/v1/payment/config",
		"/api/v1/hosted-openai-accounts",
		"/api/v1/reseller/me", "/api/v1/admin/resellers/tenants",
		"/api/v1/admin/users", "/api/v1/announcements",
		"/api/v1/home/pricing", "/api/v1/auth/oauth/github/start",
		"/api/v1/user/auth-identities/bind/start",
	}
	for _, path := range denied {
		if customerRoute(path) {
			t.Errorf("customerRoute(%q) = true, want false", path)
		}
	}
}

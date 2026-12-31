package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRechargeProxyRewritesAndFiltersCookies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var gotCookie, gotAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCookie = r.Header.Get("Cookie")
		gotAuth = r.Header.Get("Authorization")
		http.SetCookie(w, &http.Cookie{Name: "acw_tc", Value: "v1", Domain: "wzyp.cn", Path: "/"})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		_, _ = w.Write([]byte(`<html><head><title>x</title></head><body><a href="https://wzyp.cn/shop/A">buy</a></body></html>`))
	}))
	defer upstream.Close()
	old := rechargeProxyUpstreamURL
	rechargeProxyUpstreamURL = func(host, path, rawQuery string) string { return upstream.URL + path }
	defer func() { rechargeProxyUpstreamURL = old }()

	r := gin.New()
	r.Any("/api/v1/recharge-proxy/*path", RechargeProxy)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/recharge-proxy/wzyp.cn/shop/A", nil)
	req.Header.Set("Authorization", "Bearer site-token")
	req.AddCookie(&http.Cookie{Name: "site_session", Value: "secret"})
	req.AddCookie(&http.Cookie{Name: "__wzyp_acw_tc", Value: "old"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if gotAuth != "" {
		t.Fatalf("site authorization leaked upstream: %q", gotAuth)
	}
	if gotCookie != "acw_tc=old" {
		t.Fatalf("cookie forwarding = %q, want only wzyp cookie", gotCookie)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `history.replaceState`) {
		t.Fatalf("replaceState missing: %s", body)
	}
	if !strings.Contains(body, `href="/api/v1/recharge-proxy/wzyp.cn/shop/A"`) {
		t.Fatalf("absolute link not rewritten: %s", body)
	}
	if rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want SAMEORIGIN", rec.Header().Get("X-Frame-Options"))
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'") {
		t.Fatalf("CSP frame-ancestors not self: %q", rec.Header().Get("Content-Security-Policy"))
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "__wzyp_acw_tc" || cookies[0].Domain != "" {
		t.Fatalf("response cookies = %+v", cookies)
	}
}

func TestRechargeProxyWAFChallengeKeepsProxyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Tengine-Error", "denied by http_custom")
		_, _ = w.Write([]byte(`<html><head></head><body><div id="aliyunCaptcha"></div><script>location.reload()</script></body></html>`))
	}))
	defer upstream.Close()
	old := rechargeProxyUpstreamURL
	rechargeProxyUpstreamURL = func(host, path, rawQuery string) string { return upstream.URL + path }
	defer func() { rechargeProxyUpstreamURL = old }()

	r := gin.New()
	r.Any("/api/v1/recharge-proxy/*path", RechargeProxy)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/recharge-proxy/wzyp.cn/shop/A", nil))
	if strings.Contains(rec.Body.String(), "history.replaceState") {
		t.Fatalf("WAF challenge page must not strip proxy prefix, reload would 404: %s", rec.Body.String())
	}
}

func TestRewriteRechargeProxyLocation(t *testing.T) {
	prefix := "/api/v1/recharge-proxy/wzyp.cn"
	cases := map[string]string{
		"https://wzyp.cn/shop/A?x=1":      prefix + "/shop/A?x=1",
		"https://pay.wzyp.cn/order/1":     "/api/v1/recharge-proxy/pay.wzyp.cn/order/1",
		"/shop/A":                         prefix + "/shop/A",
		prefix + "/shop/A":                prefix + "/shop/A",
		"https://example.com/shop/A":      "https://example.com/shop/A",
	}
	for in, want := range cases {
		if got := rewriteRechargeProxyLocation(in, "wzyp.cn", prefix); got != want {
			t.Fatalf("rewrite(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRechargeProxyRejectsOtherHosts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Any("/api/v1/recharge-proxy/*path", RechargeProxy)
	for _, path := range []string{"/api/v1/recharge-proxy/example.com/", "/api/v1/recharge-proxy/wzyp.cn.evil.com/", "/api/v1/recharge-proxy/127.0.0.1/"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s status %d, want 403", path, rec.Code)
		}
	}
}

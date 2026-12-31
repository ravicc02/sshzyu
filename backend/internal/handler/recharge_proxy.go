package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 充值页（wzyp 链动小铺）直嵌 iframe 时，ESA WAF 挑战在跨站 iframe 里过不了，
// 页面空白。改走本站同源代理转发：挑战脚本在本站源下运行、cookie 一方落盘，
// 店铺页才能正常显示。仅允许 wzyp.cn 及其子域，避免变成开放代理。
const rechargeProxyCookiePrefix = "__wzyp_"

var rechargeProxyClient = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// 测试可替换上游地址构造。
var rechargeProxyUpstreamURL = func(host, path, rawQuery string) string {
	u := "https://" + host + path
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	return u
}

func validRechargeProxyHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	return host == "wzyp.cn" || strings.HasSuffix(host, ".wzyp.cn")
}

var rechargeProxyHeadRe = regexp.MustCompile(`(?i)<head[^>]*>`)
var rechargeProxyAttrRe = regexp.MustCompile(`(?i)\b(src|href|action)="/([^"]*)`)
var rechargeProxyRootRe = regexp.MustCompile("([\"'`])/(package|ld|shopApi|static|assets|upload|uploads|images)/")

// RechargeProxy 转发 /api/v1/recharge-proxy/<host>/<path...> 到 https://<host>/<path...>
func RechargeProxy(c *gin.Context) {
	rest := strings.TrimPrefix(c.Param("path"), "/")
	host, upstreamPath, _ := strings.Cut(rest, "/")
	if !validRechargeProxyHost(host) {
		c.JSON(http.StatusForbidden, gin.H{"code": "RECHARGE_PROXY_HOST_FORBIDDEN", "message": "host not allowed"})
		return
	}
	upstreamPath = "/" + upstreamPath
	prefix := "/api/v1/recharge-proxy/" + host

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 8<<20))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method,
		rechargeProxyUpstreamURL(host, upstreamPath, c.Request.URL.RawQuery), bytes.NewReader(body))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	for k, vs := range c.Request.Header {
		switch strings.ToLower(k) {
		case "host", "cookie", "authorization", "accept-encoding", "connection", "content-length":
			continue
		case "referer":
			req.Header.Set(k, "https://"+host+"/")
		case "origin":
			req.Header.Set(k, "https://"+host)
		default:
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
	}
	// 只转发 wzyp 自己种下的 cookie（本站 cookie 绝不外发）：
	// 服务端 Set-Cookie 已改名前缀；WAF 挑战脚本用 document.cookie 自种的
	// acw_*/cdn_sec* 等名字原样放行，否则挑战过不了、页面一直转圈。
	var cookies []string
	for _, ck := range c.Request.Cookies() {
		switch {
		case strings.HasPrefix(ck.Name, rechargeProxyCookiePrefix):
			cookies = append(cookies, strings.TrimPrefix(ck.Name, rechargeProxyCookiePrefix)+"="+ck.Value)
		case strings.HasPrefix(ck.Name, "acw_"), strings.HasPrefix(ck.Name, "cdn_sec"),
			strings.HasPrefix(ck.Name, "__acw"), strings.HasPrefix(ck.Name, "esa_"),
			strings.HasPrefix(ck.Name, "ssxmod"):
			cookies = append(cookies, ck.Name+"="+ck.Value)
		}
	}
	if len(cookies) > 0 {
		req.Header.Set("Cookie", strings.Join(cookies, "; "))
	}

	resp, err := rechargeProxyClient.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": "RECHARGE_PROXY_UPSTREAM_ERROR", "message": "recharge page unavailable"})
		return
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	isHTML := strings.Contains(ct, "text/html")
	// ESA WAF 真人验证页：验证通过后脚本会 reload 当前 URL。
	// 若给它注入下面的 replaceState，地址已变成本站 /shop/...，
	// reload 就打到本站 SPA 路由 404。验证页必须保留代理前缀，
	// reload 回代理路径拿到店铺页后，再注入 replaceState。
	isWAFChallenge := resp.Header.Get("X-Tengine-Error") != "" ||
		bytes.Contains(data, []byte("aliyunCaptcha")) ||
		bytes.Contains(data, []byte("_waf_")) ||
		bytes.Contains(data, []byte("waf_nc"))
	if isHTML || strings.Contains(ct, "javascript") || strings.Contains(ct, "text/css") || strings.Contains(ct, "application/json") {
		text := string(data)
		text = strings.ReplaceAll(text, "https://"+host+"/", prefix+"/")
		text = strings.ReplaceAll(text, "https://wzyp.cn/", prefix+"/")
		text = strings.ReplaceAll(text, `https:\/\/`+host+`\/`, prefix+"/")
		text = strings.ReplaceAll(text, `https:\/\/wzyp.cn\/`, prefix+"/")
		text = strings.ReplaceAll(text, "//"+host+"/", prefix+"/")
		text = strings.ReplaceAll(text, "//wzyp.cn/", prefix+"/")
		// 店铺资源/API 用绝对路径（/package/...、/shopApi/...），
		// 不改写会打到本站根路径 404，页面只剩转圈。
		text = rechargeProxyAttrRe.ReplaceAllStringFunc(text, func(m string) string {
			if strings.Contains(m, prefix) {
				return m
			}
			if strings.Contains(m, `="//`) {
				return strings.Replace(m, `="//`, `="https://`, 1)
			}
			return rechargeProxyAttrRe.ReplaceAllString(m, `$1="`+prefix+`/$2`)
		})
		text = rechargeProxyRootRe.ReplaceAllString(text, `$1`+prefix+`/$2/`)
		if isHTML && !isWAFChallenge {
			// SPA 路由按 /shop/<id> 匹配，代理前缀会让它 not found；
			// 先把地址栏路径还原成店铺路径（资源/API 已改写走代理，不受影响）。
			base := `<script>if(location.pathname.indexOf("` + prefix + `/")===0){history.replaceState(null,"",location.pathname.slice(` + fmt.Sprint(len(prefix)) + `)+location.search+location.hash)}</script>`
			if loc := rechargeProxyHeadRe.FindStringIndex(text); loc != nil {
				text = text[:loc[1]] + base + text[loc[1]:]
			} else {
				text = base + text
			}
		}
		data = []byte(text)
	}

	for k, vs := range resp.Header {
		switch strings.ToLower(k) {
		case "content-length", "content-encoding", "transfer-encoding", "connection",
			"x-frame-options", "content-security-policy", "set-cookie":
			continue
		case "location":
			for _, v := range vs {
				c.Writer.Header().Add(k, rewriteRechargeProxyLocation(v, host, prefix))
			}
		default:
			for _, v := range vs {
				c.Writer.Header().Add(k, v)
			}
		}
	}
	for _, ck := range resp.Cookies() {
		ck.Name = rechargeProxyCookiePrefix + ck.Name
		ck.Domain = ""
		ck.Path = prefix + "/"
		ck.SameSite = http.SameSiteLaxMode
		http.SetCookie(c.Writer, ck)
	}
	// 本站安全头默认 DENY + frame-ancestors 'none'，代理页要能被本站 iframe 嵌入，
	// 且店铺页的内联挑战脚本/样式与支付表单需要放行，仅此路径覆盖。
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Content-Security-Policy", "default-src 'self' https: data: blob:; "+
		"script-src 'self' 'unsafe-inline' 'unsafe-eval' https:; "+
		"style-src 'self' 'unsafe-inline' https:; "+
		"img-src 'self' data: blob: https:; font-src 'self' data: https:; "+
		"connect-src 'self' https: wss:; frame-src https:; "+
		"frame-ancestors 'self'; form-action 'self' https:; base-uri 'self'")
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), data)
}

func rewriteRechargeProxyLocation(loc, host, prefix string) string {
	u, err := url.Parse(loc)
	if err != nil {
		return loc
	}
	if u.Host == "" {
		if strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(u.Path, prefix+"/") {
			u.Path = prefix + u.Path
		}
		return u.String()
	}
	if validRechargeProxyHost(u.Host) {
		// 必须先保存 host 再清空，否则拼出 /recharge-proxy//shop/... 跳 404。
		targetHost := u.Host
		u.Scheme = ""
		u.Host = ""
		u.Path = "/api/v1/recharge-proxy/" + targetHost + u.Path
		return u.String()
	}
	return loc
}

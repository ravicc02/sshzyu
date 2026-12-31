package reseller

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lib/pq"
	"golang.org/x/net/idna"
)

func (s *Store) Brand(ctx context.Context, tid int64, b Brand) error {
	b.Name = strings.TrimSpace(b.Name)
	b.RechargeURL = strings.TrimSpace(b.RechargeURL)
	if !validHTTPS(b.RechargeURL) {
		return invalid("充值页面必须使用有效的 HTTPS 网址。")
	}
	for _, field := range []struct {
		text  string
		limit int
	}{{b.Name, 120}, {b.Email, 120}, {b.QQ, 60}, {b.Wechat, 60}, {b.Announcement, 600}, {b.ApplicationReason, 1000}} {
		if utf8.RuneCountInString(field.text) > field.limit {
			return invalid("店铺资料超过长度限制。")
		}
	}
	if b.Logo != "" {
		prefix, data, ok := strings.Cut(b.Logo, ",")
		if !ok || len(data) > 614400 {
			return invalid("Logo 文件太大或格式无效。")
		}
		raw, err := base64.StdEncoding.DecodeString(data)
		if err != nil || len(raw) > 450*1024 {
			return invalid("Logo 文件无效。")
		}
		mime := http.DetectContentType(raw)
		if (mime != "image/png" && mime != "image/jpeg" && mime != "image/webp") || prefix != "data:"+mime+";base64" || bytes.Contains(raw, []byte("<script")) {
			return invalid("请上传 PNG、JPEG 或 WebP 格式的 Logo。")
		}
	}
	encoded, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `UPDATE reseller_tenants SET brand=$1 WHERE id=$2`, string(encoded), tid)
	return err
}

var hostname = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

func (s *Store) Bind(ctx context.Context, tid int64, raw string) error {
	host, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if err != nil || len(host) > 240 || !hostname.MatchString(host) || net.ParseIP(host) != nil || s.MainHosts[host] || host == s.Target {
		return invalid("请输入可用的完整域名。")
	}
	challenge, err := randomHex(20)
	if err != nil {
		return err
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		_, state, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if state == "sealed" {
			return ErrDenied
		}
		var n int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM reseller_domains WHERE tenant_id=$1`, tid).Scan(&n); err != nil {
			return err
		}
		if n >= 1 {
			return conflict("每分站只能绑定 1 个域名，请先解绑当前域名。")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO reseller_domains(tenant_id,host,challenge) VALUES($1,$2,$3)`, tid, host, "sshzyu-"+challenge)
		var dbErr *pq.Error
		if errors.As(err, &dbErr) && dbErr.Code == "23505" {
			return conflict("该域名已提交绑定。")
		}
		return err
	})
}
func (s *Store) Verify(ctx context.Context, tid int64, host string) error {
	var token string
	err := s.DB.QueryRowContext(ctx, `SELECT d.challenge FROM reseller_domains d JOIN reseller_tenants t ON t.id=d.tenant_id WHERE d.tenant_id=$1 AND d.host=$2 AND t.status<>'sealed'`, tid, host).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMissing
	}
	if err != nil {
		return err
	}
	lookup, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cname, err := s.Resolver.LookupCNAME(lookup, host+".")
	if err != nil || !strings.EqualFold(strings.TrimSuffix(cname, "."), s.Target) {
		return conflict("尚未检测到指向接入地址的 CNAME 记录。")
	}
	records, err := s.Resolver.LookupTXT(lookup, "_sshzyu."+host+".")
	if err != nil {
		return conflict("尚未检测到域名所有权 TXT 记录。")
	}
	for _, txt := range records {
		if txt != token {
			continue
		}
		result, err := s.DB.ExecContext(ctx, `UPDATE reseller_domains SET verified_at=COALESCE(verified_at,now()) WHERE tenant_id=$1 AND host=$2 AND challenge=$3`, tid, host, token)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return ErrMissing
		}
		if s.issueTLS == nil {
			return conflict("DNS 已验证，尚未配置 HTTPS 签发服务。")
		}
		if err = s.issueTLS(host); err != nil {
			return conflict("DNS 已验证，证书尚未签发。请检查证书服务后重试。")
		}
		return nil
	}
	return conflict("TXT 记录与当前验证值不一致。")
}
func (s *Store) Unbind(ctx context.Context, tid int64, host string) error {
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM reseller_domains d WHERE tenant_id=$1 AND host=$2 AND
  (d.verified_at IS NULL OR NOT EXISTS (SELECT 1 FROM reseller_domains other WHERE other.tenant_id=$1 AND other.host<>$2 AND (other.verified_at IS NULL OR other.expires_at IS NULL OR other.expires_at<=now())))`, tid, host)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return conflict("新域名和证书生效后才能解绑旧域名。")
		}
		return nil
	})
}

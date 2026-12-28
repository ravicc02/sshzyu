package reseller

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

// The local issuer is constrained to .localhost. Its signing key never leaves
// the protected data directory. Public hostnames require a real ACME issuer.
type localIssuer struct {
	mu   sync.Mutex
	dir  string
	root *x509.Certificate
	key  *ecdsa.PrivateKey
}

func serial() (*big.Int, error) { return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127)) }
func newLocalIssuer(dir string) (*localIssuer, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	issuer := &localIssuer{dir: dir}
	path := filepath.Join(dir, "issuer.pem")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return nil, e
		}
		n, e := serial()
		if e != nil {
			return nil, e
		}
		ca := &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: "SSHZYU Localhost Development CA"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().AddDate(3, 0, 0), IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true, PermittedDNSDomainsCritical: true, PermittedDNSDomains: []string{".localhost"}, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
		der, e := x509.CreateCertificate(rand.Reader, ca, ca, &k.PublicKey, k)
		if e != nil {
			return nil, e
		}
		raw, e := x509.MarshalECPrivateKey(k)
		if e != nil {
			return nil, e
		}
		b = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw})...)
		if e = os.WriteFile(path, b, 0600); e != nil {
			return nil, e
		}
	} else if err != nil {
		return nil, err
	}
	block, rest := pem.Decode(b)
	priv, _ := pem.Decode(rest)
	if block == nil || priv == nil {
		return nil, errors.New("invalid local CA files")
	}
	if issuer.root, err = x509.ParseCertificate(block.Bytes); err != nil {
		return nil, err
	}
	if issuer.key, err = x509.ParseECPrivateKey(priv.Bytes); err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(dir, "ca.crt"), pem.EncodeToMemory(block), 0644); err != nil {
		return nil, err
	}
	return issuer, nil
}
func (i *localIssuer) certificate(name string) (*tls.Certificate, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !hostname.MatchString(name) || !strings.HasSuffix(name, ".localhost") {
		return nil, ErrDenied
	}
	file := filepath.Join(i.dir, name+".pem")
	if cached, err := tls.LoadX509KeyPair(file, file); err == nil && cached.Leaf != nil && cached.Leaf.NotAfter.After(time.Now().Add(7*24*time.Hour)) && cached.Leaf.VerifyHostname(name) == nil {
		return &cached, nil
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	n, err := serial()
	if err != nil {
		return nil, err
	}
	leaf := &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: name}, DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().AddDate(0, 0, 90), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, i.root, &k.PublicKey, i.key)
	if err != nil {
		return nil, err
	}
	raw, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return nil, err
	}
	data := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw})...)
	if err = os.WriteFile(file, data, 0600); err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(data, data)
	return &pair, err
}

// StartTLS is opt-in. Only verified domain records may select a certificate.
// TLS-ALPN-01 needs the public ingress to forward TCP 443 to this listener.
func (s *Store) StartTLS() error {
	addr := os.Getenv("RESELLER_TLS_ADDR")
	if addr == "" {
		return nil
	}
	dir := os.Getenv("RESELLER_TLS_DIR")
	if dir == "" {
		return errors.New("RESELLER_TLS_DIR is required")
	}
	upstream, err := url.Parse(os.Getenv("RESELLER_TLS_UPSTREAM"))
	if err != nil || upstream.Scheme != "http" || upstream.Host == "" {
		return errors.New("invalid reseller frontend upstream")
	}
	authorized := func(ctx context.Context, host string) error {
		site, e := s.Resolve(ctx, host)
		if e != nil || site.ID == 0 {
			return ErrDenied
		}
		return nil
	}
	var local *localIssuer
	if os.Getenv("RESELLER_LOCAL_CA") == "1" {
		local, err = newLocalIssuer(dir)
		if err != nil {
			return err
		}
	}
	acmeEnabled := os.Getenv("RESELLER_ACME") == "1"
	manager := &autocert.Manager{Prompt: autocert.AcceptTOS, HostPolicy: authorized, Email: os.Getenv("RESELLER_ACME_EMAIL"), Cache: autocert.DirCache(filepath.Join(dir, "acme"))}
	tlsConfig := manager.TLSConfig()
	tlsConfig.MinVersion = tls.VersionTLS12
	issue := func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		name := Host(hello.ServerName)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := authorized(ctx, name); err != nil {
			return nil, err
		}
		var cert *tls.Certificate
		var e error
		if local != nil && strings.HasSuffix(name, ".localhost") {
			cert, e = local.certificate(name)
		} else if acmeEnabled {
			cert, e = manager.GetCertificate(hello)
		} else {
			return nil, errors.New("public ACME issuance is disabled")
		}
		if e != nil {
			return nil, e
		}
		if cert != nil && len(cert.Certificate) > 0 {
			leaf, parseErr := x509.ParseCertificate(cert.Certificate[0])
			if parseErr != nil {
				return nil, parseErr
			}
			if leaf.VerifyHostname(name) == nil && leaf.NotAfter.After(time.Now().Add(time.Hour)) {
				_, e = s.DB.ExecContext(context.Background(), `UPDATE reseller_domains SET expires_at=$1 WHERE host=$2 AND verified_at IS NOT NULL AND expires_at IS DISTINCT FROM $1`, leaf.NotAfter, name)
				if e != nil {
					return nil, e
				}
			}
		}
		return cert, nil
	}
	tlsConfig.GetCertificate = issue
	s.issueTLS = func(host string) error {
		_, e := issue(&tls.ClientHelloInfo{ServerName: host, SupportedProtos: []string{"h2", "http/1.1"}, SupportedVersions: []uint16{tls.VersionTLS13, tls.VersionTLS12}, SignatureSchemes: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256, tls.PSSWithSHA256}})
		return e
	}
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(upstream)
		r.Out.Host = r.In.Host
		r.SetXForwarded()
		r.Out.Header.Set("X-Forwarded-Proto", "https")
	}, FlushInterval: -1}
	server := &http.Server{Addr: addr, TLSConfig: tlsConfig, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || Host(r.Host) != Host(r.TLS.ServerName) || authorized(r.Context(), r.Host) != nil {
			http.Error(w, "Unknown storefront", http.StatusMisdirectedRequest)
			return
		}
		proxy.ServeHTTP(w, r)
	})}
	go func() {
		if err := server.ListenAndServeTLS("", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("reseller TLS stopped", "error", fmt.Sprint(err))
		}
	}()
	return nil
}

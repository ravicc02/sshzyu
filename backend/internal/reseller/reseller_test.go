package reseller

import (
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestResellerQuantization(t *testing.T) {
	for _, tc := range []struct{ official, take, retail, debit, cost, margin string }{
		{"0.000312", "1", "1.5", "0.000468", "0.000312", "0.000156"},
		{"0.000000005", "1", "1.5", "0.00000001", "0.00000001", "0"},
		{"7.0123456789", "1", "1", "7.01234568", "7.01234568", "0"},
	} {
		q := Quote{Take: decimal.RequireFromString(tc.take), Retail: decimal.RequireFromString(tc.retail)}
		debit, cost, margin := q.Amounts(decimal.RequireFromString(tc.official).InexactFloat64())
		require.Equal(t, tc.debit, debit.String())
		require.Equal(t, tc.cost, cost.String())
		require.Equal(t, tc.margin, margin.String())
		require.True(t, cost.Add(margin).Equal(debit))
	}
}
func TestRechargeOnlyHTTPS(t *testing.T) {
	for _, raw := range []string{"http://localhost/x", "//example.org/x", "javascript:alert(1)", "https://a:b@example.org", "https:///x", "https://example.org/ bad"} {
		require.False(t, validHTTPS(raw), raw)
	}
	require.True(t, validHTTPS(""))
	require.True(t, validHTTPS("https://pay.example.org/path?product=1"))
}
func TestLocalTLSIssuerOnlySignsLocalhost(t *testing.T) {
	issuer, err := newLocalIssuer(t.TempDir())
	require.NoError(t, err)
	cert, err := issuer.certificate("branch.localhost")
	require.NoError(t, err)
	require.NoError(t, cert.Leaf.VerifyHostname("branch.localhost"))
	require.NoError(t, cert.Leaf.CheckSignatureFrom(issuer.root))
	_, err = issuer.certificate("other.example.com")
	require.ErrorIs(t, err, ErrDenied)
}

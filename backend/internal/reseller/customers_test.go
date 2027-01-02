package reseller

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestGrantConsumedOffsetsSettlementDebit(t *testing.T) {
	for _, tc := range []struct{ debit, outstanding, consumed, ownerDebit string }{
		{"3", "0", "0", "3"},  // redeem-funded: owner pays full debit
		{"3", "10", "3", "0"}, // grant-funded: already paid at grant time
		{"3", "1.25", "1.25", "1.75"},
		{"0", "10", "0", "0"},
	} {
		debit := decimal.RequireFromString(tc.debit)
		consumed := grantConsumed(debit, decimal.RequireFromString(tc.outstanding))
		require.Equal(t, tc.consumed, consumed.String(), tc)
		require.Equal(t, tc.ownerDebit, debit.Sub(consumed).String(), tc)
	}
}

// A granted balance spent in full costs the owner exactly the upstream cost:
// grant X out, settlement debit X offset by the grant, margin back.
func TestGrantThenSpendCostsOwnerOnlyTake(t *testing.T) {
	q := Quote{Take: decimal.RequireFromString("1"), Retail: decimal.RequireFromString("1.5")}
	debit, cost, margin := q.Amounts(40) // debit 60, cost 40, margin 20
	grant := debit
	consumed := grantConsumed(debit, grant)
	ownerNet := grant.Neg().Sub(debit.Sub(consumed)).Add(margin)
	require.True(t, ownerNet.Equal(cost.Neg()), "owner net %s, want -%s", ownerNet, cost)
}

func TestValidTransferAmount(t *testing.T) {
	for _, raw := range []string{"0", "-1", "0.000000001", "1000000.01"} {
		require.False(t, validTransferAmount(decimal.RequireFromString(raw)), raw)
	}
	for _, raw := range []string{"0.00000001", "1", "1000000"} {
		require.True(t, validTransferAmount(decimal.RequireFromString(raw)), raw)
	}
}

func TestValidCustomerRateFloorIsTake(t *testing.T) {
	take := decimal.RequireFromString("1.2")
	require.False(t, validCustomerRate(decimal.RequireFromString("1.1999"), take))
	require.True(t, validCustomerRate(decimal.RequireFromString("1.2"), take))
	require.True(t, validCustomerRate(decimal.RequireFromString("2.5"), take))
	require.False(t, validCustomerRate(decimal.RequireFromString("1.20001"), take))
	require.False(t, validCustomerRate(decimal.Zero, take))
}

// Customer rate replaces retail in the quote: debit and margin follow it.
func TestCustomerRateQuoteAmounts(t *testing.T) {
	q := Quote{Take: decimal.RequireFromString("1"), Retail: decimal.RequireFromString("1.2")}
	debit, cost, margin := q.Amounts(10)
	require.Equal(t, "12", debit.String())
	require.Equal(t, "10", cost.String())
	require.Equal(t, "2", margin.String())
}

func TestGeneratePasswordAndValidation(t *testing.T) {
	seen := map[string]bool{}
	for range 20 {
		password, err := generatePassword()
		require.NoError(t, err)
		require.Len(t, password, 18)
		require.True(t, validPassword(password))
		require.False(t, seen[password])
		seen[password] = true
	}
	require.False(t, validPassword("12345"))
	require.False(t, validPassword(string(make([]byte, 73))))
}

// Owner self-use: debit equals take cost on token and media, margin zero.
func TestOwnerSelfUseQuoteZeroMargin(t *testing.T) {
	rate := decimal.RequireFromString("9")
	q := Quote{Take: decimal.RequireFromString("0.4"), Retail: decimal.RequireFromString("0.48"), Legacy: decimal.RequireFromString("0.48"), CustomerRate: &rate,
		Rules: []Rule{{Unit: Image, Kind: "fixed", Value: "0.12"}}}
	ownerSelfUse(&q)
	require.Nil(t, q.CustomerRate)
	charge, err := q.Calculate([]Line{{Unit: Token, Model: "m", Base: decimal.RequireFromString("10"), Quantity: decimal.NewFromInt(1)}})
	require.NoError(t, err)
	require.Equal(t, "4", charge.Debit.String())
	require.Equal(t, "4", charge.Cost.String())
	require.True(t, charge.Margin.IsZero())
	charge, err = q.Calculate([]Line{{Unit: Image, Model: "m", Base: decimal.RequireFromString("0.3"), Quantity: decimal.NewFromInt(3)}})
	require.NoError(t, err)
	require.Equal(t, "0.12", charge.Debit.String())
	require.True(t, charge.Margin.IsZero())
}

// Quick-list percent rule: +20% on take cost for media units too.
func TestPercentRuleMediaMarkup(t *testing.T) {
	q := Quote{Take: decimal.RequireFromString("0.5"), Retail: decimal.RequireFromString("0.6"),
		Rules: []Rule{{Unit: Image, Kind: "percent", Value: "20"}}}
	charge, err := q.Calculate([]Line{{Unit: Image, Model: "m", Base: decimal.RequireFromString("0.2"), Quantity: decimal.NewFromInt(2)}})
	require.NoError(t, err)
	require.Equal(t, "0.12", charge.Debit.String())
	require.Equal(t, "0.1", charge.Cost.String())
	require.Equal(t, "0.02", charge.Margin.String())
}

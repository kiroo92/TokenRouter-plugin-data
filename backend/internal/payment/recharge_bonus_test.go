package payment

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestQuoteRechargeBonus matches published discount examples and arbitrary custom
// tiers. It protects threshold selection, personal multipliers, and the distinction
// between money collected and the free portion of credited balance.
func TestQuoteRechargeBonus(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	cfg := &PaymentConfig{RechargeBonusMode: RechargeBonusModeDiscount, RechargeBonusTiers: []RechargeBonusTier{
		{MinAmount: 50, BonusPercent: 2},
		{MinAmount: 100, BonusPercent: 3},
		{MinAmount: 500, BonusPercent: 4},
		{MinAmount: 1000, BonusPercent: 5},
	}}
	for _, tc := range []struct {
		amount float64 // requested recharge principal
		pay    float64 // expected discounted principal
		bonus  float64 // expected free balance units
	}{{49.99, 49.99, 0}, {50, 49, 1}, {100, 97, 3}, {499.99, 484.99, 15}, {500, 480, 20}, {1000, 950, 50}, {2000, 1900, 100}} {
		quote := QuoteRechargeBonus(cfg, tc.amount, 1, "CNY", now)
		require.Equal(t, tc.pay, quote.PayBase)
		require.Equal(t, tc.amount, quote.Credited)
		require.Equal(t, tc.bonus, quote.Bonus)
	}
	cfg.RechargeBonusTiers = []RechargeBonusTier{{MinAmount: 37, BonusPercent: 12.5}}
	quote := QuoteRechargeBonus(cfg, 40, 2, "CNY", now)
	require.Equal(t, RechargeBonusQuote{PayBase: 35, Credited: 80, Bonus: 10, Percent: 12.5}, quote)
	cfg.RechargeBonusMode = RechargeBonusModeBonus
	quote = QuoteRechargeBonus(cfg, 40, 2, "CNY", now)
	require.Equal(t, RechargeBonusQuote{PayBase: 40, Credited: 90, Bonus: 10, Percent: 12.5}, quote)
	cfg.RechargeBonusTiers = []RechargeBonusTier{{MinAmount: 0, BonusPercent: 1.15}}
	require.Equal(t, RechargeBonusQuote{PayBase: 10, Credited: 10.12, Bonus: 0.12, Percent: 1.15}, QuoteRechargeBonus(cfg, 10, 1, "CNY", now))
}

// TestQuoteRechargeBonusDeadlineAndCurrency observes expiration at its exact instant
// and currency rounding at zero and three decimal places. Nonproductive discounts
// retain upstream's ordinary-price fallback instead of producing a free payment.
func TestQuoteRechargeBonusDeadlineAndCurrency(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	cfg := &PaymentConfig{RechargeBonusMode: RechargeBonusModeDiscount, RechargeBonusTiers: []RechargeBonusTier{{MinAmount: 0, BonusPercent: 5}}}
	require.Equal(t, 96.0, QuoteRechargeBonus(cfg, 101, 1, "JPY", now).PayBase)
	require.Equal(t, 0.955, QuoteRechargeBonus(cfg, 1.005, 1, "KWD", now).PayBase)
	require.Equal(t, 0.01, QuoteRechargeBonus(cfg, 0.01, 1, "CNY", now).PayBase)
	cfg.RechargeBonusEndsAt = now.Format(time.RFC3339)
	require.Equal(t, 95.0, QuoteRechargeBonus(cfg, 100, 1, "CNY", now.Add(-time.Nanosecond)).PayBase)
	require.Equal(t, 100.0, QuoteRechargeBonus(cfg, 100, 1, "CNY", now).PayBase)
	cfg.RechargeBonusEndsAt = "invalid"
	require.Zero(t, QuoteRechargeBonus(cfg, 100, 1, "CNY", now).Bonus)
}

// TestNormalizeRechargeBonusTiers rejects ambiguous submitted tiers without mutating
// their input. Historical parsing retains upstream's first-valid-row behavior while
// fresh writes enforce finite values, decimal precision and the twenty-row ceiling.
func TestNormalizeRechargeBonusTiers(t *testing.T) {
	input := []RechargeBonusTier{{MinAmount: 100, BonusPercent: 5}, {MinAmount: 37, BonusPercent: 2.5}}
	result, err := NormalizeRechargeBonusTiers(input)
	require.NoError(t, err)
	require.Equal(t, 37.0, result[0].MinAmount)
	require.Equal(t, 100.0, input[0].MinAmount)
	for _, invalid := range [][]RechargeBonusTier{
		{{MinAmount: -1}},
		{{MinAmount: math.Inf(1)}},
		{{BonusPercent: math.NaN()}},
		{{BonusPercent: 1001}},
		{{MinAmount: 0.001}},
		{{BonusPercent: 0.001}},
		{{MinAmount: 1}, {MinAmount: 1}},
		make([]RechargeBonusTier, 21),
	} {
		_, err := NormalizeRechargeBonusTiers(invalid)
		require.Error(t, err)
	}
	result = ParseRechargeBonusTiers(`[{"min_amount":50,"bonus_percent":2},{"min_amount":50,"bonus_percent":9},{"min_amount":-1,"bonus_percent":5}]`)
	require.Equal(t, []RechargeBonusTier{{MinAmount: 50, BonusPercent: 2}}, result)
	require.Empty(t, ParseRechargeBonusTiers("broken"))
}

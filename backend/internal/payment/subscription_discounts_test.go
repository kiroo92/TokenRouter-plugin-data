package payment

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// discountPolicyMemory captures validated writes without providing checkout persistence.
type discountPolicyMemory struct {
	SubscriptionDiscountStore                           // unused methods fail if invoked
	saved                     SubscriptionDiscountInput // last policy submitted to storage
}

// TestSubscriptionDiscountPayment protects the meaning of an 88-percent payment.
// Discounting precedes channel fees and keeps the original subscription price
// separate, including currencies that use zero or three fractional digits.
func TestSubscriptionDiscountPayment(t *testing.T) {
	fee, reduction, err := SubscriptionDiscountPayment(100, 88, FeeConfig{FixedFee: 1, FeeRate: 2}, "CNY")
	require.NoError(t, err)
	require.Equal(t, 88.0, fee.BaseAmount)
	require.Equal(t, 12.0, reduction)
	require.Equal(t, 90.76, fee.PayAmount)
	fee, _, err = SubscriptionDiscountPayment(101, 88, FeeConfig{}, "JPY")
	require.NoError(t, err)
	require.Equal(t, 89.0, fee.PayAmount)
	fee, _, err = SubscriptionDiscountPayment(1.005, 88, FeeConfig{}, "KWD")
	require.NoError(t, err)
	require.Equal(t, 0.884, fee.PayAmount)
	_, _, err = SubscriptionDiscountPayment(0.01, 1, FeeConfig{}, "CNY")
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_TOO_SMALL", apperror.Reason(err))
	_, _, err = SubscriptionDiscountPayment(1, 88, FeeConfig{}, "JPY")
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_TOO_SMALL", apperror.Reason(err))
	for _, percent := range []float64{0, 100, -1, math.NaN(), math.Inf(1)} {
		_, _, err = SubscriptionDiscountPayment(100, percent, FeeConfig{}, "CNY")
		require.Error(t, err)
	}
}

// TestValidateSubscriptionDiscount exercises total and per-buyer limits alongside
// plan and expiration restrictions. Reserved orders consume capacity, and an
// expiry equal to the current instant cannot admit a new discounted purchase.
func TestValidateSubscriptionDiscount(t *testing.T) {
	now := time.Now()
	code := &SubscriptionDiscount{SubscriptionDiscountInput: SubscriptionDiscountInput{Enabled: true, PayPercent: 88, MaxUses: 3, MaxUsesPerUser: 1, PlanIDs: []int64{7}}, UsedCount: 1, ReservedCount: 1}
	require.NoError(t, ValidateSubscriptionDiscount(code, 0, 7, now))
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_PLAN", apperror.Reason(ValidateSubscriptionDiscount(code, 0, 8, now)))
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_USER_LIMIT", apperror.Reason(ValidateSubscriptionDiscount(code, 1, 7, now)))
	code.ReservedCount++
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_EXHAUSTED", apperror.Reason(ValidateSubscriptionDiscount(code, 0, 7, now)))
	code.MaxUses = 0
	code.MaxUsesPerUser = 0
	require.NoError(t, ValidateSubscriptionDiscount(code, 99, 7, now))
	code.ExpiresAt = &now
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_INVALID", apperror.Reason(ValidateSubscriptionDiscount(code, 0, 7, now)))
}

// SaveDiscountCode records the supplied validated policy for service contract tests.
func (s *discountPolicyMemory) SaveDiscountCode(_ context.Context, id int64, input SubscriptionDiscountInput) (*SubscriptionDiscount, error) {
	s.saved = input
	return &SubscriptionDiscount{ID: id, SubscriptionDiscountInput: input}, nil
}

// TestSaveSubscriptionDiscount validates normalization and rejects ambiguous policies.
// Invalid percentages, repeated plan identifiers and negative limits must fail
// before reaching persistence; valid code text normalizes to one immutable identity.
func TestSaveSubscriptionDiscount(t *testing.T) {
	store := &discountPolicyMemory{}
	service := NewSubscriptionDiscounts(store)
	input := SubscriptionDiscountInput{Code: " save88 ", PayPercent: 88, MaxUsesPerUser: 1, Enabled: true}
	_, err := service.SaveDiscountCode(context.Background(), 0, input)
	require.NoError(t, err)
	require.Equal(t, "SAVE88", store.saved.Code)
	require.NotNil(t, store.saved.PlanIDs)
	input.PayPercent = 88.001
	_, err = service.SaveDiscountCode(context.Background(), 0, input)
	require.Error(t, err)
	input.PayPercent = 88
	input.PlanIDs = []int64{7, 7}
	_, err = service.SaveDiscountCode(context.Background(), 0, input)
	require.Error(t, err)
}

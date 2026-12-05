package payment

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fulfillment_test.go checks first-payment transaction binding and the purchased
// credit used for affiliate rebates against persisted order snapshots.
// These pure checks complement PostgreSQL tests that exercise competing
// callbacks, queries, and entitlement grants through the public payment flow.

// TestAffiliateRebateExcludesFreeCredit uses saved order amounts for ordinary,
// bonus and discounted purchases. The rebate base must exclude free credit while
// historical zero-bonus orders retain their original purchased units.
func TestAffiliateRebateExcludesFreeCredit(t *testing.T) {
	for _, tc := range []struct {
		amount float64 // total credited balance units
		bonus  float64 // included free balance units
		want   float64 // purchased units for rebates
	}{{1000, 0, 1000}, {1050, 50, 1000}, {1000, 50, 950}, {10.12, 0.12, 10}, {100, 101, 0}} {
		require.Equal(t, tc.want, AffiliateRebateBasePoints(&Order{OrderType: OrderTypeBalance, Amount: tc.amount, BonusAmount: tc.bonus}))
	}
}

// TestEasyPayMerchantNumberBindingLimits permits a confirmed initial echo only
// before payment in recoverable states. Other references, providers, and
// settled observations retain their original transaction binding.
func TestEasyPayMerchantNumberBindingLimits(t *testing.T) {
	confirmed := map[string]string{EasyPayConfirmedMerchantOrderNo: "merchant-order"}
	for _, status := range []string{OrderStatusPending, OrderStatusProcessing, OrderStatusExpired, OrderStatusCancelled} {
		t.Run(status, func(t *testing.T) {
			order := &Order{OutTradeNo: "merchant-order", PaymentTradeNo: "merchant-order", Status: status}
			require.NoError(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade", confirmed))
			require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade", nil))
			require.Error(t, validatePaymentTradeNumber(order, TypeEPUSDT, "real-trade", confirmed))
			require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "", confirmed))
			require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade",
				map[string]string{EasyPayConfirmedMerchantOrderNo: "another-order"}))
			now := time.Now()
			order.PaidAt = &now
			require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade", confirmed))
			order.PaidAt = nil
			order.PaymentTradeNo = "different-create-reference"
			require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade", confirmed))
		})
	}
	for _, status := range []string{OrderStatusPaid, OrderStatusRecharging, OrderStatusCompleted, OrderStatusFailed, OrderStatusRefunded, "UNKNOWN"} {
		order := &Order{OutTradeNo: "merchant-order", PaymentTradeNo: "merchant-order", Status: status}
		require.Error(t, validatePaymentTradeNumber(order, TypeEasyPay, "real-trade", confirmed), status)
		require.NoError(t, validatePaymentTradeNumber(order, TypeEasyPay, "merchant-order", nil), status)
	}
}

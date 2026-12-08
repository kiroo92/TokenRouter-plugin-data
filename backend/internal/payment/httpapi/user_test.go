package httpapi

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/payment"
)

// user_test.go checks monetary identities and buyer invoice claims published by
// order responses. Shared stored observations must retain subscription
// face amounts separately from channel charges, while balance quantities omit
// a monetary unit because account settings determine their presentation.

// TestWeChatContinuationKeepsDiscount transports an applied code through OAuth
// URL creation and a signed resume token. Returning checkout must restore that
// code alongside the plan without accepting a different client-supplied code.
func TestWeChatContinuationKeepsDiscount(t *testing.T) {
	start, err := payment.BuildWeChatPaymentOAuthStartURL(payment.CreateOrderRequest{OrderType: payment.OrderTypeSubscription, PlanID: 7, PaymentType: payment.TypeWxpay, DiscountCode: "SAVE88", DiscountPayPercent: 88}, "snsapi_base")
	require.NoError(t, err)
	parsed, err := url.Parse(start)
	require.NoError(t, err)
	require.Equal(t, "SAVE88", parsed.Query().Get("discount_code"))
	signer := payment.NewPaymentResumeService([]byte("discount-resume-fixture-key-32bytes"))
	token, err := signer.CreateWeChatPaymentResumeToken(payment.WeChatPaymentResumeClaims{OpenID: "buyer-openid", PaymentType: payment.TypeWxpay, OrderType: payment.OrderTypeSubscription, PlanID: 7, DiscountCode: "SAVE88", DiscountPayPercent: 88})
	require.NoError(t, err)
	claims, err := signer.ParseWeChatPaymentResumeToken(token)
	require.NoError(t, err)
	req := CreateOrderRequest{DiscountCode: "WRONG", PaymentType: payment.TypeWxpay}
	require.NoError(t, UserApplyWeChatPaymentResumeClaims(&req, claims))
	require.Equal(t, "SAVE88", req.DiscountCode)
	require.Equal(t, 88.0, req.DiscountPayPercent)
	require.Equal(t, int64(7), req.PlanID)
}

// TestOrderResultsSeparatePriceAndPaymentCurrencies supplies a converted
// subscription and a balance recharge. Both response builders retain their
// numeric amounts and publish price currency only for the subscription.
func TestOrderResultsSeparatePriceAndPaymentCurrencies(t *testing.T) {
	for _, orderType := range []string{payment.OrderTypeSubscription, payment.OrderTypeBalance} {
		t.Run(orderType, func(t *testing.T) {
			order := &payment.Order{
				OrderType: orderType, Amount: 10, PayAmount: 72, FeeAmount: 2,
				ProviderSnapshot: map[string]any{"currency": "CNY"},
			}
			order.PlanSnapshot.Currency = "USD"
			user := UserSanitizePaymentOrderForResponse(order)
			public := UserBuildPublicOrderResult(order)
			want := ""
			if orderType == payment.OrderTypeSubscription {
				want = "USD"
			}
			require.Equal(t, want, user.AmountCurrency)
			require.Equal(t, want, public.AmountCurrency)
			require.Equal(t, "CNY", user.Currency)
			require.Equal(t, "CNY", public.Currency)
			require.Equal(t, 10.0, user.Amount)
			require.Equal(t, 10.0, public.Amount)
			require.Equal(t, 72.0, user.PayAmount)
			require.Equal(t, 72.0, public.PayAmount)
			for _, result := range []any{user, public} {
				body, err := json.Marshal(result)
				require.NoError(t, err)
				if want == "" {
					require.NotContains(t, string(body), "amount_currency")
				} else {
					require.Contains(t, string(body), `"amount_currency":"USD"`)
				}
			}
		})
	}
}

// TestUserInvoiceClaimProjection retains the buyer-list claim observation in JSON.
// A claimed purchase must reach browser eligibility checks without exposing any
// application identity, and unclaimed purchases omit the optional marker.
func TestUserInvoiceClaimProjection(t *testing.T) {
	for _, claimed := range []bool{false, true} {
		result := UserSanitizePaymentOrderForResponse(&payment.Order{InvoiceClaimed: claimed})
		body, err := json.Marshal(result)
		require.NoError(t, err)
		require.Equal(t, claimed, result.InvoiceClaimed)
		if claimed {
			require.Contains(t, string(body), `"invoice_claimed":true`)
		} else {
			require.NotContains(t, string(body), "invoice_claimed")
		}
	}
}

// TestBuyerOrderProductName uses historical purchase names for invoice selection.
// A saved payment subject wins over plan fields, while legacy snapshots fall back
// to their product or plan name without exposing private provider configuration.
func TestBuyerOrderProductName(t *testing.T) {
	cases := []struct {
		name    string // fixture scenario name
		subject any    // recorded subject representation
		product string // saved plan product
		plan    string // saved plan name
		want    string // expected buyer label
	}{
		{name: "payment subject", subject: " Original recharge ", product: "Plan product", plan: "Plan name", want: "Original recharge"},
		{name: "legacy plan product", product: " Original product ", plan: "Plan name", want: "Original product"},
		{name: "legacy plan name", product: "  ", plan: " Original plan ", want: "Original plan"},
		{name: "nonstring subject", subject: 42, plan: "Plan name", want: "Plan name"},
		{name: "empty legacy name"},
	}
	for _, fixture := range cases {
		t.Run(fixture.name, func(t *testing.T) {
			order := &payment.Order{ProviderSnapshot: map[string]any{"display_subject": fixture.subject, "api_key": "private-provider-fixture"}}
			order.PlanSnapshot.ProductName = fixture.product
			order.PlanSnapshot.Name = fixture.plan
			result := UserSanitizePaymentOrderForResponse(order)
			require.Equal(t, fixture.want, result.ProductName)
			body, err := json.Marshal(result)
			require.NoError(t, err)
			require.NotContains(t, string(body), "private-provider-fixture")
			require.NotContains(t, string(body), "provider_snapshot")
			if fixture.want == "" {
				require.NotContains(t, string(body), "product_name")
			} else {
				require.Contains(t, string(body), `"product_name":"`+fixture.want+`"`)
			}
		})
	}
}

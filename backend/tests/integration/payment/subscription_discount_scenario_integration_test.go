//go:build integration

package payment_test

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/payment"
	paymentpostgres "github.com/TokenFlux/TokenRouter/internal/payment/postgres"
	paymentadapter "github.com/TokenFlux/TokenRouter/internal/payment/provider"
	paymenttestkit "github.com/TokenFlux/TokenRouter/internal/payment/testkit"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
	settingscore "github.com/TokenFlux/TokenRouter/internal/settings"
)

// subscription_discount_scenario_integration_test.go exercises discount policy
// storage and checkout reservation against migrated PostgreSQL. Concurrent order
// creation competes for the same final code slot, while cancellations, paid
// orders, refunds and changed policies determine subsequent admission.
//
// These tests call the actual OrderStore transaction so code locking and order
// insertion share one connection. No payment provider is contacted. Persisted
// amounts are checked separately from capacity, and fixture cleanup removes
// orders before their buyer and policy rows to preserve foreign-key ownership.

// TestSubscriptionDiscountCheckout compares preview, provider initiation and the
// saved order through real checkout. A discounted purchase retains the complete
// plan snapshot while the gateway receives the reduced principal plus its fee.
// CNY and USD plan prices share CNY settlement, proving conversion precedes
// discounting without changing the entitlement price saved on the order.
func TestSubscriptionDiscountCheckout(t *testing.T) {
	for _, currency := range []string{"CNY", "USD"} {
		t.Run(currency, func(t *testing.T) {
			ctx := context.Background()
			client := testEntClient(t)
			user, err := client.User.Create().SetEmail("discount-checkout@example.com").SetPasswordHash("hash").Save(ctx)
			require.NoError(t, err)
			plan, err := client.SubscriptionPlan.Create().SetName("Discounted monthly plan").SetPrice(100).SetCurrency(currency).SetForSale(true).SetMonthlyLimitUsd(1000).Save(ctx)
			require.NoError(t, err)
			instance, err := client.PaymentProviderInstance.Create().SetName("discount local provider").SetProviderKey(payment.TypeEasyPay).
				SetConfig(`{"pid":"1000","pkey":"local-secret","apiBase":"https://merchant.example.com","notifyUrl":"https://site.example.com/notify","returnUrl":"https://site.example.com/payment/result","paymentMode":"popup"}`).
				SetSupportedTypes(payment.TypeAlipay).SetPaymentMode("popup").SetEnabled(true).Save(ctx)
			require.NoError(t, err)
			store := paymentpostgres.NewOrderStore(client)
			service := payment.NewSubscriptionDiscounts(store)
			code, err := service.SaveDiscountCode(ctx, 0, payment.SubscriptionDiscountInput{Code: "CHECK88", PayPercent: 88, Enabled: true, MaxUses: 3, MaxUsesPerUser: 1, PlanIDs: []int64{plan.ID}})
			require.NoError(t, err)
			t.Cleanup(func() {
				_, err := client.ExecContext(context.Background(), `DELETE FROM payment_orders WHERE subscription_discount_code=$1`, code.Code)
				require.NoError(t, err)
				_, err = client.ExecContext(context.Background(), `DELETE FROM subscription_discount_codes WHERE id=$1`, code.ID)
				require.NoError(t, err)
				require.NoError(t, client.PaymentProviderInstance.DeleteOneID(instance.ID).Exec(context.Background()))
				require.NoError(t, client.SubscriptionPlan.DeleteOneID(plan.ID).Exec(context.Background()))
			})
			settings := &paymentFulfillmentSettingRepoStub{values: map[string]string{settingscore.SettingKeyPaymentEnabled: "true", payment.SettingRechargeFeeRate: "2", payment.SettingPaymentExchangeRates: `{"USD":7.25}`}}
			cfg := paymenttestkit.Configuration(client, settings, nil)
			instances := paymentpostgres.NewInstanceStore(client)
			checkout := payment.NewCheckout(store, cfg, payment.NewVisibleMethodLoadBalancer(payment.NewDefaultLoadBalancer(instances, nil), cfg), nil, payment.CheckoutRuntime{
				Discounts: service,
				User: func(context.Context, int64) (*payment.Buyer, error) {
					return &payment.Buyer{ID: user.ID, Email: user.Email, Status: payment.EntityStatusActive}, nil
				},
				CreateProvider: paymentadapter.CreateProvider,
			})
			preview, err := checkout.QuoteSubscriptionDiscount(ctx, user.ID, plan.ID, payment.TypeAlipay, "check88")
			require.NoError(t, err)
			original, payable, reduction := 100.0, 89.76, 12.0
			if currency == "USD" {
				original, payable, reduction = 725, 650.76, 87
			}
			require.Equal(t, original, preview.OriginalAmount)
			require.Equal(t, payable, preview.PayAmount)
			before, _, err := store.FindDiscountCode(ctx, code.Code, user.ID)
			require.NoError(t, err)
			require.Zero(t, before.ReservedCount)
			request := payment.CreateOrderRequest{UserID: user.ID, PlanID: plan.ID, OrderType: payment.OrderTypeSubscription, PaymentType: payment.TypeAlipay, DiscountCode: "check88", DiscountPayPercent: preview.PayPercent, SrcHost: "site.example.com", SrcURL: "https://site.example.com/purchase", ReturnURL: "https://site.example.com/payment/result"}
			changedPolicy := code.SubscriptionDiscountInput
			changedPolicy.PayPercent = 90
			_, err = service.SaveDiscountCode(ctx, code.ID, changedPolicy)
			require.NoError(t, err)
			_, err = checkout.CreateOrder(ctx, request)
			require.Equal(t, "SUBSCRIPTION_DISCOUNT_CHANGED", apperror.Reason(err))
			_, err = service.SaveDiscountCode(ctx, code.ID, code.SubscriptionDiscountInput)
			require.NoError(t, err)
			created, err := checkout.CreateOrder(ctx, request)
			require.NoError(t, err)
			require.Equal(t, preview.PayAmount, created.PayAmount)
			link, err := url.Parse(created.PayURL)
			require.NoError(t, err)
			require.Equal(t, fmt.Sprintf("%.2f", payable), link.Query().Get("money"))
			order, err := store.Order(ctx, created.OrderID)
			require.NoError(t, err)
			require.Equal(t, 100.0, order.Amount)
			require.Equal(t, 100.0, order.PlanSnapshot.Price)
			require.Equal(t, 1000.0, *order.PlanSnapshot.MonthlyLimitUSD)
			require.Equal(t, reduction, order.SubscriptionDiscountAmount)
			require.Equal(t, currency, order.PlanSnapshot.Currency)
			_, err = checkout.QuoteSubscriptionDiscount(ctx, user.ID, plan.ID, payment.TypeAlipay, code.Code)
			require.Equal(t, "SUBSCRIPTION_DISCOUNT_USER_LIMIT", apperror.Reason(err))
		})
	}
}

// TestSubscriptionDiscountReservation serializes concurrent claims for the final
// available slot. Cancellation releases an unpaid reservation, while payment and
// refund keep the use consumed and historical pricing stays unchanged.
func TestSubscriptionDiscountReservation(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user, err := client.User.Create().SetEmail("discount-reservation@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	store := paymentpostgres.NewOrderStore(client)
	service := payment.NewSubscriptionDiscounts(store)
	policy := payment.SubscriptionDiscountInput{Code: "ONLY88", PayPercent: 88, Enabled: true, MaxUses: 1, MaxUsesPerUser: 1, PlanIDs: []int64{7}}
	code, err := service.SaveDiscountCode(ctx, 0, policy)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := client.ExecContext(context.Background(), `DELETE FROM payment_orders WHERE subscription_discount_code=$1`, code.Code)
		require.NoError(t, err)
		_, err = client.ExecContext(context.Background(), `DELETE FROM subscription_discount_codes WHERE id=$1`, code.ID)
		require.NoError(t, err)
		require.NoError(t, client.User.DeleteOneID(user.ID).Exec(context.Background()))
	})
	planID := int64(7)
	draft := payment.CheckoutDraft{MaxPending: 20, TimeoutMinutes: 30, Order: payment.Order{
		UserID: user.ID, UserEmail: user.Email, OrderType: payment.OrderTypeSubscription,
		PlanID: &planID, Amount: 100, PayAmount: 88, PaymentType: payment.TypeAlipay,
		SubscriptionDiscountCode: code.Code, SubscriptionDiscountPercent: 88, SubscriptionDiscountAmount: 12,
	}}
	results := make(chan *payment.Order, 8)
	errors := make(chan error, 8)
	var workers sync.WaitGroup
	// Start all claimants before collecting results; only the row-lock winner
	// may commit an order while subsequent transactions observe that reserved slot.
	for range 8 {
		workers.Go(func() {
			order, err := store.CreateCheckout(ctx, draft)
			results <- order
			errors <- err
		})
	}
	workers.Wait()
	close(results)
	close(errors)
	var winner *payment.Order
	var successes int
	for order := range results {
		if order != nil {
			successes++
			winner = order
		}
	}
	require.Equal(t, 1, successes)
	for err := range errors {
		if err != nil {
			require.Equal(t, "SUBSCRIPTION_DISCOUNT_EXHAUSTED", apperror.Reason(err))
		}
	}
	require.Equal(t, 100.0, winner.Amount)
	require.Equal(t, 88.0, winner.PayAmount)
	require.Equal(t, 12.0, winner.SubscriptionDiscountAmount)
	_, err = client.PaymentOrder.UpdateOneID(winner.ID).SetStatus(payment.OrderStatusCancelled).Save(ctx)
	require.NoError(t, err)
	second, err := store.CreateCheckout(ctx, draft)
	require.NoError(t, err)
	_, err = client.PaymentOrder.UpdateOneID(second.ID).SetPaidAt(time.Now()).SetStatus(payment.OrderStatusRefunded).Save(ctx)
	require.NoError(t, err)
	_, err = store.CreateCheckout(ctx, draft)
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_EXHAUSTED", apperror.Reason(err))
	observed, userUses, err := store.FindDiscountCode(ctx, code.Code, user.ID)
	require.NoError(t, err)
	require.Equal(t, 1, observed.UsedCount)
	require.Zero(t, observed.ReservedCount)
	require.Equal(t, 1, userUses)
}

// TestSubscriptionDiscountPolicyChange rejects a stale pricing draft and rolls
// back failed order insertion. An uncommitted order never consumes the only code
// use, and expiration prevents new reservations at the persistence boundary.
func TestSubscriptionDiscountPolicyChange(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	store := paymentpostgres.NewOrderStore(client)
	service := payment.NewSubscriptionDiscounts(store)
	policy := payment.SubscriptionDiscountInput{Code: "CHANGE88", PayPercent: 88, Enabled: true, MaxUses: 1}
	code, err := service.SaveDiscountCode(ctx, 0, policy)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := client.ExecContext(context.Background(), `DELETE FROM subscription_discount_codes WHERE id=$1`, code.ID)
		require.NoError(t, err)
	})
	planID := int64(7)
	draft := payment.CheckoutDraft{MaxPending: 20, TimeoutMinutes: 30, Order: payment.Order{UserID: -1, OrderType: payment.OrderTypeSubscription, PlanID: &planID, Amount: 100, PayAmount: 88, SubscriptionDiscountCode: code.Code, SubscriptionDiscountPercent: 88}}
	// Fail after PostgreSQL inserts the discounted row so rollback must remove
	// that provisional reservation, rather than relying on a nonexistent user foreign key.
	_, err = client.ExecContext(ctx, `CREATE FUNCTION subscription_discount_test_reject() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN IF NEW.subscription_discount_code='CHANGE88' THEN RAISE EXCEPTION 'fixture checkout write failure'; END IF; RETURN NEW; END $$;
	CREATE TRIGGER subscription_discount_test_reject AFTER INSERT ON payment_orders FOR EACH ROW EXECUTE FUNCTION subscription_discount_test_reject()`)
	require.NoError(t, err)
	t.Cleanup(func() {
		// Remove the fixture trigger and function even after an assertion fails,
		// keeping later payment cases independent in the shared migrated test database.
		_, err := client.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS subscription_discount_test_reject ON payment_orders; DROP FUNCTION IF EXISTS subscription_discount_test_reject()`)
		require.NoError(t, err)
	})
	_, err = store.CreateCheckout(ctx, draft)
	require.Error(t, err)
	observed, _, err := store.FindDiscountCode(ctx, code.Code, -1)
	require.NoError(t, err)
	require.Zero(t, observed.ReservedCount)
	policy.PayPercent = 90
	_, err = service.SaveDiscountCode(ctx, code.ID, policy)
	require.NoError(t, err)
	_, err = store.CreateCheckout(ctx, draft)
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_CHANGED", apperror.Reason(err))
	expired := time.Now().Add(-time.Minute)
	policy.ExpiresAt = &expired
	_, err = service.SaveDiscountCode(ctx, code.ID, policy)
	require.NoError(t, err)
	_, err = store.CreateCheckout(ctx, draft)
	require.Equal(t, "SUBSCRIPTION_DISCOUNT_INVALID", apperror.Reason(err))
}

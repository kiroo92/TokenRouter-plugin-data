//go:build integration

package payment_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dbent "github.com/TokenFlux/TokenRouter/ent"
	"github.com/TokenFlux/TokenRouter/ent/paymentorder"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	paymentpostgres "github.com/TokenFlux/TokenRouter/internal/payment/postgres"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// invoice_scenario_integration_test.go exercises invoice admission, service order
// persistence, and protected document publication against migrated PostgreSQL.
// Fixtures use completed CNY purchases without any real provider or SMTP call,
// observing rollback, ownership, duplicate claims and persisted invoice amounts.

// TestInvoiceMinimumUsesCombinedPaidCents changes one source by a cent between
// preview and checkout. The transaction rejects the stale selection without
// leaving a service order, even though its quoted fee would still be 38.
func TestInvoiceMinimumUsesCombinedPaidCents(t *testing.T) {
	ctx := t.Context()
	client := testEntClient(t)
	user, err := client.User.Create().SetEmail("invoice-minimum@example.com").SetPasswordHash("fixture").Save(ctx)
	require.NoError(t, err)
	store := paymentpostgres.NewOrderStore(client)
	first := invoiceSourceOrder(t, client, user.ID)
	second := invoiceSourceOrder(t, client, user.ID)
	// Remove the two test purchases before the shared fixture releases its user
	// so foreign keys cannot leak between test cases.
	t.Cleanup(func() {
		_, err := client.PaymentOrder.Delete().Where(paymentorder.UserIDEQ(user.ID)).Exec(context.Background())
		require.NoError(t, err)
	})
	require.NoError(t, first.Update().SetPayAmount(60).Exec(ctx))
	require.NoError(t, second.Update().SetPayAmount(40).Exec(ctx))
	ids := []int64{first.ID, second.ID}
	quote, err := store.QuoteInvoice(ctx, user.ID, ids)
	require.NoError(t, err)
	require.Equal(t, payment.InvoiceQuote{Count: 2, Amount: 100, ServiceFee: 38, Total: 138}, *quote)
	require.NoError(t, second.Update().SetPayAmount(39.99).Exec(ctx))
	_, err = store.QuoteInvoice(ctx, user.ID, ids)
	require.Equal(t, "INVOICE_BELOW_MINIMUM", apperror.Reason(err))
	_, err = store.CreateCheckout(ctx, payment.CheckoutDraft{
		Invoice:    &payment.InvoiceInput{OrderIDs: ids, TaxNumber: "91310000123456789A", Title: "Invoice fixture", Email: user.Email},
		MaxPending: 10, TimeoutMinutes: 30,
		Order: payment.Order{
			UserID: user.ID, UserEmail: user.Email, Amount: 38, PayAmount: 38,
			OrderType: payment.OrderTypeServiceFee, PaymentType: payment.TypeAlipay,
			ProviderSnapshot: map[string]any{"currency": "CNY", "display_subject": "服务费"},
		},
	})
	require.Equal(t, "INVOICE_BELOW_MINIMUM", apperror.Reason(err))
	count, err := client.PaymentOrder.Query().Where(paymentorder.UserIDEQ(user.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, count)
}

// TestInvoiceCheckoutAndDocumentOwnership creates a service checkout and issues its invoice.
// The same source purchase cannot be invoiced twice, failed duplicate admission
// rolls back its fee order, and another account cannot retrieve the issued file.
func TestInvoiceCheckoutAndDocumentOwnership(t *testing.T) {
	ctx := t.Context()
	client := testEntClient(t)
	user, err := client.User.Create().SetEmail("invoice-buyer@example.com").SetPasswordHash("fixture").Save(ctx)
	require.NoError(t, err)
	other, err := client.User.Create().SetEmail("invoice-other@example.com").SetPasswordHash("fixture").Save(ctx)
	require.NoError(t, err)
	source := invoiceSourceOrder(t, client, user.ID)
	store := paymentpostgres.NewOrderStore(client)
	assertInvoiceSourceClaim(t, store, user.ID, source.ID, false)
	service := payment.NewInvoices(store, nil)
	input := &payment.InvoiceInput{OrderIDs: []int64{source.ID}, TaxNumber: "91310000123456789A", Title: "Invoice fixture", Email: user.Email, Locale: "zh-Hans"}
	// Delete application claims before independent payment rows; user truncation
	// is registered by testEntClient and runs after this invoice-specific cleanup.
	t.Cleanup(func() {
		cleanup := context.Background()
		_, err := client.ExecContext(cleanup, "DELETE FROM invoice_requests WHERE user_id=$1", user.ID)
		require.NoError(t, err)
		_, err = client.PaymentOrder.Delete().Where(paymentorder.UserIDEQ(user.ID)).Exec(cleanup)
		require.NoError(t, err)
	})
	quote, err := service.QuoteInvoice(ctx, user.ID, input.OrderIDs)
	require.NoError(t, err)
	require.Equal(t, 152.0, quote.Amount)
	require.Equal(t, 38.0, quote.ServiceFee)
	require.Equal(t, 190.0, quote.Total)
	_, err = service.QuoteInvoice(ctx, other.ID, input.OrderIDs)
	require.Error(t, err)
	draft := payment.CheckoutDraft{Invoice: input, MaxPending: 10, TimeoutMinutes: 30, Order: payment.Order{
		UserID: user.ID, UserEmail: user.Email, Amount: 38, PayAmount: 38,
		OrderType: payment.OrderTypeServiceFee, PaymentType: payment.TypeAlipay,
		ProviderSnapshot: map[string]any{"currency": "CNY", "display_subject": "服务费"},
	}}
	fee, err := store.CreateCheckout(ctx, draft)
	require.NoError(t, err)
	assertInvoiceSourceClaim(t, store, user.ID, source.ID, true)
	_, err = store.CreateCheckout(ctx, draft)
	require.Error(t, err)
	count, err := client.PaymentOrder.Query().Where(paymentorder.UserIDEQ(user.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	_, err = client.PaymentOrder.UpdateOneID(fee.ID).SetPaidAt(time.Now()).SetStatus(payment.OrderStatusPaid).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, store.ConfirmInvoicePayment(ctx, fee.ID))
	require.NoError(t, store.ConfirmInvoicePayment(ctx, fee.ID))
	_, err = client.PaymentOrder.UpdateOneID(fee.ID).SetStatus(payment.OrderStatusCompleted).Save(ctx)
	require.NoError(t, err)
	records, total, err := store.ListInvoices(ctx, user.ID, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, records, 1)
	require.Equal(t, "pending", records[0].Status)
	assertInvoiceSourceClaim(t, store, user.ID, source.ID, true)
	file := payment.InvoiceFile{Name: "invoice.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7\nfixture")}
	issued, err := store.IssueInvoice(ctx, records[0].ID, file)
	require.NoError(t, err)
	require.Equal(t, "issued", issued.Status)
	assertInvoiceSourceClaim(t, store, user.ID, source.ID, true)
	require.Equal(t, 190.0, issued.Total)
	_, err = store.IssueInvoice(ctx, issued.ID, file)
	require.Error(t, err)
	_, err = store.InvoiceFile(ctx, issued.ID, other.ID)
	require.Error(t, err)
	download, err := store.InvoiceFile(ctx, issued.ID, user.ID)
	require.NoError(t, err)
	require.Equal(t, file.Data, download.Data)
	_, err = store.ClaimInvoiceEmail(ctx, issued.ID)
	require.NoError(t, err)
	_, err = store.ClaimInvoiceEmail(ctx, issued.ID)
	require.Error(t, err)
	require.NoError(t, store.FinishInvoiceEmail(ctx, issued.ID, "failed"))
	_, err = store.ClaimInvoiceEmail(ctx, issued.ID)
	require.NoError(t, err)
	require.NoError(t, store.FinishInvoiceEmail(ctx, issued.ID, "sent"))
	_, err = store.ClaimInvoiceEmail(ctx, issued.ID)
	require.Error(t, err)

	// Closed unpaid service checkouts retain history without blocking replacement.
	// If both old and replacement payments arrive, only the first admission may
	// become pending; the other remains visible for administrator payment review.
	secondSource := invoiceSourceOrder(t, client, user.ID)
	input.OrderIDs = []int64{secondSource.ID}
	closedFee, err := store.CreateCheckout(ctx, draft)
	require.NoError(t, err)
	for _, status := range []string{payment.OrderStatusCancelled, payment.OrderStatusExpired, payment.OrderStatusFailed} {
		_, err = client.PaymentOrder.UpdateOneID(closedFee.ID).SetStatus(status).Save(ctx)
		require.NoError(t, err)
		assertInvoiceSourceClaim(t, store, user.ID, secondSource.ID, false)
		_, err = service.QuoteInvoice(ctx, user.ID, input.OrderIDs)
		require.NoError(t, err)
	}
	_, err = client.PaymentOrder.UpdateOneID(closedFee.ID).SetPaidAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	assertInvoiceSourceClaim(t, store, user.ID, secondSource.ID, true)
	_, err = client.PaymentOrder.UpdateOneID(closedFee.ID).ClearPaidAt().Save(ctx)
	require.NoError(t, err)
	replacement, err := store.CreateCheckout(ctx, draft)
	require.NoError(t, err)
	assertInvoiceSourceClaim(t, store, user.ID, secondSource.ID, true)
	for _, feeID := range []int64{replacement.ID, closedFee.ID} {
		_, err := client.PaymentOrder.UpdateOneID(feeID).SetPaidAt(time.Now()).SetStatus(payment.OrderStatusPaid).Save(ctx)
		require.NoError(t, err)
		require.NoError(t, store.ConfirmInvoicePayment(ctx, feeID))
	}
	records, _, err = store.ListInvoices(ctx, user.ID, 1, 20)
	require.NoError(t, err)
	states := map[int64]string{}
	for _, record := range records {
		states[record.FeeOrderID] = record.Status
	}
	require.Equal(t, "pending", states[replacement.ID])
	require.Equal(t, "needs_review", states[closedFee.ID])

	// Invoice selection filters before counting and paging. Unsupported purchases
	// cannot create empty pages, and tied eligible timestamps retain ID ordering.
	invalid := map[string]func(*dbent.PaymentOrderUpdateOne){
		"unpaid":           func(update *dbent.PaymentOrderUpdateOne) { update.ClearPaidAt() },
		"refund":           func(update *dbent.PaymentOrderUpdateOne) { update.SetRefundAmount(1) },
		"refund_requested": func(update *dbent.PaymentOrderUpdateOne) { update.SetRefundRequestedAt(time.Now()) },
		"foreign": func(update *dbent.PaymentOrderUpdateOne) {
			update.SetProviderSnapshot(map[string]any{"currency": "\tusd\n"})
		},
		"incomplete":  func(update *dbent.PaymentOrderUpdateOne) { update.SetStatus(payment.OrderStatusPending) },
		"service_fee": func(update *dbent.PaymentOrderUpdateOne) { update.SetOrderType(payment.OrderTypeServiceFee) },
		"zero":        func(update *dbent.PaymentOrderUpdateOne) { update.SetPayAmount(0) },
		"too_large":   func(update *dbent.PaymentOrderUpdateOne) { update.SetPayAmount(1e12) },
	}
	for _, mutate := range invalid {
		row := invoiceSourceOrder(t, client, user.ID)
		update := client.PaymentOrder.UpdateOne(row)
		mutate(update)
		_, err := update.Save(ctx)
		require.NoError(t, err)
	}
	foreignOwnerSource := invoiceSourceOrder(t, client, other.ID)
	t.Cleanup(func() {
		_, err := client.PaymentOrder.Delete().Where(paymentorder.IDEQ(foreignOwnerSource.ID)).Exec(context.Background())
		require.NoError(t, err)
	})
	var eligibleIDs []int64
	tiedTime := time.Now().Add(time.Hour)
	for _, snapshot := range []map[string]any{{"currency": " cny "}, {}, {"currency": 123}} {
		row := invoiceSourceOrder(t, client, user.ID, tiedTime)
		_, err := client.PaymentOrder.UpdateOne(row).SetProviderSnapshot(snapshot).Save(ctx)
		require.NoError(t, err)
		eligibleIDs = append(eligibleIDs, row.ID)
	}
	for page := 1; page <= len(eligibleIDs); page++ {
		rows, count, err := store.GetUserOrders(ctx, user.ID, payment.OrderListParams{InvoiceEligible: true, Page: page, PageSize: 1})
		require.NoError(t, err)
		require.Equal(t, 3, count)
		require.Len(t, rows, 1)
		require.Equal(t, eligibleIDs[len(eligibleIDs)-page], rows[0].ID)
		_, err = service.QuoteInvoice(ctx, user.ID, []int64{rows[0].ID})
		require.NoError(t, err)
	}
}

// assertInvoiceSourceClaim reads a buyer page and checks the source's observed
// claim. Filtering to completed purchases leaves fee orders out while exercising
// the same projection used to disable invoice checkboxes in the buyer interface.
func assertInvoiceSourceClaim(t *testing.T, store *paymentpostgres.OrderStore, userID, sourceID int64, claimed bool) {
	t.Helper()
	orders, _, err := store.GetUserOrders(t.Context(), userID, payment.OrderListParams{Status: payment.OrderStatusCompleted})
	require.NoError(t, err)
	for _, order := range orders {
		if order.ID == sourceID {
			require.Equal(t, claimed, order.InvoiceClaimed)
			eligible, count, err := store.GetUserOrders(t.Context(), userID, payment.OrderListParams{InvoiceEligible: true})
			require.NoError(t, err)
			require.Equal(t, len(eligible), count)
			found := false
			for _, candidate := range eligible {
				if candidate.ID == sourceID {
					found = true
				}
			}
			require.Equal(t, !claimed, found)
			return
		}
	}
	t.Fatalf("source order %d missing from buyer page", sourceID)
}

// invoiceSourceOrder saves a completed CNY purchase for the supplied fixture buyer.
// An optional creation time reproduces timestamp ties during eligible-order paging;
// ordinary fixtures use the database writer's current-time default.
func invoiceSourceOrder(t *testing.T, client *dbent.Client, userID int64, createdAt ...time.Time) *dbent.PaymentOrder {
	t.Helper()
	create := client.PaymentOrder.Create().SetUserID(userID).
		SetUserEmail("invoice-buyer@example.com").SetUserName("Invoice buyer").
		SetAmount(1520).SetPayAmount(152).SetFeeRate(0).
		SetOutTradeNo(payment.GenerateOutTradeNo()).SetRechargeCode("INVOICE-SOURCE").
		SetOrderType(payment.OrderTypeBalance).SetPaymentType(payment.TypeAlipay).
		SetPaymentTradeNo("invoice-source-trade").SetClientIP("127.0.0.1").SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "CNY"}).
		SetStatus(payment.OrderStatusCompleted).SetPaidAt(time.Now()).SetExpiresAt(time.Now())
	if len(createdAt) > 0 {
		create.SetCreatedAt(createdAt[0])
	}
	order, err := create.Save(t.Context())
	require.NoError(t, err)
	return order
}

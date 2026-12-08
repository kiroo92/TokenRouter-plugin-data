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
)

// invoice_scenario_integration_test.go exercises invoice admission, service order
// persistence, and protected document publication against migrated PostgreSQL.
// Fixtures use completed CNY purchases without any real provider or SMTP call,
// observing rollback, ownership, duplicate claims and persisted invoice amounts.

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
			return
		}
	}
	t.Fatalf("source order %d missing from buyer page", sourceID)
}

// invoiceSourceOrder saves a completed CNY purchase for the supplied fixture buyer.
func invoiceSourceOrder(t *testing.T, client *dbent.Client, userID int64) *dbent.PaymentOrder {
	t.Helper()
	order, err := client.PaymentOrder.Create().SetUserID(userID).
		SetUserEmail("invoice-buyer@example.com").SetUserName("Invoice buyer").
		SetAmount(1520).SetPayAmount(152).SetFeeRate(0).
		SetOutTradeNo(payment.GenerateOutTradeNo()).SetRechargeCode("INVOICE-SOURCE").
		SetOrderType(payment.OrderTypeBalance).SetPaymentType(payment.TypeAlipay).
		SetPaymentTradeNo("invoice-source-trade").SetClientIP("127.0.0.1").SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "CNY"}).
		SetStatus(payment.OrderStatusCompleted).SetPaidAt(time.Now()).SetExpiresAt(time.Now()).Save(t.Context())
	require.NoError(t, err)
	return order
}

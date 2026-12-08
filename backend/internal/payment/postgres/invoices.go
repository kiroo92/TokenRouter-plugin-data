package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	dbent "github.com/TokenFlux/TokenRouter/ent"
	"github.com/TokenFlux/TokenRouter/ent/paymentorder"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// invoices.go persists invoice applications, selected-order claims, and private
// invoice documents. Checkout locks selected source orders in numeric order and
// stores the application alongside its fee order. Source locks and active-claim
// checks prevent another live application for the same purchase. Unpaid closed
// service orders retain history without blocking a replacement application.
//
// Issuance locks the application and rechecks source purchases before storing its
// document. Files remain in PostgreSQL and are read only through authenticated
// scope checks. Email delivery follows publication through a conditional durable
// claim; SMTP execution stays outside transactions, and failed delivery never
// rolls back a published document. These tables are owned by SQL migrations,
// while ordinary payment rows continue through the generated Ent client.

const (
	// invoiceColumns describes one consistent application projection; provider order
	// state is joined at read time instead of copied into invoice history.
	invoiceColumns = `i.id,i.user_id,i.fee_order_id,i.order_ids,i.amount,i.service_fee,i.total,
 i.tax_number,i.title,i.email,i.remark,i.locale,
 CASE WHEN i.status='awaiting_payment' AND o.paid_at IS NULL AND o.status IN ('CANCELLED','EXPIRED','FAILED')
 THEN 'cancelled' ELSE i.status END,i.filename,i.email_status,i.email_attempts,
 i.created_at,i.issued_at,o.status`
	invoiceClaimTables = ` FROM invoice_request_orders c JOIN invoice_requests i ON i.id=c.request_id
 JOIN payment_orders o ON o.id=i.fee_order_id `
	invoiceActiveClaim = `(i.status IN ('pending','issued') OR (i.status='awaiting_payment'
 AND (o.paid_at IS NOT NULL OR o.status NOT IN ('CANCELLED','EXPIRED','FAILED'))))`
)

// populateInvoiceClaims marks active invoice sources in an already scoped buyer
// page using one batch query. Empty pages require no read. Its observation uses
// the same claim predicate as checkout, including paid but unfulfilled fees and
// excluding unpaid closed fees; checkout still rechecks availability under locks.
func (s *OrderStore) populateInvoiceClaims(ctx context.Context, orders []*payment.Order) error {
	if len(orders) == 0 {
		return nil
	}
	args := make([]any, len(orders))
	marks := make([]string, len(orders))
	for index, order := range orders {
		args[index] = order.ID
		marks[index] = fmt.Sprintf("$%d", index+1)
	}
	rows, err := s.client.QueryContext(ctx, "SELECT DISTINCT c.order_id"+invoiceClaimTables+
		"WHERE c.order_id IN ("+strings.Join(marks, ",")+") AND "+invoiceActiveClaim, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	claimed := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		claimed[id] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, order := range orders {
		order.InvoiceClaimed = claimed[order.ID]
	}
	return nil
}

// QuoteInvoice checks source eligibility without locking or reserving purchases.
// The application checkout repeats this calculation while holding source row
// locks; this preview cannot promise availability after another request commits.
func (s *OrderStore) QuoteInvoice(ctx context.Context, userID int64, ids []int64) (*payment.InvoiceQuote, error) {
	return quoteInvoiceOrders(ctx, s.client, userID, ids, false)
}

// quoteInvoiceOrders totals completed CNY purchases with no refund or invoice claim.
// Transactional callers select lock=true and retain the ordered source locks
// until application creation or issuance finishes. Unsupported orders fail the
// whole selection instead of silently charging for a partial set of purchases.
// CNY source payments are summed as integer cents before fee calculation, and
// claims associated only with unpaid closed payments do not prevent replacement.
// A confirmed payment remains an active claim even when later fulfillment fails.
func quoteInvoiceOrders(ctx context.Context, client *dbent.Client, userID int64, ids []int64, lock bool) (*payment.InvoiceQuote, error) {
	query := client.PaymentOrder.Query().Where(paymentorder.UserIDEQ(userID), paymentorder.IDIn(ids...)).Order(dbent.Asc(paymentorder.FieldID))
	if lock {
		query.ForUpdate()
	}
	orders, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	if len(orders) != len(ids) || len(ids) == 0 {
		return nil, apperror.BadRequest("INVOICE_ORDERS", "one or more invoice orders are unavailable")
	}
	var amountCents int64
	for _, order := range orders {
		if order.Status != payment.OrderStatusCompleted || order.PaidAt == nil || order.RefundAmount != 0 || order.RefundRequestedAt != nil ||
			(order.OrderType != payment.OrderTypeBalance && order.OrderType != payment.OrderTypeSubscription) ||
			payment.PaymentOrderCurrency(OrderFromEntity(order)) != "CNY" || !payment.IsValidProviderAmount(order.PayAmount) || order.PayAmount >= 1e12 {
			return nil, apperror.BadRequest("INVOICE_INELIGIBLE", "invoices require completed CNY purchases without refunds")
		}
		// Persisted CNY payments have two decimals; integer cents keep the source
		// sum independent of floating addition before applying the invoice fee tier.
		amountCents += int64(math.Round(order.PayAmount * 100))
	}
	args := make([]any, len(ids))
	marks := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		marks[i] = fmt.Sprintf("$%d", i+1)
	}
	rows, err := client.QueryContext(ctx, "SELECT COUNT(*)"+invoiceClaimTables+"WHERE c.order_id IN ("+strings.Join(marks, ",")+") AND "+invoiceActiveClaim, args...)
	if err != nil {
		return nil, err
	}
	// Finish the claim observation before inserts on the same transaction connection;
	// the source row locks still serialize competing application admission until commit.
	defer func() { _ = rows.Close() }()
	var count int
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("invoice claim count unavailable")
	}
	if err := rows.Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, apperror.Conflict("INVOICE_DUPLICATE", "an order already belongs to an invoice application")
	}
	// Restore CNY units after summing exact cents.
	principal := float64(amountCents) / 100
	fee, err := payment.InvoiceServiceFee(principal)
	if err != nil {
		return nil, err
	}
	// The fee is rounded by payment.InvoiceServiceFee before adding its cents.
	return &payment.InvoiceQuote{Count: len(ids), Amount: principal, ServiceFee: fee, Total: float64(amountCents+int64(math.Round(fee*100))) / 100}, rows.Err()
}

// saveInvoiceRequest admits a checkout application under the source order locks.
// The caller owns the fee-order transaction and commits all selected-order
// claims together. A changed fee rejects the draft before provider initiation,
// and any later checkout failure leaves no partially committed application.
// Unpaid closed applications retain their historical source links; admission
// checks only active claims while the source locks prevent competing live
// applications from both passing that check and committing separate charges.
func saveInvoiceRequest(ctx context.Context, tx *dbent.Tx, order *dbent.PaymentOrder, input *payment.InvoiceInput) error {
	if input == nil || order.OrderType != payment.OrderTypeServiceFee {
		return nil
	}
	quote, err := quoteInvoiceOrders(ctx, tx.Client(), order.UserID, input.OrderIDs, true)
	if err != nil {
		return err
	}
	if quote.ServiceFee != order.PayAmount || quote.ServiceFee != order.Amount {
		return apperror.Conflict("INVOICE_CHANGED", "invoice totals changed; request a new quote")
	}
	ids, err := json.Marshal(input.OrderIDs)
	if err != nil {
		return err
	}
	rows, err := tx.Client().QueryContext(ctx, `INSERT INTO invoice_requests
 (user_id,fee_order_id,order_ids,amount,service_fee,total,tax_number,title,email,remark,locale)
 VALUES ($1,$2,$3::jsonb,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
		order.UserID, order.ID, string(ids), quote.Amount, quote.ServiceFee, quote.Total,
		input.TaxNumber, input.Title, input.Email, input.Remark, input.Locale)
	if err != nil {
		return err
	}
	var id int64
	if !rows.Next() {
		_ = rows.Close()
		return fmt.Errorf("invoice creation returned no identifier")
	}
	err = rows.Scan(&id)
	closeErr := rows.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	// Keep claims in the fee-order transaction so no provider can charge before
	// its entire source selection is protected against another invoice application.
	for _, sourceID := range input.OrderIDs {
		if _, err := tx.Client().ExecContext(ctx, "INSERT INTO invoice_request_orders (order_id,request_id) VALUES ($1,$2)", sourceID, id); err != nil {
			return err
		}
	}
	return nil
}

// scanInvoice copies one joined application row into an independently owned record.
func scanInvoice(rows *sql.Rows) (*payment.Invoice, error) {
	var value payment.Invoice
	var ids []byte
	err := rows.Scan(&value.ID, &value.UserID, &value.FeeOrderID, &ids, &value.Amount, &value.ServiceFee, &value.Total,
		&value.TaxNumber, &value.Title, &value.Email, &value.Remark, &value.Locale, &value.Status,
		&value.Filename, &value.EmailStatus, &value.EmailAttempts, &value.CreatedAt, &value.IssuedAt, &value.PaymentStatus)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(ids, &value.OrderIDs); err != nil {
		return nil, err
	}
	value.Count = len(value.OrderIDs)
	return &value, nil
}

// readInvoice retrieves one record using the supplied transaction or base client.
// A lock suffix is used only inside issuance transactions; a missing identifier
// returns a classified error before administrators can publish or send a document.
func readInvoice(ctx context.Context, client *dbent.Client, id int64, lock bool) (*payment.Invoice, error) {
	query := "SELECT " + invoiceColumns + " FROM invoice_requests i JOIN payment_orders o ON o.id=i.fee_order_id WHERE i.id=$1"
	if lock {
		query += " FOR UPDATE OF i"
	}
	rows, err := client.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	// Release the cursor before issuing another statement on a transaction connection;
	// locks requested by this query remain held by its transaction owner.
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, apperror.NotFound("INVOICE_NOT_FOUND", "invoice application not found")
	}
	return scanInvoice(rows)
}

// ListInvoices returns a stable newest-first page and its scoped total count.
// User zero is reserved for authenticated administrator calls. Page sizes are
// capped here so direct service callers cannot request all stored document metadata.
func (s *OrderStore) ListInvoices(ctx context.Context, userID int64, page, size int) ([]payment.Invoice, int, error) {
	page = max(1, page)
	size = min(100, max(1, size))
	counts, err := s.client.QueryContext(ctx, "SELECT COUNT(*) FROM invoice_requests WHERE $1::bigint=0 OR user_id=$1", userID)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if !counts.Next() {
		_ = counts.Close()
		return nil, 0, fmt.Errorf("invoice count unavailable")
	}
	err = counts.Scan(&total)
	closeErr := counts.Close()
	if err != nil {
		return nil, 0, err
	}
	if closeErr != nil {
		return nil, 0, closeErr
	}
	rows, err := s.client.QueryContext(ctx, "SELECT "+invoiceColumns+` FROM invoice_requests i
 JOIN payment_orders o ON o.id=i.fee_order_id WHERE $1::bigint=0 OR i.user_id=$1
 ORDER BY i.id DESC LIMIT $2 OFFSET $3`, userID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	// Copy metadata before releasing the cursor; file bytes are fetched separately
	// only when an authenticated applicant or administrator explicitly downloads them.
	defer func() { _ = rows.Close() }()
	values := []payment.Invoice{}
	for rows.Next() {
		value, err := scanInvoice(rows)
		if err != nil {
			return nil, 0, err
		}
		values = append(values, *value)
	}
	return values, total, rows.Err()
}

// ConfirmInvoicePayment admits a confirmed service payment under source order locks.
// Repeated fulfillment preserves an already pending or issued application. A late
// payment can follow cancellation and replacement, so admission checks that no
// other application already owns invoice issuance for any selected purchase.
// Conflicting payments or refunded source purchases enter needs_review instead
// of creating another invoice or granting wallet credit; the paid order can
// finish normally while administrators retain its amount and review record.
func (s *OrderStore) ConfirmInvoicePayment(ctx context.Context, orderID int64) error {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return err
	}
	// Keep source admission and its queue transition atomic; rollback releases all
	// locks when a missing application or payment prevents this confirmation from proceeding.
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.Client().QueryContext(ctx, "SELECT id FROM invoice_requests WHERE fee_order_id=$1", orderID)
	if err != nil {
		return err
	}
	if !rows.Next() {
		_ = rows.Close()
		return apperror.Conflict("INVOICE_STATUS", "paid service order has no invoice application")
	}
	var id int64
	err = rows.Scan(&id)
	closeErr := rows.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	value, err := readInvoice(ctx, tx.Client(), id, true)
	if err != nil {
		return err
	}
	feeOrder, err := tx.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return err
	}
	if feeOrder.PaidAt == nil {
		return apperror.Conflict("INVOICE_STATUS", "invoice service payment is unconfirmed")
	}
	if value.Status == "pending" || value.Status == "issued" || value.Status == "needs_review" {
		return nil
	}
	orders, err := tx.PaymentOrder.Query().Where(paymentorder.IDIn(value.OrderIDs...)).Order(dbent.Asc(paymentorder.FieldID)).ForUpdate().All(ctx)
	if err != nil {
		return err
	}
	state := "pending"
	for _, order := range orders {
		if order.Status != payment.OrderStatusCompleted || order.RefundAmount != 0 || order.RefundRequestedAt != nil {
			state = "needs_review"
		}
	}
	claims, err := tx.Client().QueryContext(ctx, `SELECT COUNT(*) FROM invoice_request_orders own
 JOIN invoice_request_orders other ON other.order_id=own.order_id AND other.request_id<>own.request_id
 JOIN invoice_requests i ON i.id=other.request_id
 WHERE own.request_id=$1 AND i.status IN ('pending','issued')`, id)
	if err != nil {
		return err
	}
	var count int
	if !claims.Next() {
		_ = claims.Close()
		return fmt.Errorf("invoice issuance claim count unavailable")
	}
	err = claims.Scan(&count)
	closeErr = claims.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if count > 0 {
		state = "needs_review"
	}
	// Serialize paid applications by their source rows before publishing either
	// issuance admission or manual review, so late payments cannot create two invoices.
	if _, err := tx.Client().ExecContext(ctx, "UPDATE invoice_requests SET status=$2 WHERE id=$1", id, state); err != nil {
		return err
	}
	return tx.Commit()
}

// IssueInvoice publishes one paid application's bounded document in a transaction.
// Source rows are rechecked under locks before publication, so concurrent refunds
// cannot be overlooked during this operation. Failed admission rolls back without
// replacing another administrator's previously issued document or billing metadata.
// The service payment must already be completed, and successful publication
// stores the file and issued timestamp together. Notification happens only after
// commit, preserving this document if the later SMTP operation cannot finish.
func (s *OrderStore) IssueInvoice(ctx context.Context, id int64, file payment.InvoiceFile) (*payment.Invoice, error) {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	// Roll back every incomplete publication; committing below retains the uploaded
	// document before the application layer performs any potentially failing SMTP call.
	defer func() { _ = tx.Rollback() }()
	value, err := readInvoice(ctx, tx.Client(), id, true)
	if err != nil {
		return nil, err
	}
	if value.Status != "pending" || value.PaymentStatus != payment.OrderStatusCompleted {
		return nil, apperror.Conflict("INVOICE_STATUS", "invoice requires a completed service payment and pending issuance")
	}
	orders, err := tx.PaymentOrder.Query().Where(paymentorder.IDIn(value.OrderIDs...)).Order(dbent.Asc(paymentorder.FieldID)).ForUpdate().All(ctx)
	if err != nil {
		return nil, err
	}
	for _, order := range orders {
		if order.Status != payment.OrderStatusCompleted || order.RefundAmount != 0 || order.RefundRequestedAt != nil {
			return nil, apperror.Conflict("INVOICE_INELIGIBLE", "an invoice source order has entered a refund workflow")
		}
	}
	_, err = tx.Client().ExecContext(ctx, `UPDATE invoice_requests
 SET status='issued',filename=$2,content_type=$3,file_data=$4,issued_at=NOW() WHERE id=$1`, id, file.Name, file.ContentType, file.Data)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return readInvoice(ctx, s.client, id, false)
}

// InvoiceFile reads an issued document after applying the applicant ownership filter.
// The administrator scope uses zero, while nonzero identities can only access
// their own application. No unprotected file path or public object URL is returned.
func (s *OrderStore) InvoiceFile(ctx context.Context, id, userID int64) (*payment.InvoiceFile, error) {
	rows, err := s.client.QueryContext(ctx, `SELECT filename,content_type,file_data FROM invoice_requests
 WHERE id=$1 AND status='issued' AND ($2::bigint=0 OR user_id=$2)`, id, userID)
	if err != nil {
		return nil, err
	}
	// Keep document bytes private to this scoped request and release the database
	// cursor before the HTTP adapter begins writing the authenticated file response.
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, apperror.NotFound("INVOICE_NOT_FOUND", "invoice document not found")
	}
	var file payment.InvoiceFile
	if err := rows.Scan(&file.Name, &file.ContentType, &file.Data); err != nil {
		return nil, err
	}
	return &file, rows.Err()
}

// ClaimInvoiceEmail serializes explicit first sends and retries after known failure.
// A sending marker is left intact after interruption; administrators must inspect
// uncertain SMTP acceptance instead of causing another automatic delivery attempt.
// The conditional update rejects successful and concurrent sends before SMTP
// starts, and increments the recorded attempt count only for an admitted caller.
// Reading metadata after that claim can fail; in that case sending remains
// durable and a retry is not silently admitted as another transport operation.
func (s *OrderStore) ClaimInvoiceEmail(ctx context.Context, id int64) (*payment.Invoice, error) {
	result, err := s.client.ExecContext(ctx, `UPDATE invoice_requests SET email_status='sending',email_attempts=email_attempts+1
 WHERE id=$1 AND status='issued' AND email_status IN ('pending','failed')`, id)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, apperror.Conflict("INVOICE_EMAIL_STATUS", "invoice email is already sent or being delivered")
	}
	return readInvoice(ctx, s.client, id, false)
}

// FinishInvoiceEmail records the admitted attempt's result without changing issuance.
// Supply sent or failed after an admitted SMTP attempt; only a sending record
// changes, so this operation cannot reset an already successful delivery.
func (s *OrderStore) FinishInvoiceEmail(ctx context.Context, id int64, state string) error {
	_, err := s.client.ExecContext(ctx, "UPDATE invoice_requests SET email_status=$2 WHERE id=$1 AND email_status='sending'", id, state)
	return err
}

// guardInvoiceRefund blocks refund admission for claimed source purchases in PostgreSQL.
// Call it after locking the source order so invoice checkout and refund admission
// cannot both succeed from the same completed observation. SQLite fixtures do not
// own the migration-managed invoice tables and retain their existing refund behavior.
func guardInvoiceRefund(ctx context.Context, client *dbent.Client, id int64) error {
	if PaymentAuditDialect(client) != "postgres" {
		return nil
	}
	rows, err := client.QueryContext(ctx, "SELECT COUNT(*)"+invoiceClaimTables+"WHERE c.order_id=$1 AND "+invoiceActiveClaim, id)
	if err != nil {
		return err
	}
	// Release the claim cursor while retaining the enclosing refund transaction's
	// source-order lock, which prevents a competing invoice application from being admitted.
	defer func() { _ = rows.Close() }()
	var count int
	if !rows.Next() {
		return fmt.Errorf("invoice refund protection query returned no count")
	}
	if err := rows.Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return apperror.Conflict("INVOICE_REFUND_LOCKED", "order belongs to an invoice application; review the invoice before refunding")
	}
	return rows.Err()
}

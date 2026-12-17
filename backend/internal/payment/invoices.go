package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
	"github.com/TokenFlux/TokenRouter/internal/pkg/locale"
)

// invoices.go coordinates manual invoice applications and their separate service
// payments. The selected completed CNY orders supply the invoice principal;
// server-calculated service fees increase the final invoice total. Checkout
// persists the application and its service order in the same transaction, so an
// external payment always has a durable application to fulfill.
//
// Service orders grant no balance, subscriptions, or affiliate rebates. Issuance
// publishes an administrator-uploaded document before attempting notification,
// keeping an issued invoice downloadable even if SMTP fails. Persistent email
// claims serialize administrator sends, and failed attempts require an explicit
// retry instead of automatic delivery after an uncertain SMTP result.

const (
	// Invoice limits bound selection and stored document sizes before database
	// writes; service orders use a distinct category throughout checkout and fulfillment.
	OrderTypeServiceFee = "service_fee"
	InvoiceMaxOrders    = 200
	InvoiceMinAmount    = 100 // Minimum source principal in CNY before service fees.
	InvoiceMaxFileBytes = 10 << 20
)

// invoiceTaxNumber accepts the uppercase alphanumeric taxpayer identity supplied
// by an applicant, without interpreting a national tax registry or company name.
var invoiceTaxNumber = regexp.MustCompile(`^[A-Z0-9]{15,20}$`)

// InvoiceInput supplies buyer-owned order identities and the requested billing identity.
type InvoiceInput struct {
	OrderIDs  []int64 `json:"order_ids"`  // selected source payment identifiers
	TaxNumber string  `json:"tax_number"` // applicant taxpayer identification number
	Title     string  `json:"title"`      // company invoice display name
	Email     string  `json:"email"`      // invoice notification destination address
	Remark    string  `json:"remark"`     // optional manual issuance instructions
	Locale    string  `json:"-"`          // authenticated request display language
}

// InvoiceQuote contains CNY amounts calculated from eligible stored source orders.
type InvoiceQuote struct {
	Count      int     `json:"count"`       // selected eligible order count
	Amount     float64 `json:"amount"`      // source payments in CNY
	ServiceFee float64 `json:"service_fee"` // invoiced service charge in CNY
	Total      float64 `json:"total"`       // final invoice amount in CNY
}

// Invoice records an application independently of its payment provider and document bytes.
type Invoice struct {
	InvoiceQuote             // Stored CNY pricing snapshot.
	InvoiceInput             // Saved applicant and source details.
	ID            int64      `json:"id"`             // persisted invoice application identity
	UserID        int64      `json:"user_id"`        // owning authenticated buyer identity
	FeeOrderID    int64      `json:"fee_order_id"`   // dedicated service payment identifier
	PaymentStatus string     `json:"payment_status"` // observed service order lifecycle state
	Status        string     `json:"status"`         // invoice processing or review state
	Filename      string     `json:"filename"`       // administrator uploaded document name
	EmailStatus   string     `json:"email_status"`   // pending, sending, sent, or failed
	EmailAttempts int        `json:"email_attempts"` // explicit notification attempt count
	CreatedAt     time.Time  `json:"created_at"`     // application persistence timestamp
	IssuedAt      *time.Time `json:"issued_at"`      // absent until document publication
}

// InvoiceFile carries validated document bytes for protected upload and download.
type InvoiceFile struct {
	Name        string // safe download filename
	ContentType string // validated document media type
	Data        []byte // bounded PDF or image contents
}

// InvoiceStore owns admission, document publication, and durable notification claims.
type InvoiceStore interface {
	// QuoteInvoice verifies ownership and eligibility without reserving the selected
	// orders. Checkout repeats admission under transaction locks before charging a buyer.
	QuoteInvoice(context.Context, int64, []int64) (*InvoiceQuote, error)
	// ListInvoices returns a bounded page with total count for one buyer. User
	// zero selects administrator scope; callers enforce authentication before using that scope.
	ListInvoices(context.Context, int64, int, int) ([]Invoice, int, error)
	// IssueInvoice atomically publishes a validated document for a paid application.
	// Source refunds or concurrent issuance reject the operation without replacing an existing file.
	IssueInvoice(context.Context, int64, InvoiceFile) (*Invoice, error)
	// InvoiceFile returns an issued document only within the supplied buyer scope.
	// User zero selects administrator scope and must never originate from untrusted input.
	InvoiceFile(context.Context, int64, int64) (*InvoiceFile, error)
	// ConfirmInvoicePayment changes the application to pending after a confirmed
	// service payment. Repeated confirmations retain pending or issued application state.
	ConfirmInvoicePayment(context.Context, int64) error
	// ClaimInvoiceEmail atomically admits one explicit notification attempt for an
	// issued document. Concurrent or already successful attempts return a conflict error.
	ClaimInvoiceEmail(context.Context, int64) (*Invoice, error)
	// FinishInvoiceEmail stores the outcome after the admitted SMTP attempt.
	// Failure never removes the already published document or changes its billing total.
	FinishInvoiceEmail(context.Context, int64, string) error
}

// Invoices combines invoice persistence with an application-supplied notification sender.
type Invoices struct {
	store  InvoiceStore                         // invoice transaction and document storage
	notify func(context.Context, Invoice) error // issued document notification callback
}

// NewInvoices retains storage and the sender used after document publication.
// The sender must be configured before administrators issue invoices; failures
// remain visible in email_status while the protected document stays downloadable.
func NewInvoices(store InvoiceStore, notify func(context.Context, Invoice) error) *Invoices {
	return &Invoices{store: store, notify: notify}
}

// InvoiceServiceFee validates the combined source principal and prices its CNY
// service charge. The minimum excludes the fee itself. Percentage tiers apply
// to the whole principal and round half up to two decimals.
func InvoiceServiceFee(amount float64) (float64, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || amount >= 1e12 {
		return 0, apperror.BadRequest("INVOICE_AMOUNT", "invoice amount must be positive and below one trillion")
	}
	switch {
	// Multiple smaller purchases can jointly satisfy this threshold.
	case amount < InvoiceMinAmount:
		return 0, apperror.BadRequest("INVOICE_BELOW_MINIMUM", "select at least CNY 100 in paid orders before service fees")
	case amount < 500:
		return 38, nil
	case amount < 1000:
		return 55, nil
	case amount < 5000:
		return decimal.NewFromFloat(amount).Mul(decimal.NewFromFloat(0.1)).Round(2).InexactFloat64(), nil
	default:
		return decimal.NewFromFloat(amount).Mul(decimal.NewFromFloat(0.06)).Round(2).InexactFloat64(), nil
	}
}

// parseInvoiceAllowedUserIDs reads the administrator's saved membership list.
// Missing or invalid storage grants nobody access under an active restriction;
// the switch remains independent so malformed data cannot reopen invoicing.
func parseInvoiceAllowedUserIDs(raw string) []int64 {
	var ids []int64
	// Discard partial JSON results: a decoding error can leave some valid IDs
	// in the destination even when the complete setting could not be read.
	if raw == "" || json.Unmarshal([]byte(raw), &ids) != nil {
		return []int64{}
	}
	users, err := normalizeInvoiceAllowedUserIDs(ids)
	if err != nil {
		// Reject the entire invalid setting just as an administrator write would,
		// without blocking unrelated checkout configuration reads.
		return []int64{}
	}
	return users
}

// normalizeInvoiceAllowedUserIDs preserves the first occurrence of each buyer ID.
// Reject invalid identities before saving any configuration. An explicit empty
// selection must serialize as an empty array, never an omitted update.
func normalizeInvoiceAllowedUserIDs(ids []int64) ([]int64, error) {
	users := make([]int64, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, apperror.BadRequest("INVALID_INVOICE_USER_ID", "invoice user IDs must be positive")
		}
		if !seen[id] {
			users = append(users, id)
			seen[id] = true
		}
	}
	return users, nil
}

// InvoiceAccess checks buyer access to manual invoices, including historical
// records and downloads. Callers supply the authenticated account identifier;
// administrators process applications separately, without assuming a buyer identity.
func (cfg *PaymentConfig) InvoiceAccess(userID int64) error {
	if cfg.InvoiceAllowlistEnabled && !slices.Contains(cfg.InvoiceAllowedUserIDs, userID) {
		return apperror.Forbidden("INVOICE_FORBIDDEN", "invoice access is restricted for this account")
	}
	return nil
}

// CheckInvoiceApplication checks both invoice visibility and new application
// admission. Use InvoiceAccess alone for history, which remains available to
// authorized accounts even while new requests are disabled.
func (cfg *PaymentConfig) CheckInvoiceApplication(userID int64) error {
	if err := cfg.InvoiceAccess(userID); err != nil {
		return err
	}
	if !cfg.InvoiceEnabled {
		return apperror.Forbidden("INVOICE_DISABLED", "new invoice applications are disabled")
	}
	return nil
}

// QuoteInvoice returns server totals for unique positive source order identities.
// Empty, repeated, or oversized selections are rejected before storage reads;
// successful previews reserve no orders and are revalidated during checkout.
func (s *Invoices) QuoteInvoice(ctx context.Context, userID int64, ids []int64) (*InvoiceQuote, error) {
	if len(ids) == 0 || len(ids) > InvoiceMaxOrders {
		return nil, apperror.BadRequest("INVOICE_ORDERS", "select between one and 200 invoice orders")
	}
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			return nil, apperror.BadRequest("INVOICE_ORDERS", "invoice order identifiers must be positive and unique")
		}
		seen[id] = true
	}
	return s.store.QuoteInvoice(ctx, userID, ids)
}

// QuoteInvoice checks current application availability before reading source orders.
// Disabling new invoices rejects previews and application creation while retaining
// existing payment fulfillment, administrator issuance, record queries and private downloads.
func (r *Runtime) QuoteInvoice(ctx context.Context, userID int64, ids []int64) (*InvoiceQuote, error) {
	cfg, err := r.configService.GetPaymentConfig(ctx)
	if err != nil {
		return nil, err
	}
	if err := cfg.CheckInvoiceApplication(userID); err != nil {
		return nil, err
	}
	return r.Invoices.QuoteInvoice(ctx, userID, ids)
}

// CreateInvoiceRequest validates applicant details and creates a service payment.
// Amounts come from owned stored orders, never a client quote. The internal
// invoice input reaches checkout storage so application and order commit together
// before any external provider is invoked; failed responses retain that record.
// @project-doc docs/domains/payments_and_entitlements.md#manual_invoices
func (r *Runtime) CreateInvoiceRequest(ctx context.Context, userID int64, input InvoiceInput, req CreateOrderRequest) (*CreateOrderResponse, error) {
	input.Locale = locale.Negotiate(req.Locale, locale.FromContext(ctx))
	req.Locale = input.Locale
	input.TaxNumber = strings.ToUpper(strings.TrimSpace(input.TaxNumber))
	input.Title = strings.TrimSpace(input.Title)
	input.Email = strings.TrimSpace(input.Email)
	input.Remark = strings.TrimSpace(input.Remark)
	address, err := mail.ParseAddress(input.Email)
	if !invoiceTaxNumber.MatchString(input.TaxNumber) || input.Title == "" || utf8.RuneCountInString(input.Title) > 200 ||
		len(input.Email) > 254 || err != nil || address.Address != input.Email || utf8.RuneCountInString(input.Remark) > 1000 {
		return nil, apperror.BadRequest("INVOICE_DETAILS", "provide a valid tax number, title and email")
	}
	quote, err := r.QuoteInvoice(ctx, userID, input.OrderIDs)
	if err != nil {
		return nil, err
	}
	req.UserID = userID
	req.OrderType = OrderTypeServiceFee
	req.Amount = quote.ServiceFee
	req.Invoice = &input
	req.DiscountCode = ""
	req.PlanID = 0
	return r.CreateOrder(ctx, req)
}

// ListInvoiceRequests returns paged records for an authenticated buyer or administrator.
// A positive userID restricts results to that applicant; zero is reserved for
// administrator handlers after their role guards have authenticated the caller.
func (s *Invoices) ListInvoiceRequests(ctx context.Context, userID int64, page, size int) ([]Invoice, int, error) {
	return s.store.ListInvoices(ctx, userID, page, size)
}

// IssueInvoice publishes the administrator document before sending its notice.
// An SMTP failure records failed delivery and returns the issued record, so
// clients can distinguish a published invoice from a failed email attempt.
// Publication and mail delivery are separate operations: once a document exists,
// email failure cannot undo its issuance or authorize a replacement upload.
// Retrying delivery uses the same invoice identity and the store's conditional
// email claim, retaining the original application amounts and its private file.
func (s *Invoices) IssueInvoice(ctx context.Context, id int64, file InvoiceFile) (*Invoice, error) {
	if len(file.Data) == 0 || len(file.Data) > InvoiceMaxFileBytes {
		return nil, apperror.BadRequest("INVOICE_FILE", "invoice document must be between one byte and ten MiB")
	}
	value, err := s.store.IssueInvoice(ctx, id, file)
	if err != nil {
		return nil, err
	}
	// Publish before SMTP so a delivery error cannot erase the issued invoice.
	// Persistent send claims prevent concurrent issue and retry requests from sending together.
	return s.SendInvoiceEmail(ctx, value.ID)
}

// SendInvoiceEmail attempts one explicitly requested issued-invoice notification.
// A durable claim precedes SMTP, and a fresh bounded context records its
// outcome after request cancellation. An uncertain persistence error is returned
// instead of automatically submitting the same message for another delivery.
// A claim remains sending if its final outcome cannot be saved, so callers must
// inspect that uncertainty before another delivery. Known send failures become
// failed while the already published invoice and its protected file remain available.
func (s *Invoices) SendInvoiceEmail(ctx context.Context, id int64) (*Invoice, error) {
	value, err := s.store.ClaimInvoiceEmail(ctx, id)
	if err != nil {
		return nil, err
	}
	state := "sent"
	if s.notify == nil {
		state = "failed"
	} else if err := s.notify(ctx, *value); err != nil {
		state = "failed"
	}
	// Preserve delivery diagnostics even when the administrator closes the request
	// after SMTP returns; the independent timeout bounds the final database operation.
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.store.FinishInvoiceEmail(finishCtx, id, state); err != nil {
		return nil, fmt.Errorf("record invoice email result: %w", err)
	}
	value.EmailStatus = state
	return value, nil
}

// DownloadInvoice returns an issued file within the caller's authenticated scope.
// Positive userID selects that applicant's documents; zero is reserved for an
// administrator whose role was verified before this method is called.
func (s *Invoices) DownloadInvoice(ctx context.Context, id, userID int64) (*InvoiceFile, error) {
	return s.store.InvoiceFile(ctx, id, userID)
}

// ExecuteInvoiceServiceFulfillment admits a paid service order into invoice handling.
// It uses the ordinary payment lease and completion version, but grants no
// balance, subscription, or affiliate reward. The invoice transition precedes
// order completion and must tolerate replay when completion previously failed.
// A failed transition marks fulfillment failed while retaining confirmed payment,
// so the existing maintenance runner can retry the same application without
// initiating another external charge or creating another invoice request.
func (s *Fulfillment) ExecuteInvoiceServiceFulfillment(ctx context.Context, id int64) error {
	order, err := s.loadFulfillableOrder(ctx, id)
	if err != nil || order == nil {
		return err
	}
	if order.OrderType != OrderTypeServiceFee || order.PaidAt == nil || s.runtime.InvoicePaid == nil {
		return apperror.Conflict("INVOICE_STATUS", "invoice service payment is not ready for fulfillment")
	}
	lease, err := s.AcquirePaymentFulfillmentLease(ctx, order)
	if err != nil || lease == nil {
		return err
	}
	// Publish queue admission before payment completion; a later failed completion
	// can safely retry the same idempotent transition without granting wallet credits.
	if err := s.runtime.InvoicePaid(ctx, order.ID); err != nil {
		s.MarkFailed(ctx, order.ID, lease, err)
		return err
	}
	return s.MarkCompleted(ctx, order, lease, "INVOICE_SERVICE_PAID")
}

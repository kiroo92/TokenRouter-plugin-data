package payment

import (
	"context"
	"errors"
	"maps"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
	"github.com/TokenFlux/TokenRouter/internal/settings"
)

// invoices_test.go protects invoice pricing thresholds and the separation between
// service payments and credited purchases. In-memory storage fixtures record the
// actual fulfillment and email sequence, exercising replay and failure behavior
// without a payment provider, database server, or real SMTP connection.

// invoiceFulfillmentStore exposes only the persistence required for service fulfillment.
type invoiceFulfillmentStore struct {
	FulfillmentStore        // Unsupported entitlement operations intentionally panic.
	order            *Order // Mutable fixture payment lifecycle observation.
}

// invoiceMailStore records issued-document publication and email delivery outcomes.
type invoiceMailStore struct {
	InvoiceStore          // Unsupported invoice operations intentionally panic.
	value        Invoice  // Persisted fixture invoice application metadata.
	trace        []string // Observed publication and notification operation sequence.
}

// invoiceSettingsStore supplies persisted flags without exposing unsupported write operations.
type invoiceSettingsStore struct {
	settings.Repository                   // Unsupported writes intentionally panic.
	values              map[string]string // Stored payment availability flags.
}

// GetMultiple copies fixture settings so locale resolution cannot mutate stored values.
func (s invoiceSettingsStore) GetMultiple(context.Context, []string) (map[string]string, error) {
	return maps.Clone(s.values), nil
}

// TestInvoiceServiceFeeThresholds covers every tier boundary and fractional charge.
// Pricing uses the whole principal and the latest user-specified rates, replacing
// the inconsistent earlier sample amounts without compounding the service fee.
func TestInvoiceServiceFeeThresholds(t *testing.T) {
	for _, tc := range []struct {
		amount float64 // Selected source payments in CNY.
		fee    float64 // Expected invoice service charge.
	}{
		{100, 38},
		{152, 38},
		{499.99, 38},
		{500, 55},
		{608, 55},
		{999.99, 55},
		{1000, 100},
		{1092.5, 109.25},
		{4999.99, 500},
		{5000, 300},
		{5000.25, 300.02},
	} {
		fee, err := InvoiceServiceFee(tc.amount)
		require.NoError(t, err)
		require.Equal(t, tc.fee, fee)
	}
	for _, below := range []float64{0.01, 62, 99.99} {
		_, err := InvoiceServiceFee(below)
		require.Equal(t, "INVOICE_BELOW_MINIMUM", apperror.Reason(err))
	}
	for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1), 1e12} {
		_, err := InvoiceServiceFee(invalid)
		require.Error(t, err)
	}
}

// TestInvoiceServiceOrderRequiresInternalApplication prevents ordinary public checkout
// input from selecting the uncredited service category. Only the invoice use case's
// internal application payload can admit that category before transaction validation.
func TestInvoiceServiceOrderRequiresInternalApplication(t *testing.T) {
	checkout := &Checkout{}
	_, err := checkout.ValidateOrderInput(t.Context(), CreateOrderRequest{OrderType: OrderTypeServiceFee, Amount: 38}, &PaymentConfig{})
	require.Equal(t, "INVALID_CHECKOUT_ORDER_TYPE", apperror.Reason(err))
	_, err = checkout.ValidateOrderInput(t.Context(), CreateOrderRequest{OrderType: OrderTypeServiceFee, Amount: 38, Invoice: &InvoiceInput{}}, &PaymentConfig{InvoiceEnabled: true})
	require.NoError(t, err)
}

// TestInvoiceSwitchRejectsNewRequests checks persisted disablement at quote and checkout entry points.
// Historical invoice storage is intentionally absent so bypassing either guard would panic before a payment could be created.
func TestInvoiceSwitchRejectsNewRequests(t *testing.T) {
	config := NewConfigService(nil, settings.New(invoiceSettingsStore{values: map[string]string{SettingInvoiceEnabled: "false"}}), nil, nil, ConfigurationRuntime{})
	runtime := &Runtime{Checkout: &Checkout{configService: config}, Invoices: NewInvoices(nil, nil)}
	_, err := runtime.QuoteInvoice(t.Context(), 7, []int64{1})
	require.Equal(t, "INVOICE_DISABLED", apperror.Reason(err))
	_, err = runtime.CreateInvoiceRequest(t.Context(), 7, InvoiceInput{OrderIDs: []int64{1}, TaxNumber: "91310000123456789A", Title: "Example company", Email: "buyer@example.com"}, CreateOrderRequest{})
	require.Equal(t, "INVOICE_DISABLED", apperror.Reason(err))
	_, err = runtime.ValidateOrderInput(t.Context(), CreateOrderRequest{OrderType: OrderTypeServiceFee, Amount: 38, Invoice: &InvoiceInput{}}, &PaymentConfig{InvoiceEnabled: false})
	require.Equal(t, "INVOICE_DISABLED", apperror.Reason(err))
}

// TestInvoiceMembershipAdmission exercises grant replacement, partial settings updates
// and revocation. A denied buyer cannot obtain a quote or start checkout, even
// with valid billing details and a service fee that previously qualified.
func TestInvoiceMembershipAdmission(t *testing.T) {
	enabled := true
	values, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{
		InvoiceAllowlistEnabled: &enabled,
		InvoiceAllowedUserIDs:   []int64{7, 9, 7},
	}, nil)
	require.NoError(t, err)
	require.Equal(t, "[7,9]", values[SettingInvoiceAllowedUserIDs])
	config := NewConfigService(nil, settings.New(invoiceSettingsStore{values: values}), nil, nil, ConfigurationRuntime{})
	cfg, err := config.GetPaymentConfig(t.Context())
	require.NoError(t, err)
	require.NoError(t, cfg.CheckInvoiceApplication(7))
	require.NoError(t, cfg.CheckInvoiceApplication(9))
	runtime := &Runtime{Checkout: &Checkout{configService: config}, Invoices: NewInvoices(nil, nil)}
	_, err = runtime.QuoteInvoice(t.Context(), 8, []int64{1})
	require.Equal(t, "INVOICE_FORBIDDEN", apperror.Reason(err))
	input := InvoiceInput{OrderIDs: []int64{1}, TaxNumber: "91310000123456789A", Title: "Example", Email: "buyer@example.com"}
	_, err = runtime.CreateInvoiceRequest(t.Context(), 8, input, CreateOrderRequest{})
	require.Equal(t, "INVOICE_FORBIDDEN", apperror.Reason(err))
	_, err = runtime.ValidateOrderInput(t.Context(), CreateOrderRequest{UserID: 8, OrderType: OrderTypeServiceFee, Invoice: &input, Amount: 38}, cfg)
	require.Equal(t, "INVOICE_FORBIDDEN", apperror.Reason(err))
	disabled := false
	update, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{InvoiceAllowlistEnabled: &disabled}, values)
	require.NoError(t, err)
	require.NotContains(t, update, SettingInvoiceAllowedUserIDs)
	require.NoError(t, config.ConfigParsePaymentConfig(update).CheckInvoiceApplication(8))
	clear, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{InvoiceAllowedUserIDs: []int64{}}, values)
	require.NoError(t, err)
	require.NotContains(t, clear, SettingInvoiceAllowlistEnabled)
	require.Equal(t, "[]", clear[SettingInvoiceAllowedUserIDs])
	for _, raw := range []string{clear[SettingInvoiceAllowedUserIDs], "", "[7,0]", `[7,"invalid"]`} {
		values[SettingInvoiceAllowedUserIDs] = raw
		require.Equal(t, "INVOICE_FORBIDDEN", apperror.Reason(config.ConfigParsePaymentConfig(values).InvoiceAccess(7)))
	}
	_, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{InvoiceAllowedUserIDs: []int64{7, -1}}, nil)
	require.Equal(t, "INVALID_INVOICE_USER_ID", apperror.Reason(err))
}

// TestInvoiceSwitchPreservesPartialUpdates verifies default availability and explicit false persistence.
// Omitted updates must retain the administrator's choice instead of silently re-enabling new applications during unrelated settings saves.
func TestInvoiceSwitchPreservesPartialUpdates(t *testing.T) {
	config := NewConfigService(nil, nil, nil, nil, ConfigurationRuntime{})
	require.True(t, config.ConfigParsePaymentConfig(map[string]string{}).InvoiceEnabled)
	require.False(t, config.ConfigParsePaymentConfig(map[string]string{SettingInvoiceEnabled: "false"}).InvoiceEnabled)
	disabled := false
	values, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{InvoiceEnabled: &disabled}, nil)
	require.NoError(t, err)
	require.Equal(t, "false", values[SettingInvoiceEnabled])
	values, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{}, map[string]string{SettingInvoiceEnabled: "false"})
	require.NoError(t, err)
	require.NotContains(t, values, SettingInvoiceEnabled)
}

// TestInvoiceServiceFulfillmentGrantsNoWalletCredit runs actual service-order dispatch.
// Embedded unsupported entitlement methods panic if balance redemption or rebate
// work runs; repeated fulfillment must preserve one invoice admission and completion.
func TestInvoiceServiceFulfillmentGrantsNoWalletCredit(t *testing.T) {
	now := time.Now()
	store := &invoiceFulfillmentStore{order: &Order{ID: 9, OrderType: OrderTypeServiceFee, Status: OrderStatusPaid, PaidAt: &now, PayAmount: 38}}
	admissions := 0
	fulfillment := NewFulfillment(store, nil, nil, nil, nil, FulfillmentRuntime{
		InvoicePaid: func(context.Context, int64) error {
			admissions++
			return nil
		},
	})
	require.NoError(t, fulfillment.ExecuteFulfillment(t.Context(), 9))
	require.Equal(t, OrderStatusCompleted, store.order.Status)
	require.NoError(t, fulfillment.ExecuteFulfillment(t.Context(), 9))
	require.Equal(t, 1, admissions)
}

// TestInvoicePublicationSurvivesEmailFailure reproduces a failed SMTP attempt after upload.
// The document remains issued and the persistent delivery outcome records failure,
// allowing a deliberate administrator retry without publishing another invoice.
func TestInvoicePublicationSurvivesEmailFailure(t *testing.T) {
	store := &invoiceMailStore{value: Invoice{ID: 3, Status: "pending"}}
	service := NewInvoices(store, func(context.Context, Invoice) error {
		store.trace = append(store.trace, "smtp")
		return errors.New("smtp unavailable")
	})
	value, err := service.IssueInvoice(t.Context(), 3, InvoiceFile{Name: "invoice.pdf", Data: []byte("%PDF-1.7")})
	require.NoError(t, err)
	require.Equal(t, "issued", value.Status)
	require.Equal(t, "failed", value.EmailStatus)
	require.Equal(t, []string{"publish", "claim", "smtp", "failed"}, store.trace)
}

// Order returns a copied payment observation for each fulfillment read.
func (s *invoiceFulfillmentStore) Order(context.Context, int64) (*Order, error) {
	return s.order.Clone(), nil
}

// ClaimFulfillment returns the timestamp written when acquiring the fixture lease.
func (s *invoiceFulfillmentStore) ClaimFulfillment(_ context.Context, _ int64, now, _ time.Time) (time.Time, bool, error) {
	s.order.Status = OrderStatusRecharging
	s.order.UpdatedAt = now
	return now, true, nil
}

// TransitionOrder applies the fixture's observed completion or failure lifecycle state.
func (s *invoiceFulfillmentStore) TransitionOrder(_ context.Context, change OrderTransition) (int, error) {
	s.order.Status = change.Status
	return 1, nil
}

// HasAudit suppresses notification dispatch after the fixture's completed service payment.
func (s *invoiceFulfillmentStore) HasAudit(context.Context, int64, string) (bool, error) {
	return true, nil
}

// IssueInvoice publishes the fixture document before exposing any notification claim.
func (s *invoiceMailStore) IssueInvoice(context.Context, int64, InvoiceFile) (*Invoice, error) {
	s.value.Status = "issued"
	s.trace = append(s.trace, "publish")
	return &s.value, nil
}

// ClaimInvoiceEmail records the admitted delivery attempt for the published fixture.
func (s *invoiceMailStore) ClaimInvoiceEmail(context.Context, int64) (*Invoice, error) {
	s.trace = append(s.trace, "claim")
	return &s.value, nil
}

// FinishInvoiceEmail stores the final outcome after the simulated SMTP call.
func (s *invoiceMailStore) FinishInvoiceEmail(_ context.Context, _ int64, state string) error {
	s.trace = append(s.trace, state)
	s.value.EmailStatus = state
	return nil
}

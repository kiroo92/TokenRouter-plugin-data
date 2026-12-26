package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/identity/httpapi/authctx"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
	"github.com/TokenFlux/TokenRouter/internal/settings"
)

// invoices_test.go verifies that private invoice downloads derive account scope
// from authentication. A storage fixture rejects any different owner and records
// the actual identity passed by the HTTP handler. Real document bytes and response
// headers are inspected without starting a payment provider or SMTP transport.

// invoiceDownloadStore supplies a private document owned by one fixture account.
type invoiceDownloadStore struct {
	payment.InvoiceStore       // Unsupported fixture storage methods intentionally panic.
	owner                int64 // Only authorized applicant account identity.
	observed             int64 // Account identity supplied by the HTTP adapter.
}

// invoicePolicySettings supplies a small payment configuration for buyer routes.
type invoicePolicySettings struct {
	settings.Repository                   // Unsupported fixture writes.
	values              map[string]string // Stored invoice policy values.
}

// GetMultiple returns only requested settings so missing configuration keys
// cannot silently pass a test by being present in the fixture's source map.
func (s invoicePolicySettings) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	values := make(map[string]string)
	for _, key := range keys {
		if v, ok := s.values[key]; ok {
			values[key] = v
		}
	}
	return values, nil
}

// TestBuyerInvoicePolicy protects the administrator's list and buyer-specific
// configuration. A forged query identity cannot unlock another user's invoices,
// even if the denied buyer already knows a valid document identifier.
func TestBuyerInvoicePolicy(t *testing.T) {
	values := map[string]string{payment.SettingInvoiceAllowlistEnabled: "true", payment.SettingInvoiceAllowedUserIDs: "[7,11]"}
	config := payment.NewConfigService(nil, settings.New(invoicePolicySettings{values: values}), nil, nil, payment.ConfigurationRuntime{})
	handler := NewPaymentHandler(nil, config, nil)
	userID := int64(8)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authctx.ContextKeyUser, authctx.AuthSubject{UserID: userID})
	})
	router.GET("/config", handler.GetPaymentConfig)
	router.GET("/orders/my", handler.GetMyOrders)
	router.GET("/invoices", handler.ListMyInvoices)
	router.GET("/invoices/:id/file", handler.DownloadMyInvoice)
	for _, path := range []string{"/orders/my?invoice_eligible=true&user_id=7", "/invoices?user_id=7", "/invoices/3/file?user_id=7"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), "INVOICE_FORBIDDEN")
	}
	for _, tc := range []struct {
		id          int64  // Current authenticated buyer.
		switchValue string // Stored application switch.
		visible     bool   // Expected history access.
		enabled     bool   // Expected application admission.
	}{{8, "true", false, false}, {7, "true", true, true}, {7, "false", true, false}} {
		userID = tc.id
		values[payment.SettingInvoiceEnabled] = tc.switchValue
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/config?user_id=7", nil))
		require.Equal(t, http.StatusOK, rec.Code)
		var body struct {
			Data map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Equal(t, tc.visible, body.Data["invoice_visible"])
		require.Equal(t, tc.enabled, body.Data["invoice_enabled"])
		require.NotContains(t, body.Data, "invoice_allowlist_enabled")
		require.NotContains(t, body.Data, "invoice_allowed_user_ids")
	}
}

// TestInvoiceDownloadRequiresAuthenticatedOwner requests a known invoice from three scopes.
// Anonymous and unrelated accounts cannot read its bytes, while the owning account
// receives an attachment with browser caching and content sniffing disabled.
func TestInvoiceDownloadRequiresAuthenticatedOwner(t *testing.T) {
	for _, userID := range []int64{0, 7, 8} {
		store := &invoiceDownloadStore{owner: 7}
		config := payment.NewConfigService(nil, settings.New(invoicePolicySettings{values: map[string]string{payment.SettingInvoiceEnabled: "false"}}), nil, nil, payment.ConfigurationRuntime{})
		handler := NewPaymentHandler(&payment.Runtime{Invoices: payment.NewInvoices(store, nil)}, config, nil)
		router := gin.New()
		router.GET("/invoices/:id/file", func(c *gin.Context) {
			if userID > 0 {
				c.Set(authctx.ContextKeyUser, authctx.AuthSubject{UserID: userID})
			}
			handler.DownloadMyInvoice(c)
		})
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/invoices/3/file?user_id=7", nil))
		switch userID {
		case 0:
			require.Equal(t, http.StatusUnauthorized, response.Code)
			require.Zero(t, store.observed)
		case 7:
			require.Equal(t, http.StatusOK, response.Code)
			require.Equal(t, "%PDF-1.7 fixture", response.Body.String())
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			require.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"))
			require.Contains(t, response.Header().Get("Content-Disposition"), "attachment")
		case 8:
			require.Equal(t, http.StatusNotFound, response.Code)
			require.Equal(t, userID, store.observed)
		}
	}
}

// InvoiceFile admits only the recorded owner and returns a classified missing-file error.
func (s *invoiceDownloadStore) InvoiceFile(_ context.Context, _ int64, userID int64) (*payment.InvoiceFile, error) {
	s.observed = userID
	if userID != s.owner {
		return nil, apperror.NotFound("INVOICE_NOT_FOUND", "invoice not found")
	}
	return &payment.InvoiceFile{Name: "invoice.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7 fixture")}, nil
}

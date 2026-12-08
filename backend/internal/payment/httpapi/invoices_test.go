package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/TokenFlux/TokenRouter/internal/identity/httpapi/authctx"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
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

// TestInvoiceDownloadRequiresAuthenticatedOwner requests a known invoice from three scopes.
// Anonymous and unrelated accounts cannot read its bytes, while the owning account
// receives an attachment with browser caching and content sniffing disabled.
func TestInvoiceDownloadRequiresAuthenticatedOwner(t *testing.T) {
	for _, userID := range []int64{0, 7, 8} {
		store := &invoiceDownloadStore{owner: 7}
		handler := NewPaymentHandler(&payment.Runtime{Invoices: payment.NewInvoices(store, nil)}, nil, nil)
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

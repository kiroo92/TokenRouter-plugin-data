package notification

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	mailtest "github.com/TokenFlux/TokenRouter/internal/notification/testkit"
	"github.com/TokenFlux/TokenRouter/internal/settings"
)

// invoice_messages_test.go verifies issued-invoice content through the real
// notification renderer and an in-memory transport. The fixture checks protected
// order-page links, the final invoice amount and HTML escaping without sending
// email or exposing any invoice document through an anonymous URL.

// TestInvoiceIssuedEmailRendersTotalsAndProtectedEntry sends one issued-invoice notice twice.
// Stored delivery markers suppress the duplicate transport call, while rendered
// content preserves the total and safely escapes the applicant's company title.
func TestInvoiceIssuedEmailRendersTotalsAndProtectedEntry(t *testing.T) {
	repo := mailtest.NewMemorySettings()
	require.NoError(t, repo.Set(t.Context(), settings.SettingKeyFrontendURL, "https://console.example"))
	sender := &localeDelivery{}
	service := NewNotificationEmailService(repo, sender)
	input := InvoiceIssuedNotice{ID: 3, UserID: 7, Email: "buyer@example.com", Title: "Company <script>", Total: 190, Locale: "zh-Hans"}
	require.NoError(t, service.SendInvoiceIssued(t.Context(), input))
	require.Contains(t, sender.body, "190.00")
	require.Contains(t, sender.body, "Company &lt;script&gt;")
	require.Contains(t, sender.body, "https://console.example/orders?invoice=3")
	require.False(t, strings.Contains(sender.body, "/api/v1/payment/invoices/3/file"))
	require.NoError(t, service.SendInvoiceIssued(t.Context(), input))
	require.Equal(t, 1, sender.count)
}

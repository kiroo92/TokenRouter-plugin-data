package httpapi

import (
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/TokenFlux/TokenRouter/internal/payment"
	response "github.com/TokenFlux/TokenRouter/internal/server/httpx"
)

// invoices.go exposes manual invoice previews, applications, and protected files.
// Buyer handlers derive ownership exclusively from authentication. Administrator
// routes provide the separate unrestricted scope after their role guards run.
// Uploaded documents are size-bounded and identified from their bytes, then
// downloaded as attachments with caching disabled instead of exposed public URLs.

// InvoiceCheckoutRequest pairs applicant details with the chosen payment method.
type InvoiceCheckoutRequest struct {
	payment.InvoiceInput
	PaymentType string `json:"payment_type" binding:"required"` // selected CNY payment method
	ReturnURL   string `json:"return_url"`                      // same-site payment return destination
}

// QuoteInvoice verifies the authenticated applicant's selection without reserving it.
func (h *PaymentHandler) QuoteInvoice(c *gin.Context) {
	subject, ok := UserRequireAuth(c)
	if !ok {
		return
	}
	var input payment.InvoiceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid invoice selection")
		return
	}
	value, err := h.paymentService.QuoteInvoice(c.Request.Context(), subject.UserID, input.OrderIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

// CreateInvoiceRequest creates an application and initiates its dedicated service payment.
// Authentication supplies ownership and the server calculates every monetary field.
// Wallet payments use ordinary browser QR checkout, leaving account OAuth continuation
// separate from this invoice form and preserving the submitted billing details.
func (h *PaymentHandler) CreateInvoiceRequest(c *gin.Context) {
	subject, ok := UserRequireAuth(c)
	if !ok {
		return
	}
	var input InvoiceCheckoutRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid invoice request")
		return
	}
	input.Locale = c.GetHeader("Accept-Language")
	value, err := h.paymentService.CreateInvoiceRequest(c.Request.Context(), subject.UserID, input.InvoiceInput, payment.CreateOrderRequest{
		PaymentType: input.PaymentType, ReturnURL: input.ReturnURL,
		SrcHost: c.Request.Host, SrcURL: c.Request.Referer(), ClientIP: c.ClientIP(), Locale: input.Locale,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

// invoiceReader resolves the authorized buyer before accessing invoice history.
// Failed configuration reads deny the request. The global application switch
// does not prevent an admitted buyer from retrieving past documents.
func (h *PaymentHandler) invoiceReader(c *gin.Context) (int64, bool) {
	subject, ok := UserRequireAuth(c)
	if !ok {
		return 0, false
	}
	cfg, err := h.configService.GetPaymentConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return 0, false
	}
	if err := cfg.InvoiceAccess(subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return 0, false
	}
	return subject.UserID, true
}

// ListMyInvoices returns only the authorized applicant's invoice records.
func (h *PaymentHandler) ListMyInvoices(c *gin.Context) {
	userID, ok := h.invoiceReader(c)
	if !ok {
		return
	}
	listInvoices(c, h.paymentService.Invoices, userID)
}

// ListInvoices returns administrator-scoped application records with payment and email states.
func (h *AdminHandler) ListInvoices(c *gin.Context) {
	listInvoices(c, h.paymentService.Invoices, 0)
}

// listInvoices writes a bounded page after its caller establishes the ownership scope.
// Buyer handlers supply their authenticated identity; administrator handlers pass
// zero only after role guards. Query parameters cannot replace that selected scope.
func listInvoices(c *gin.Context, invoices *payment.Invoices, userID int64) {
	page, size := response.ParsePagination(c)
	values, total, err := invoices.ListInvoiceRequests(c.Request.Context(), userID, page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, values, int64(total), page, size)
}

// DownloadMyInvoice streams an issued file belonging to the authorized applicant.
func (h *PaymentHandler) DownloadMyInvoice(c *gin.Context) {
	userID, ok := h.invoiceReader(c)
	if !ok {
		return
	}
	downloadInvoice(c, h.paymentService.Invoices, userID)
}

// DownloadInvoice streams an issued document within the guarded administrator scope.
func (h *AdminHandler) DownloadInvoice(c *gin.Context) {
	downloadInvoice(c, h.paymentService.Invoices, 0)
}

// downloadInvoice applies the established scope before returning private attachment bytes.
// Invalid identifiers and unavailable documents use ordinary JSON errors. Successful
// responses disable browser caching and content sniffing for uploaded financial documents.
func downloadInvoice(c *gin.Context, invoices *payment.Invoices, userID int64) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid invoice identifier")
		return
	}
	file, err := invoices.DownloadInvoice(c.Request.Context(), id, userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	c.Data(http.StatusOK, file.ContentType, file.Data)
}

// IssueInvoice accepts a bounded PDF or image before publishing and notifying the applicant.
// Multipart cleanup runs on every exit. The original filename is reduced to a
// safe leaf name, while content detection uses bytes rather than the supplied extension.
func (h *AdminHandler) IssueInvoice(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid invoice identifier")
		return
	}
	// Bound multipart data before parsing so the ten MiB document limit cannot
	// become an unbounded memory or temporary-file allocation through extra form fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, payment.InvoiceMaxFileBytes+(1<<20))
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	header, err := c.FormFile("file")
	if err != nil || header.Size <= 0 || header.Size > payment.InvoiceMaxFileBytes {
		response.BadRequest(c, "Upload a PDF, PNG or JPEG invoice up to ten MiB")
		return
	}
	file, err := header.Open()
	if err != nil {
		response.BadRequest(c, "Could not read invoice file")
		return
	}
	// Close the upload handle after copying bounded bytes; the invoice store owns
	// durable document persistence and never retains this temporary multipart resource.
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, payment.InvoiceMaxFileBytes+1))
	if err != nil || len(data) > payment.InvoiceMaxFileBytes {
		response.BadRequest(c, "Could not read bounded invoice file")
		return
	}
	contentType := http.DetectContentType(data)
	if contentType != "application/pdf" && contentType != "image/png" && contentType != "image/jpeg" {
		response.BadRequest(c, "Invoice file must be PDF, PNG or JPEG")
		return
	}
	name := path.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if len(name) > 255 {
		response.BadRequest(c, "Invoice filename is too long")
		return
	}
	value, err := h.paymentService.IssueInvoice(c.Request.Context(), id, payment.InvoiceFile{Name: name, ContentType: contentType, Data: data})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

// SendInvoiceEmail explicitly retries a failed invoice notification after administrator review.
func (h *AdminHandler) SendInvoiceEmail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid invoice identifier")
		return
	}
	value, err := h.paymentService.SendInvoiceEmail(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

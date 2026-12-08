package notification

import (
	"context"
	"fmt"
	"strconv"
)

// invoice_messages.go delivers issued-invoice notices through the ordinary
// notification renderer. The authenticated order page owns document downloads,
// so email links point to that page without embedding credentials or exposing
// uploaded financial documents at a public file URL. Transport acceptance is
// retained even when writing the ordinary notification delivery marker fails.

// invoiceIssuedTemplates supplies the supported language variants for invoice
// notices; the central registry validates their permitted placeholders before sending.
var invoiceIssuedTemplates = map[string]notificationEmailOfficialTemplate{
	notificationEmailDefaultLocale: {
		Subject: "[{{site_name}}] Invoice #{{invoice_id}} is ready",
		HTML: notificationEmailCard("#12A7E8", "Invoice issued", `<p>Hello {{recipient_name}},</p>
<p>Your invoice for <strong>{{invoice_title}}</strong> is ready.</p>
<p>Item: service fee. Total: CNY {{invoice_amount}}, including the invoicing service charge.</p>
<p><a class="button" href="{{invoice_url}}">View and download invoice</a></p>
<p>Sign in to the account that requested this invoice to download its document.</p>`),
	},
	notificationEmailLocaleChinese: {
		Subject: "[{{site_name}}] 发票 #{{invoice_id}} 已开具",
		HTML: notificationEmailChineseCard("#12A7E8", "发票已开具", `<p>{{recipient_name}}，你好：</p>
<p>抬头为 <strong>{{invoice_title}}</strong> 的发票已开具。</p>
<p>开票项目：服务费。发票金额：¥{{invoice_amount}}，已包含开票服务费。</p>
<p><a class="button" href="{{invoice_url}}">查看并下载发票</a></p>
<p>请登录提交开票申请的账号，在订单页的开票记录中下载发票。</p>`),
	},
}

// InvoiceIssuedNotice carries the destination and published invoice display values.
type InvoiceIssuedNotice struct {
	ID     int64   // published invoice application identifier
	UserID int64   // authenticated applicant account identity
	Email  string  // applicant chosen notification mailbox
	Title  string  // persisted company invoice title
	Total  float64 // final invoice amount in CNY
	Locale string  // applicant preferred interface language
}

// SendInvoiceIssued notifies the applicant after a document becomes downloadable.
// The site address follows the shared stored/deployment precedence. An accepted
// SMTP delivery remains successful if marker persistence fails; unaccepted sends
// return their error so invoice administration can expose a failed attempt.
func (s *NotificationEmailService) SendInvoiceIssued(ctx context.Context, input InvoiceIssuedNotice) error {
	id := strconv.FormatInt(input.ID, 10)
	result, err := s.SendWithResult(ctx, SendRequest{
		Event: NotificationEmailEventInvoiceIssued, Locale: input.Locale,
		RecipientEmail: input.Email, RecipientName: input.Title, UserID: input.UserID,
		SourceType: "invoice", SourceID: id,
		Variables: map[string]string{
			"invoice_id": id, "invoice_title": input.Title,
			"invoice_amount": fmt.Sprintf("%.2f", input.Total),
			"invoice_url":    s.frontendBaseURL(ctx) + "/orders?invoice=" + id,
		},
	})
	if result.Delivered {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("invoice notification was not delivered")
}

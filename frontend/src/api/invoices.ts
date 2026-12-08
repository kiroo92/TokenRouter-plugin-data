import { apiClient } from './client'
import type { BasePaginationResponse } from './common.types'
import type { CreateOrderResult } from './payment.types'

// invoices.ts shares invoice application contracts between buyer and administrator
// pages. The server owns eligibility and monetary calculations. Document requests
// use the authenticated HTTP client and return blobs, while administrator uploads
// retain multipart boundaries instead of the client's ordinary JSON content type.

// InvoiceQuote contains server-calculated CNY totals for one selected order set.
export interface InvoiceQuote {
  count: number // Selected source order count.
  amount: number // Source payment total in CNY.
  service_fee: number // Additional invoice service charge.
  total: number // Final invoice face amount.
}

// InvoiceInput identifies selected purchases and the applicant's billing information.
export interface InvoiceInput {
  order_ids: number[] // Buyer-owned source payment identities.
  tax_number: string // Company taxpayer identification number.
  title: string // Company invoice title text.
  email: string // Chosen invoice delivery mailbox.
  remark: string // Optional manual processing instructions.
  payment_type: string // Selected CNY payment method.
  return_url: string // Same-site payment result destination.
}

// InvoiceRecord describes a durable application and its separate payment and delivery states.
export interface InvoiceRecord extends InvoiceQuote {
  id: number // Persisted application numeric identifier.
  user_id: number // Owning authenticated applicant account.
  fee_order_id: number // Dedicated service fee payment.
  order_ids: number[] // Source purchase numeric identifiers.
  tax_number: string // Stored taxpayer identification number.
  title: string // Stored company invoice title.
  email: string // Invoice notification destination mailbox.
  remark: string // Applicant supplied processing instructions.
  status: 'awaiting_payment' | 'pending' | 'issued' | 'cancelled' | 'needs_review' // Application processing state.
  payment_status: string // Service payment lifecycle state.
  filename: string // Published invoice document filename.
  email_status: 'pending' | 'sending' | 'sent' | 'failed' // Observed notification state.
  created_at: string // Application creation timestamp string.
  issued_at?: string | null // Document publication timestamp string.
}

// invoicesAPI provides previews, applications, paged records, and protected documents.
export const invoicesAPI = {
  // quote asks the server to price the current source-order selection.
  quote(orderIds: number[]) {
    return apiClient.post<InvoiceQuote>('/payment/invoices/quote', { order_ids: orderIds })
  },
  // create submits billing identity and begins the dedicated service payment.
  create(input: InvoiceInput) {
    return apiClient.post<CreateOrderResult>('/payment/invoices', input)
  },
  // list retrieves one authenticated buyer or administrator application page.
  list(admin = false, page = 1) {
    return apiClient.get<BasePaginationResponse<InvoiceRecord>>(
      admin ? '/admin/payment/invoices' : '/payment/invoices',
      { params: { page, page_size: 20 } },
    )
  },
  // download retrieves private document bytes within the selected authenticated scope.
  download(id: number, admin = false) {
    return apiClient.get<Blob>(
      `${admin ? '/admin/payment/invoices' : '/payment/invoices'}/${id}/file`,
      { responseType: 'blob' },
    )
  },
  // issue publishes the selected file and attempts applicant email notification.
  issue(id: number, file: File) {
    const data = new FormData()
    data.append('file', file)
    return apiClient.post<InvoiceRecord>(`/admin/payment/invoices/${id}/issue`, data, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  // retryEmail explicitly retries a failed issued-invoice notification attempt.
  retryEmail(id: number) {
    return apiClient.post<InvoiceRecord>(`/admin/payment/invoices/${id}/email`)
  },
}

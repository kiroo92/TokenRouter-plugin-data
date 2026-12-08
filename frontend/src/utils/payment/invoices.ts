import type { PaymentOrder } from '@/api/payment.types'

// invoices.ts determines which displayed purchases can be selected for an invoice.
// This browser check provides immediate feedback from the current row observation;
// the server independently verifies ownership, refunds and prior invoice claims
// when quoting the selection and again when creating its service payment.

// isInvoiceEligible reports whether a row can enter a buyer invoice selection.
// An active claim excludes the purchase; omitted markers retain compatibility
// with older order responses, and server quotes independently recheck availability.
export function isInvoiceEligible(order: PaymentOrder): boolean {
  return (
    order.status === 'COMPLETED' &&
    order.currency === 'CNY' &&
    (order.order_type === 'balance' || order.order_type === 'subscription') &&
    order.pay_amount > 0 &&
    !order.invoice_claimed &&
    !order.refund_amount &&
    !order.refund_requested_at
  )
}

import type { PaymentOrder } from '@/api/payment.types'

// invoices.ts determines which displayed purchases can be selected for an invoice.
// This browser check provides immediate feedback from the current row observation;
// the server independently verifies ownership, refunds and prior invoice claims
// when quoting the selection and again when creating its service payment.

// MAX_INVOICE_ORDERS mirrors the server's admission limit for one application;
// bulk selection must leave additional sources available for a later request.
export const MAX_INVOICE_ORDERS = 200

// invoiceShortfall returns the remaining CNY principal before an application
// can be quoted. Use each purchase's paid cents, excluding service charges and
// credited balance, so independent pages can contribute to the same minimum.
export function invoiceShortfall(orders: PaymentOrder[]): number {
  // Match the server's ¥100 floor and per-order cent rounding.
  const minimumCents = 10000
  const paidCents = orders.reduce((sum, order) => sum + Math.round(order.pay_amount * 100), 0)
  return Math.max(0, minimumCents - paidCents) / 100
}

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

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import InvoiceRequestDialog from '../InvoiceRequestDialog.vue'
import InvoiceRecordsDialog from '../InvoiceRecordsDialog.vue'

// InvoiceDialogs.spec.ts exercises buyer service-charge submission and administrator
// document publication through the actual invoice dialogs. API fixtures provide
// authoritative totals and email failure results; no provider, SMTP server or
// private document storage is contacted by these browser component tests.

enableAutoUnmount(afterEach)

// Shared API fixtures expose the submitted billing identity, document and final
// service charge so assertions can distinguish them from the invoice face amount.
const { quote, create, list, issue, getLimits, showError } = vi.hoisted(() => ({
  quote: vi.fn(),
  create: vi.fn(),
  list: vi.fn(),
  issue: vi.fn(),
  getLimits: vi.fn(),
  showError: vi.fn(),
}))
vi.mock('@/api/invoices', () => ({ invoicesAPI: { quote, create, list, issue } }))
vi.mock('@/api/payment', () => ({ paymentAPI: { getLimits } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { email: 'buyer@example.com' } }) }))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({ t: (key: string) => key }),
}))

// Dialog stubs retain form and footer behavior while excluding teleport and payment polling.
const stubs = {
  BaseDialog: {
    props: ['show'],
    template: '<div v-if="show"><slot /><slot name="footer" /></div>',
  },
  PaymentMethodSelector: { props: ['methods', 'selected'], template: '<div />' },
  PaymentStatusPanel: {
    name: 'PaymentStatusPanel',
    props: ['orderId', 'amount', 'payAmount', 'orderType'],
    template: '<div data-testid="pay-panel" />',
  },
  Pagination: true,
}

// pendingInvoice represents four paid source purchases awaiting a manual document
// before administrator issuance publishes its file and independently attempts notification.
const pendingInvoice = {
  id: 12,
  user_id: 7,
  fee_order_id: 1024,
  order_ids: [1, 2, 3, 4],
  amount: 608,
  service_fee: 55,
  total: 663,
  title: 'Fixture company',
  tax_number: '91310000123456789A',
  email: 'buyer@example.com',
  remark: '',
  status: 'pending',
  payment_status: 'COMPLETED',
  filename: '',
  email_status: 'pending',
}

describe('manual invoice dialogs', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    quote.mockResolvedValue({ data: { count: 4, amount: 608, service_fee: 55, total: 663 } })
    getLimits.mockResolvedValue({
      data: { methods: { alipay: { available: true, currency: 'CNY' } } },
    })
    create.mockResolvedValue({
      data: {
        order_id: 1024,
        amount: 55,
        pay_amount: 55,
        expires_at: '2026-12-08T12:30:00Z',
        payment_type: 'alipay',
      },
    })
    list.mockResolvedValue({ data: { items: [pendingInvoice], total: 1 } })
    issue.mockResolvedValue({
      data: {
        ...pendingInvoice,
        status: 'issued',
        filename: 'invoice.pdf',
        email_status: 'failed',
      },
    })
  })

  // Four selected orders total 608, but only their 55 service charge is paid.
  // Submission sends source identities and billing details without trusting or forwarding a client amount.
  it('pays the service charge while displaying the inclusive invoice total', async () => {
    const wrapper = mount(InvoiceRequestDialog, {
      props: { show: true, orderIds: [1, 2, 3, 4] },
      global: { stubs },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('608.00')
    expect(wrapper.text()).toContain('663.00')
    await wrapper.get('#invoice-tax').setValue('91310000123456789A')
    await wrapper.get('#invoice-title').setValue('Fixture company')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(create).toHaveBeenCalledWith(
      expect.objectContaining({
        order_ids: [1, 2, 3, 4],
        email: 'buyer@example.com',
        payment_type: 'alipay',
      }),
    )
    expect(create.mock.calls[0][0]).not.toHaveProperty('amount')
    expect(wrapper.findComponent({ name: 'PaymentStatusPanel' }).props()).toMatchObject({
      orderId: 1024,
      amount: 55,
      payAmount: 55,
      orderType: 'service_fee',
    })
    expect(wrapper.emitted('created')).toHaveLength(1)
  })

  // Publication succeeds before a failed email, and the administrator receives that distinction.
  // The reviewed file is submitted once, while the issued record remains present for download and retry.
  it('reports an email failure after publishing the reviewed administrator file', async () => {
    const wrapper = mount(InvoiceRecordsDialog, {
      props: { show: true, admin: true },
      global: { stubs },
    })
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.upload')!
      .trigger('click')
    const file = new File(['%PDF-1.7 fixture'], 'invoice.pdf', { type: 'application/pdf' })
    const input = wrapper.get('input[type="file"]')
    Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
    await input.trigger('change')
    await wrapper.get('input[type="checkbox"]').setValue(true)
    list.mockResolvedValue({
      data: {
        items: [
          { ...pendingInvoice, status: 'issued', filename: 'invoice.pdf', email_status: 'failed' },
        ],
        total: 1,
      },
    })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(issue).toHaveBeenCalledWith(12, file)
    expect(showError).toHaveBeenCalledWith('invoicing.emailFailed')
    expect(wrapper.text()).toContain('invoicing.download')
    expect(wrapper.text()).toContain('invoicing.retryEmail')
  })
})

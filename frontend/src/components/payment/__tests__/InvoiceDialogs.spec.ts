import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import InvoiceRequestDialog from '../InvoiceRequestDialog.vue'
import InvoiceRecordsPanel from '../InvoiceRecordsPanel.vue'

// InvoiceDialogs.spec.ts exercises buyer service-charge submission and administrator
// document publication through the actual invoice form and record panel. API fixtures provide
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
  PaymentMethodSelector: {
    name: 'PaymentMethodSelector',
    props: ['methods', 'selected'],
    template: '<div />',
  },
  TablePageLayout: {
    template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>',
  },
  DataTable: {
    props: ['data'],
    template:
      '<div><div v-for="row in data" :key="row.id"><slot name="cell-applicant" :row="row" /><slot name="cell-actions" :row="row" /></div></div>',
  },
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
      data: { methods: { alipay: { currency: 'CNY', single_min: 0, single_max: 0 } } },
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

  // Saved buyer requests share the same identity, service line and tax split as previews.
  // Issued, pending and unpaid records preserve their actions without displaying internal request or payment IDs.
  it.each(['pending', 'issued', 'awaiting_payment'])(
    'shows %s buyer history as an invoice preview without internal IDs',
    async (status) => {
      list.mockResolvedValue({
        data: {
          items: [
            {
              ...pendingInvoice,
              id: 1,
              status,
              amount: 152,
              service_fee: 38,
              total: 190,
              payment_status: status === 'awaiting_payment' ? 'PENDING' : 'COMPLETED',
              email_status: 'sent',
            },
          ],
          total: 1,
        },
      })
      const wrapper = mount(InvoiceRecordsPanel, { global: { stubs } })
      await flushPromises()
      const record = wrapper.get('article')
      const preview = record.get('[data-testid="invoice-preview"]')
      expect(preview.text()).toContain('Fixture company')
      expect(preview.text()).toContain('91310000123456789A')
      expect(preview.text()).toContain('invoicing.serviceFee')
      expect(preview.text()).toContain('184.47')
      expect(preview.text()).toContain('5.53')
      expect(preview.text()).toContain('190.00')
      expect(record.text()).toContain('buyer@example.com')
      expect(record.text()).not.toContain('#1')
      expect(record.text()).not.toContain('1024')
      expect(record.text()).not.toContain('invoicing.orderIds')
      expect(record.text()).not.toContain('invoicing.feeOrder')
      expect(record.text().includes('invoicing.download')).toBe(status === 'issued')
      expect(record.text().includes('invoicing.continuePayment')).toBe(
        status === 'awaiting_payment',
      )
    },
  )

  // Publication succeeds before a failed email, and the administrator receives that distinction.
  // The reviewed file is submitted once, while the issued record remains present for download and retry.
  it('reports an email failure after publishing the reviewed administrator file', async () => {
    const wrapper = mount(InvoiceRecordsPanel, {
      props: { admin: true },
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

  // Real method limits omit available, and alias duplicates must not hide a usable wallet.
  // Explicitly disabled and foreign-currency channels stay excluded while configured names survive normalization.
  it('shows real limits responses and canonical wallet aliases', async () => {
    getLimits.mockResolvedValue({
      data: {
        methods: {
          alipay_direct: { currency: 'CNY', single_min: 0, single_max: 0 },
          alipay: { currency: 'CNY', display_name: 'Company Alipay', single_min: 0, single_max: 0 },
          wxpay: { currency: 'CNY', available: false },
          wxpay_direct: { currency: 'USD' },
        },
      },
    })
    const wrapper = mount(InvoiceRequestDialog, {
      props: { show: true, orderIds: [1] },
      global: { stubs },
    })
    await flushPromises()
    expect(wrapper.findComponent({ name: 'PaymentMethodSelector' }).props('methods')).toEqual([
      {
        type: 'alipay',
        display_name: 'Company Alipay',
        available: true,
        fee_fixed: 0,
        fee_rate: 0,
      },
    ])
  })

  // Invoice principal can exceed a channel ceiling while its separate service payment fits.
  // Only the service fee determines payment eligibility, and no method can submit outside its limits.
  it.each([
    [60, false],
    [0, true],
  ] as const)('checks service-charge eligibility with minimum %s', async (minimum, allowed) => {
    getLimits.mockResolvedValue({
      data: { methods: { alipay: { currency: 'CNY', single_min: minimum, single_max: 100 } } },
    })
    const wrapper = mount(InvoiceRequestDialog, {
      props: { show: true, orderIds: [1] },
      global: { stubs },
    })
    await flushPromises()
    expect(
      wrapper.get('button[form="invoice-application"]').attributes('disabled') !== undefined,
    ).toBe(!allowed)
    if (!allowed) {
      await wrapper.get('form').trigger('submit')
      expect(create).not.toHaveBeenCalled()
    }
  })

  // The reference invoice has a 190 inclusive total and a three-percent included tax.
  // Preview opens separately, preserves billing fields, and never creates or increases the service payment.
  it('previews buyer identity and the tax-inclusive service line in its own dialog', async () => {
    quote.mockResolvedValue({ data: { count: 1, amount: 152, service_fee: 38, total: 190 } })
    const wrapper = mount(InvoiceRequestDialog, {
      props: { show: true, orderIds: [1] },
      global: { stubs },
    })
    await flushPromises()
    await wrapper.get('#invoice-tax').setValue('91310000123456789A')
    await wrapper.get('#invoice-title').setValue('Preview company')
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.preview')!
      .trigger('click')
    const preview = wrapper.get('[data-testid="invoice-preview"]')
    expect(preview.text()).toContain('Preview company')
    expect(preview.text()).toContain('91310000123456789A')
    expect(preview.text()).toContain('184.47')
    expect(preview.text()).toContain('5.53')
    expect(preview.text()).toContain('190.00')
    expect(preview.text()).toContain('3%')
    expect(preview.text()).toContain('invoicing.serviceFee')
    expect(create).not.toHaveBeenCalled()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'common.close')!
      .trigger('click')
    expect(wrapper.find('[data-testid="invoice-preview"]').exists()).toBe(false)
    expect((wrapper.get('#invoice-title').element as HTMLInputElement).value).toBe(
      'Preview company',
    )
  })
})

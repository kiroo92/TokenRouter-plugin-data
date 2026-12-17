import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import InvoiceApplication from '../InvoiceApplication.vue'
import InvoiceRecordsPanel from '../InvoiceRecordsPanel.vue'
import { Z_INDEX } from '@/constants/overlay'
import type { PaymentOrder } from '@/api/payment.types'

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
    name: 'BaseDialog',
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
    name: 'DataTable',
    props: ['data', 'columns', 'loading'],
    template:
      '<div data-testid="record-table"><slot v-if="!data.length" name="empty" /><div v-for="row in data" :key="row.id" :data-testid="`invoice-row-${row.id}`"><template v-for="column in columns" :key="column.key"><slot :name="`cell-${column.key}`" :row="row" :value="row[column.key]">{{ row[column.key] }}</slot></template></div></div>',
  },
  PaymentStatusPanel: {
    name: 'PaymentStatusPanel',
    props: ['orderId', 'amount', 'payAmount', 'orderType'],
    template: '<div data-testid="pay-panel" />',
  },
  Pagination: {
    name: 'Pagination',
    props: ['page', 'total', 'pageSize'],
    template:
      '<button data-testid="next-invoice-page" @click="$emit(\'update:page\', page + 1)">next</button>',
  },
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
  created_at: '2026-12-08T07:44:03Z',
}

// selectedOrder builds the source-row observation supplied by the order page.
// Its paid amount is displayed separately from the server's final invoice quote.
function selectedOrder(id: number): PaymentOrder {
  return {
    id,
    user_id: 7,
    amount: 152,
    pay_amount: 152,
    currency: 'CNY',
    fee_rate: 0,
    fee_fixed: 0,
    fee_rate_amount: 0,
    fee_amount: 0,
    payment_type: 'alipay',
    out_trade_no: `trade-${id}`,
    product_name: `Original purchase ${id}`,
    status: 'COMPLETED',
    order_type: 'balance',
    created_at: '2026-12-08T00:00:00Z',
    expires_at: '2026-12-08T00:30:00Z',
    refund_amount: 0,
  }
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
    const wrapper = mount(InvoiceApplication, {
      props: { orders: [1, 2, 3, 4].map(selectedOrder) },
      global: { stubs },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('608.00')
    expect(wrapper.text()).toContain('663.00')
    expect(wrapper.get('ul').text()).toContain('Original purchase 1')
    expect(wrapper.get('ul').text()).not.toContain('invoicing.serviceFee')
    expect(wrapper.text()).not.toContain('invoicing.rules')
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

  // Historical orders may lack a recorded payment subject or plan display name.
  // The selected list then identifies the original purchase category instead of labeling every source as an invoice service fee.
  it.each(['balance', 'subscription'] as const)(
    'labels a legacy %s source by purchase category',
    async (orderType) => {
      const order = { ...selectedOrder(1), order_type: orderType, product_name: undefined }
      const wrapper = mount(InvoiceApplication, { props: { orders: [order] }, global: { stubs } })
      await flushPromises()
      const sources = wrapper.get('ul')
      expect(sources.text()).toContain(
        orderType === 'balance' ? 'payment.admin.balanceOrder' : 'payment.admin.subscriptionOrder',
      )
      expect(sources.text()).not.toContain('invoicing.serviceFee')
    },
  )

  // Buyer requests initially render compact rows without fees, tax or private billing details.
  // Their state-specific actions remain available, and selecting details opens only that request's shared invoice preview.
  it.each(['pending', 'issued', 'awaiting_payment'])(
    'shows a compact %s buyer row with invoice details available on demand',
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
      const record = wrapper.get('[data-testid="invoice-row-1"]')
      expect(record.text()).toContain('Fixture company')
      expect(record.text()).toContain('190.00')
      expect(record.text()).not.toContain('152.00')
      expect(record.text()).not.toContain('38.00')
      expect(record.text()).not.toContain('buyer@example.com')
      expect(record.text()).not.toContain('91310000123456789A')
      expect(wrapper.find('[data-testid="invoice-preview"]').exists()).toBe(false)
      expect(record.text()).not.toContain('#1')
      expect(record.text()).not.toContain('1024')
      expect(record.text()).not.toContain('invoicing.orderIds')
      expect(record.text()).not.toContain('invoicing.feeOrder')
      expect(record.text().includes('invoicing.download')).toBe(status === 'issued')
      expect(record.text().includes('invoicing.continuePayment')).toBe(
        status === 'awaiting_payment',
      )
      const columns = wrapper.findComponent({ name: 'DataTable' }).props('columns')
      expect(columns.map((column: { key: string }) => column.key)).toEqual([
        'created_at',
        'title',
        'total',
        'status',
        'actions',
      ])
      await record
        .findAll('button')
        .find((button) => button.text() === 'invoicing.viewDetails')!
        .trigger('click')
      const preview = wrapper.get('[data-testid="invoice-preview"]')
      expect(preview.text()).toContain('Fixture company')
      expect(preview.text()).toContain('91310000123456789A')
      expect(preview.text()).toContain('184.47')
      expect(preview.text()).toContain('5.53')
      expect(wrapper.text()).toContain('buyer@example.com')
      expect(wrapper.findComponent({ name: 'BaseDialog' }).attributes('z-index')).toBe(
        String(Z_INDEX.MODAL_NESTED),
      )
      await wrapper
        .findAll('button')
        .find((button) => button.text() === 'common.close')!
        .trigger('click')
      expect(wrapper.find('[data-testid="invoice-preview"]').exists()).toBe(false)
      expect(record.text()).toContain('Fixture company')
    },
  )

  // Multiple requests must remain a short summary list instead of mounting one preview each.
  // Opening one request keeps the others closed, and dismissing it preserves the current pagination before loading the next page.
  it('keeps multiple requests compact and preserves paging around a selected detail', async () => {
    list.mockResolvedValueOnce({
      data: {
        items: [pendingInvoice, { ...pendingInvoice, id: 13, title: 'Second company', total: 190 }],
        total: 21,
      },
    })
    const wrapper = mount(InvoiceRecordsPanel, { global: { stubs } })
    await flushPromises()
    expect(wrapper.findAll('[data-testid^="invoice-row-"]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="invoice-preview"]').exists()).toBe(false)
    await wrapper.get('[data-testid="invoice-row-13"] button').trigger('click')
    expect(wrapper.findAll('[data-testid="invoice-preview"]')).toHaveLength(1)
    const preview = wrapper.get('[data-testid="invoice-preview"]')
    expect(preview.text()).toContain('Second company')
    expect(preview.text()).not.toContain('Fixture company')
    expect(wrapper.findComponent({ name: 'Pagination' }).props('page')).toBe(1)
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'common.close')!
      .trigger('click')
    list.mockResolvedValueOnce({
      data: { items: [{ ...pendingInvoice, id: 14, title: 'Next page company' }], total: 21 },
    })
    await wrapper.get('[data-testid="next-invoice-page"]').trigger('click')
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith(false, 2)
    expect(wrapper.findComponent({ name: 'Pagination' }).props('page')).toBe(2)
    expect(wrapper.text()).toContain('Next page company')
    expect(wrapper.find('[data-testid="invoice-preview"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Second company')
  })

  // Removing a source changes the authoritative quote without discarding the applicant's draft.
  // The form cannot submit the old total while the new source set is being priced.
  it('requotes removed orders and keeps billing details in the application page', async () => {
    const wrapper = mount(InvoiceApplication, {
      props: { orders: [selectedOrder(1), selectedOrder(2)] },
      global: { stubs },
    })
    await flushPromises()
    await wrapper.get('#invoice-title').setValue('Retained company')
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.removeOrder')!
      .trigger('click')
    expect(wrapper.emitted('remove')).toEqual([[1]])
    let finishQuote!: (value: unknown) => void
    quote.mockReturnValueOnce(
      new Promise((resolve) => {
        finishQuote = resolve
      }),
    )
    await wrapper.setProps({ orders: [selectedOrder(2)] })
    expect(wrapper.get('button[form="invoice-application"]').attributes('disabled')).toBeDefined()
    expect(quote).toHaveBeenLastCalledWith([2])
    finishQuote({ data: { count: 1, amount: 152, service_fee: 38, total: 190 } })
    await flushPromises()
    expect(wrapper.text()).toContain('190.00')
    expect((wrapper.get('#invoice-title').element as HTMLInputElement).value).toBe(
      'Retained company',
    )
    expect(wrapper.findAll('li')).toHaveLength(1)
    expect(wrapper.text()).toContain('trade-2')
    expect(wrapper.text()).not.toContain('trade-1')
    await wrapper.setProps({ orders: [{ ...selectedOrder(2), pay_amount: 99.99 }] })
    expect(wrapper.text()).toContain('invoicing.shortfall')
    expect(wrapper.text()).not.toContain('190.00')
    expect(wrapper.findComponent({ name: 'PaymentMethodSelector' }).exists()).toBe(false)
    expect(wrapper.get('button[form="invoice-application"]').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit')
    expect(create).not.toHaveBeenCalled()
    await wrapper.setProps({ orders: [] })
    expect(wrapper.text()).toContain('invoicing.noSelectedOrders')
    expect(wrapper.get('button[form="invoice-application"]').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit')
    expect(create).not.toHaveBeenCalled()
  })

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
    const wrapper = mount(InvoiceApplication, {
      props: { orders: [selectedOrder(1)] },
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
    const wrapper = mount(InvoiceApplication, {
      props: { orders: [selectedOrder(1)] },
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
    const wrapper = mount(InvoiceApplication, {
      props: { orders: [selectedOrder(1)] },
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

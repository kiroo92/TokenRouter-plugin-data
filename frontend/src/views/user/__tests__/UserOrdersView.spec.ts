import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { PaymentOrder } from '@/api/payment.types'
import UserOrdersView from '../UserOrdersView.vue'

// UserOrdersView.spec.ts checks buyer refund eligibility and the amounts shown
// when a refund is requested. API fixtures provide different purchase kinds,
// states, and provider eligibility while mounted action slots exercise the page's
// actual selection, confirmation, and balance-display behavior.

enableAutoUnmount(afterEach)

// API replacements keep order loading and refund submission observable without
// contacting a payment provider or changing an account's stored balance.
const { getMyOrders, getRefundEligibleProviders, requestRefund, quoteInvoices, getConfig } =
  vi.hoisted(() => ({
    getMyOrders: vi.fn(),
    getRefundEligibleProviders: vi.fn(),
    requestRefund: vi.fn(),
    quoteInvoices: vi.fn(),
    getConfig: vi.fn(),
  }))

vi.mock('@/api/invoices', () => ({ invoicesAPI: { quote: quoteInvoices } }))

vi.mock('@/api/payment', () => ({
  paymentAPI: { getMyOrders, getRefundEligibleProviders, requestRefund, getConfig },
}))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }),
}))
// The email link query must wait for the buyer's access decision before
// mounting invoice history, even when an account opens the address directly.
const query: { invoice?: string } = {}
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), currentRoute: { value: { query } } }),
}))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/composables/useBalanceDisplay', () => ({
  useBalanceDisplay: () => ({
    formatBalanceAmount: (amount: number) => `Credits ${amount.toFixed(2)}`,
  }),
}))

// orderFixture returns a completed balance order with an eligible provider.
// Overrides independently replace purchase kind, state, provider identity, or
// recorded monetary units for each mounted scenario while keeping the remaining defaults.
function orderFixture(overrides: Partial<PaymentOrder> = {}): PaymentOrder {
  return {
    id: 42,
    user_id: 7,
    amount: 100,
    pay_amount: 20,
    currency: 'CNY',
    fee_rate: 0,
    fee_fixed: 0,
    fee_rate_amount: 0,
    fee_amount: 0,
    payment_type: 'alipay',
    out_trade_no: 'order-42',
    status: 'COMPLETED',
    order_type: 'balance',
    provider_instance_id: 'eligible',
    created_at: '2026-10-22T00:00:00Z',
    expires_at: '2026-10-22T00:30:00Z',
    refund_amount: 0,
    ...overrides,
  }
}

// mountView exposes the production page's action and dialog slots. Child stubs
// preserve row identities and confirmation controls while excluding unrelated layout behavior.
function mountView() {
  return mount(UserOrdersView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template:
            '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>',
        },
        OrderTable: {
          name: 'OrderTable',
          props: ['orders', 'selectedOrderIds', 'invoiceSelection'],
          template:
            '<div><div v-for="row in orders" :key="row.id"><button v-if="invoiceSelection" :data-testid="`invoice-${row.id}`" @click="$emit(\'toggleInvoice\', row)">select</button><slot name="actions" :row="row" /></div></div>',
        },
        BaseDialog: {
          props: ['show'],
          template: '<div v-if="show" data-testid="dialog"><slot /><slot name="footer" /></div>',
        },
        Pagination: {
          props: ['page'],
          template:
            '<button data-testid="next-page" @click="$emit(\'update:page\', page + 1)">next</button>',
        },
        InvoiceApplication: {
          name: 'InvoiceApplication',
          props: ['orders'],
          template:
            '<div data-testid="invoice-application-page"><button @click="$emit(\'close\')">back</button></div>',
        },
        InvoiceRecordsPanel: {
          name: 'InvoiceRecordsPanel',
          template: '<div data-testid="invoice-history-page" />',
        },
        Select: true,
        Icon: true,
      },
    },
  })
}

describe('UserOrdersView refund actions', () => {
  beforeEach(() => {
    delete query.invoice
    getConfig.mockReset().mockResolvedValue({ data: { invoice_enabled: true } })
    getMyOrders.mockReset().mockResolvedValue({ data: { items: [orderFixture()], total: 1 } })
    getRefundEligibleProviders
      .mockReset()
      .mockResolvedValue({ data: { provider_instance_ids: ['eligible'] } })
    requestRefund.mockReset().mockResolvedValue({ data: {} })
    quoteInvoices
      .mockReset()
      .mockResolvedValue({ data: { count: 1, amount: 152, service_fee: 38, total: 190 } })
  })

  // An administrator disables new invoice applications while earlier documents remain valid.
  // The buyer loses selection and application controls but keeps the history entry for downloads.
  it('hides new applications while retaining existing invoice records when disabled', async () => {
    getConfig.mockResolvedValue({ data: { invoice_enabled: false } })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).not.toContain('invoicing.apply')
    expect(wrapper.find('[data-testid="invoice-42"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('invoicing.records')
    expect(quoteInvoices).not.toHaveBeenCalled()
  })

  // An invoice email link must not reveal history during configuration loading.
  // A denied account retains ordinary orders without any manual invoicing controls.
  it('hides all invoice controls and rejects history deep links for excluded buyers', async () => {
    query.invoice = '1'
    getConfig.mockResolvedValue({ data: { invoice_visible: false, invoice_enabled: false } })
    const wrapper = mountView()
    expect(wrapper.find('[data-testid="invoice-history-page"]').exists()).toBe(false)
    await flushPromises()
    expect(wrapper.find('[data-testid="invoice-history-page"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('invoicing.records')
    expect(wrapper.text()).not.toContain('invoicing.oneClick')
    expect(wrapper.text()).not.toContain('invoicing.chooseOrders')
    expect(wrapper.text()).toContain('payment.orders.requestRefund')
  })

  // A buyer may have paid less than the minimum even when credited more.
  // Bulk selection retains the purchase and displays a shortfall without requesting a fee.
  it('keeps an insufficient one-click selection out of checkout', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.oneClick')!
      .trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('invoicing.shortfall')
    expect(wrapper.find('[data-testid="invoice-application-page"]').exists()).toBe(false)
    expect(quoteInvoices).not.toHaveBeenCalled()
  })

  // One-click application must collect more than the ordinary visible page before opening its form.
  // The invoice page receives eligible source rows from both server pages, and returning shows the filtered selection mode.
  it.each([101, 201])(
    'collects eligible sources with total %s for one-click invoicing',
    async (total) => {
      const wrapper = mountView()
      await flushPromises()
      const firstPage = Array.from({ length: 100 }, (_, index) => orderFixture({ id: index + 1 }))
      const secondPage = Array.from({ length: Math.min(total - 100, 100) }, (_, index) =>
        orderFixture({ id: index + 101 }),
      )
      getMyOrders
        .mockResolvedValueOnce({ data: { items: firstPage, total } })
        .mockResolvedValueOnce({ data: { items: secondPage, total } })
        .mockResolvedValueOnce({ data: { items: firstPage.slice(0, 20), total } })
      await wrapper
        .findAll('button')
        .find((button) => button.text() === 'invoicing.oneClick')!
        .trigger('click')
      await flushPromises()
      expect(getMyOrders).toHaveBeenCalledWith({ page: 2, page_size: 100, invoice_eligible: true })
      const application = wrapper.findComponent({ name: 'InvoiceApplication' })
      expect(application.props('orders')).toHaveLength(Math.min(total, 200))
      expect(application.props('orders')[100].id).toBe(101)
      await application.get('button').trigger('click')
      expect(wrapper.findComponent({ name: 'OrderTable' }).props('invoiceSelection')).toBe(true)
    },
  )

  // Invoice records belong to the same route as order history instead of a modal overlay.
  // Switching between records and orders must preserve access when new applications are disabled.
  it('switches order and invoice records without opening a record dialog', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.records')!
      .trigger('click')
    expect(wrapper.find('[data-testid="invoice-history-page"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="dialog"]').exists()).toBe(false)
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.orderRecords')!
      .trigger('click')
    expect(wrapper.find('[data-testid="invoice-history-page"]').exists()).toBe(false)
  })

  // Completed subscriptions share refundable providers with balance orders but cannot use
  // buyer refunds. State and provider checks must continue to restrict the remaining rows.
  it.each([
    { name: 'completed balance', overrides: {}, allowed: true },
    {
      name: 'completed subscription',
      overrides: { order_type: 'subscription' as const },
      allowed: false,
    },
    { name: 'pending balance', overrides: { status: 'PENDING' as const }, allowed: false },
    {
      name: 'ineligible provider',
      overrides: { provider_instance_id: 'disabled' },
      allowed: false,
    },
    { name: 'missing provider', overrides: { provider_instance_id: undefined }, allowed: false },
  ])('matches backend refund eligibility for $name', async ({ overrides, allowed }) => {
    getMyOrders.mockResolvedValue({ data: { items: [orderFixture(overrides)], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actions = wrapper
      .findAll('button')
      .filter((button) => button.text() === 'payment.orders.requestRefund')
    expect(actions).toHaveLength(allowed ? 1 : 0)
    expect(requestRefund).not.toHaveBeenCalled()
  })

  // An eligible balance order has credited units that differ from its payment amount.
  // Opening and submitting the dialog must display those account units and send the selected order.
  it('renders the account unit and submits a trimmed refund reason', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'payment.orders.requestRefund')!
      .trigger('click')
    const dialog = wrapper.get('[data-testid="dialog"]')
    expect(dialog.text()).toContain('Credits 100.00')
    expect(dialog.text()).not.toContain('¥100.00')
    await dialog.get('textarea').setValue('  Duplicate purchase  ')
    await dialog
      .findAll('button')
      .find((button) => button.text() === 'payment.orders.requestRefund')!
      .trigger('click')
    await flushPromises()
    expect(requestRefund).toHaveBeenCalledWith(42, { reason: 'Duplicate purchase' })
    expect(wrapper.find('[data-testid="dialog"]').exists()).toBe(false)
  })

  // Monetary formatting also accepts subscription records from existing callers. A saved
  // price currency must win over payment currency, while legacy responses retain their fallback.
  it('formats subscription face amounts with their recorded price currency', async () => {
    const wrapper = mountView()
    await flushPromises()
    const page = wrapper.vm as unknown as {
      // formatOrderAmount is the production formatter exposed by the mounted setup state.
      formatOrderAmount: (amount: number, order: PaymentOrder) => string
    }
    const order = orderFixture({ order_type: 'subscription', amount: 10, amount_currency: 'USD' })
    expect(page.formatOrderAmount(10, order)).toBe('$10.00')
    expect(page.formatOrderAmount(10, { ...order, amount_currency: undefined })).toBe('¥10.00')
  })

  // Selecting a purchase on each page must retain both identities for the server quote.
  // The original page disappearing from visible rows cannot silently remove its invoice selection.
  it('retains invoice selections when paging to another order page', async () => {
    getMyOrders
      .mockResolvedValueOnce({ data: { items: [orderFixture()], total: 40 } })
      .mockResolvedValueOnce({ data: { items: [orderFixture()], total: 40 } })
      .mockResolvedValueOnce({
        data: { items: [orderFixture({ id: 43, pay_amount: 80 })], total: 40 },
      })
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.chooseOrders')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="invoice-42"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('invoicing.shortfall')
    expect(quoteInvoices).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="next-page"]').trigger('click')
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.selectPage')!
      .trigger('click')
    await flushPromises()
    expect(quoteInvoices).toHaveBeenLastCalledWith([42, 43])
  })

  // A previously invoiced purchase can still appear in the ordinary order list.
  // The page rejects its selection even if a child emits a stale or synthetic toggle event.
  it('rejects selection of an already claimed invoice source', async () => {
    getMyOrders.mockResolvedValue({
      data: { items: [orderFixture({ invoice_claimed: true })], total: 1 },
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.chooseOrders')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="invoice-42"]').trigger('click')
    await flushPromises()
    expect(quoteInvoices).not.toHaveBeenCalled()
  })

  // A purchase selected earlier can become claimed before another page refreshes it.
  // Remove that purchase from the next quote while retaining selections from other pages.
  it('removes a newly claimed source while preserving selections on other pages', async () => {
    getMyOrders
      .mockResolvedValueOnce({ data: { items: [orderFixture()], total: 40 } })
      .mockResolvedValueOnce({ data: { items: [orderFixture()], total: 40 } })
      .mockResolvedValueOnce({
        data: { items: [orderFixture({ id: 43, pay_amount: 100 })], total: 40 },
      })
      .mockResolvedValueOnce({
        data: { items: [orderFixture({ invoice_claimed: true })], total: 40 },
      })
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.chooseOrders')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="invoice-42"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="next-page"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="invoice-43"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="next-page"]').trigger('click')
    await flushPromises()
    expect(quoteInvoices).toHaveBeenLastCalledWith([43])
  })

  // A slow first quote can complete after the applicant adds another purchase.
  // Only the latest selection may publish its total or enable invoice payment controls.
  it('ignores a quote that finishes after a newer invoice selection', async () => {
    getMyOrders.mockResolvedValue({
      data: {
        items: [orderFixture({ pay_amount: 152 }), orderFixture({ id: 43, pay_amount: 456 })],
        total: 2,
      },
    })
    let first!: (value: unknown) => void
    let second!: (value: unknown) => void
    quoteInvoices
      .mockReturnValueOnce(
        new Promise((resolve) => {
          first = resolve
        }),
      )
      .mockReturnValueOnce(
        new Promise((resolve) => {
          second = resolve
        }),
      )
    const wrapper = mountView()
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'invoicing.chooseOrders')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="invoice-42"]').trigger('click')
    await wrapper.get('[data-testid="invoice-43"]').trigger('click')
    second({ data: { count: 2, amount: 608, service_fee: 55, total: 663 } })
    await flushPromises()
    first({ data: { count: 1, amount: 152, service_fee: 38, total: 190 } })
    await flushPromises()
    expect(wrapper.text()).toContain('663.00')
    expect(wrapper.text()).not.toContain('190.00')
  })
})

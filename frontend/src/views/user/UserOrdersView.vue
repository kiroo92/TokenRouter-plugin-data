<template>
  <AppLayout>
    <div
      v-if="invoiceVisible && currentView !== 'apply'"
      v-segmented
      class="segmented mb-4 self-start"
      role="group"
      :aria-label="t('invoicing.recordsNavigation')"
    >
      <button
        class="segmented-item px-3 py-1.5 text-sm"
        :class="{ 'segmented-item-active': currentView === 'orders' }"
        :aria-pressed="currentView === 'orders'"
        :disabled="oneClickLoading"
        @click="currentView = 'orders'"
        >{{ t('invoicing.orderRecords') }}</button
      >
      <button
        class="segmented-item px-3 py-1.5 text-sm"
        :class="{ 'segmented-item-active': currentView === 'invoices' }"
        :aria-pressed="currentView === 'invoices'"
        :disabled="oneClickLoading"
        @click="currentView = 'invoices'"
        >{{ t('invoicing.records') }}</button
      >
    </div>
    <TablePageLayout v-show="currentView === 'orders'">
      <!-- Place filters directly in the shared list toolbar so its spacing matches neighboring list pages. -->
      <template #filters>
        <div class="flex flex-wrap items-center gap-2">
          <Select
            v-if="!invoiceSelectionMode"
            v-model="currentFilter"
            :options="statusFilters"
            class="w-36"
            @change="fetchOrders"
          />
          <div class="flex flex-1 items-center justify-end gap-2">
            <template v-if="invoiceEnabled">
              <template v-if="!invoiceSelectionMode">
                <button
                  class="btn btn-primary"
                  :disabled="loading || oneClickLoading"
                  @click="oneClickInvoice"
                  >{{ t('invoicing.oneClick') }}</button
                >
                <button
                  class="btn btn-secondary"
                  :disabled="loading || oneClickLoading"
                  @click="enterInvoiceSelection"
                  >{{ t('invoicing.chooseOrders') }}</button
                >
              </template>
              <template v-else>
                <button class="btn btn-secondary" :disabled="loading" @click="selectInvoicePage">{{
                  t('invoicing.selectPage')
                }}</button>
                <button class="btn btn-secondary" @click="exitInvoiceSelection">{{
                  t('invoicing.exitSelection')
                }}</button>
              </template>
            </template>
            <button
              @click="fetchOrders"
              :disabled="loading"
              class="btn btn-secondary shrink-0 btn-icon"
              :title="t('common.refresh')"
            >
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button class="btn btn-primary" @click="router.push('/purchase')">
              {{ t('payment.result.backToRecharge') }}
            </button>
          </div>
        </div>
      </template>

      <template #table>
        <OrderTable
          :orders="orders"
          :loading="loading"
          :invoice-selection="invoiceEnabled && invoiceSelectionMode"
          :selected-order-ids="invoiceOrderIds"
          @toggle-invoice="toggleInvoice"
        >
          <template #actions="{ row }">
            <div class="flex items-center gap-2">
              <button
                v-if="row.status === 'PENDING'"
                @click="handleCancel(row.id)"
                class="inline-flex items-center gap-1 rounded-compact px-2 py-1 text-xs font-medium text-yellow-600 hover:bg-yellow-50 dark:text-yellow-400 dark:hover:bg-yellow-900/20"
              >
                <Icon name="x" size="sm" />
                <span>{{ t('payment.orders.cancel') }}</span>
              </button>
              <button
                v-if="canRequestRefund(row)"
                @click="openRefundDialog(row)"
                class="inline-flex items-center gap-1 rounded-compact px-2 py-1 text-xs font-medium text-purple-600 hover:bg-purple-50 dark:text-purple-400 dark:hover:bg-purple-900/20"
              >
                <Icon name="dollar" size="sm" />
                <span>{{ t('payment.orders.requestRefund') }}</span>
              </button>
              <button
                v-if="canOpenInvoice(row)"
                @click="openInvoice(row)"
                class="inline-flex items-center gap-1 rounded-compact px-2 py-1 text-xs font-medium text-gray-600 transition-colors hover:bg-surface-hover hover:text-gray-900 dark:text-dark-300 dark:hover:text-white"
              >
                <Icon name="document" size="sm" />
                <span>{{ t('payment.orders.invoice') }}</span>
              </button>
            </div>
          </template>
        </OrderTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <div v-show="currentView === 'orders'">
      <div
        v-if="invoiceSelectionMode"
        class="mt-4 rounded-surface border border-gray-200 p-4 dark:border-dark-700"
        aria-live="polite"
      >
        <div class="flex flex-wrap items-center justify-between gap-2"
          ><p class="text-sm font-medium">{{
            t('invoicing.selected', { count: selectedInvoices.size })
          }}</p
          ><button class="text-link text-sm" @click="selectedInvoices = new Map()">{{
            t('invoicing.clear')
          }}</button></div
        >
        <p v-if="shortfall > 0" class="mt-2 text-sm tabular-nums text-ink-secondary">
          {{
            selectedInvoices.size
              ? t('invoicing.shortfall', { amount: formatGatewayAmount(shortfall, 'CNY') })
              : t('invoicing.minimum')
          }}
        </p>
        <p v-else-if="invoiceQuote" class="mt-2 text-sm tabular-nums"
          >{{ t('invoicing.amount') }} {{ formatGatewayAmount(invoiceQuote.amount, 'CNY') }} ·
          {{ t('invoicing.fee') }} {{ formatGatewayAmount(invoiceQuote.service_fee, 'CNY') }} ·
          {{ t('invoicing.total') }} {{ formatGatewayAmount(invoiceQuote.total, 'CNY') }}</p
        >
        <p v-else-if="quoteLoading" class="mt-2 text-sm text-gray-500">{{ t('common.loading') }}</p>
        <div class="mt-4 flex justify-end gap-2">
          <button class="btn btn-secondary" @click="exitInvoiceSelection">{{
            t('invoicing.exitSelection')
          }}</button>
          <button
            class="btn btn-primary"
            :disabled="!invoiceQuote || quoteLoading"
            @click="currentView = 'apply'"
            >{{ t('invoicing.apply') }} ({{ selectedInvoices.size }})</button
          >
        </div>
        <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">{{
          t('invoicing.selectionHint')
        }}</p>
      </div>
    </div>
    <InvoiceApplication
      v-if="currentView === 'apply' && invoiceEnabled"
      :orders="selectedInvoiceOrders"
      @remove="removeInvoiceOrder"
      @close="currentView = 'orders'"
      @created="invoiceCreated"
      @paid="fetchOrders"
    />
    <InvoiceRecordsPanel v-if="invoiceVisible && currentView === 'invoices'" />

    <!-- Keep the selected cancellation target until confirmation succeeds or the user closes this dialog. -->
    <BaseDialog
      :show="!!cancelTargetId"
      :title="t('payment.orders.cancel')"
      width="narrow"
      @close="cancelTargetId = null"
    >
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="cancelTargetId = null">
            {{ t('common.cancel') }}
          </button>
          <button class="btn btn-danger" :disabled="actionLoading" @click="confirmCancel">
            {{ actionLoading ? t('common.processing') : t('payment.orders.cancel') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- The refund dialog holds its own selected order and requires a nonblank reason before submission. -->
    <BaseDialog
      :show="!!refundTarget"
      :title="t('payment.orders.requestRefund')"
      @close="refundTarget = null"
    >
      <div v-if="refundTarget" class="space-y-4">
        <div class="rounded-surface bg-surface-subtle p-4">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderId') }}</span>
            <span class="font-mono text-gray-900 dark:text-white">#{{ refundTarget.id }}</span>
          </div>
          <div class="mt-2 flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.amount') }}</span>
            <span class="text-gray-900 dark:text-white">{{
              formatOrderAmount(refundTarget.amount, refundTarget)
            }}</span>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.refundReason') }}</label>
          <textarea
            v-model="refundReason"
            rows="3"
            class="input mt-1 w-full"
            :placeholder="t('payment.refundReasonPlaceholder')"
          />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="refundTarget = null">
            {{ t('common.cancel') }}
          </button>
          <button
            class="btn btn-primary"
            :disabled="actionLoading || !refundReason.trim()"
            @click="confirmRefund"
          >
            {{ actionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { vSegmented } from '@/directives/segmented'
import { useAppStore } from '@/stores'
import { useBalanceDisplay } from '@/composables/useBalanceDisplay'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { PaymentOrder } from '@/api/payment.types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import { formatPaymentAmount } from '@/utils/payment/currency'
import { invoicesAPI, type InvoiceQuote } from '@/api/invoices'
import { invoiceShortfall, isInvoiceEligible, MAX_INVOICE_ORDERS } from '@/utils/payment/invoices'
import InvoiceApplication from '@/components/payment/InvoiceApplication.vue'
import InvoiceRecordsPanel from '@/components/payment/InvoiceRecordsPanel.vue'

// UserOrdersView.vue coordinates the current user's order list and its available
// cancellation, refund, and invoice actions. Invoice source selections retain
// copied purchases across pages, while versioned server quotes prevent stale
// selection totals from enabling the application page. Status filters and pagination feed
// the list request, while order type, completion state, and a separately loaded
// provider set control refund button visibility. Cancellation and refund targets
// remain page-local until their request succeeds or the corresponding dialog closes.
//
// List loading and mutation loading use separate flags. Successful mutations
// close their dialog and await a list refresh, whose errors are reported through
// the normal list path. Stripe document requests select the first available document URL
// and open it in a separate browsing context. List generations reject results
// from older filters or selection modes. Bulk selection reads eligible pages
// before opening the application; order history and invoice history share this
// route, while application state remains local until checkout creates its payment.

// Page services provide translated labels, navigation, feedback, and the account's
// selected balance display unit for balance-type order amounts.
const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const { formatBalanceAmount } = useBalanceDisplay()

// Loading flags independently indicate list requests and order actions, allowing
// the toolbar and confirmation controls to use their existing disabled states.
const loading = ref(false)
const actionLoading = ref(false)
// List results, provider eligibility, and the selected status determine the
// visible rows and the refund actions offered for those rows.
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const currentFilter = ref('')
// Dialog targets retain the chosen order or identifier; each refund selection
// starts with an empty reason before the user confirms the request.
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
// pagination retains the requested page size and backend total for the shared
// pager; changing page size restarts the table at its first page.
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

// Invoice selections retain copied row observations across pagination while the
// server owns the quote. Each selection replacement invalidates older quote results.
const selectedInvoices = ref(new Map<number, PaymentOrder>())
const invoiceOrderIds = computed(() => Array.from(selectedInvoices.value.keys()))
const invoiceQuote = ref<InvoiceQuote | null>(null)
const quoteLoading = ref(false)
// View selection keeps orders and history on the same route; application return
// preserves the selected purchases and current order page until submission succeeds.
const currentView = ref<'orders' | 'invoices' | 'apply'>('orders')
const invoiceSelectionMode = ref(false)
const oneClickLoading = ref(false)
// Each request family owns a generation; stale ordinary-page reads cannot replace
// eligible pages, and stale bulk reads cannot reopen an application after unmount.
let orderListGeneration = 0
let oneClickGeneration = 0
const selectedInvoiceOrders = computed(() => Array.from(selectedInvoices.value.values()))
const shortfall = computed(() => invoiceShortfall(selectedInvoiceOrders.value))
// Hide all invoice views until this account's permission is known. The application
// switch can disable new quotes while retaining the admitted buyer's history.
const invoiceVisible = ref(false)
const invoiceEnabled = ref(false)
let invoiceQuoteGeneration = 0

// toggleInvoice changes one eligible source while preserving selections from other
// pages. Only explicit invoice selection mode accepts toggles, and rows already
// claimed or refunded are rejected even if a child emits an old observation.
// Each replacement publishes a new map so the quote watcher discards the previous
// selection's price. The server's two-hundred-source limit applies across every
// selected page; reaching it leaves the previous selection intact and reports the
// limit rather than silently dropping an earlier purchase.
function toggleInvoice(order: PaymentOrder) {
  if (!invoiceEnabled.value || !invoiceSelectionMode.value || !isInvoiceEligible(order)) return
  const next = new Map(selectedInvoices.value)
  if (next.has(order.id)) next.delete(order.id)
  else if (next.size < MAX_INVOICE_ORDERS) next.set(order.id, { ...order })
  else {
    appStore.showError(t('invoicing.selectionLimit'))
    return
  }
  selectedInvoices.value = next
}

// enterInvoiceSelection resets the page before asking for eligible purchases only.
// Status filters remain saved for ordinary browsing but cannot hide available invoice sources.
function enterInvoiceSelection() {
  invoiceSelectionMode.value = true
  pagination.page = 1
  void fetchOrders()
}

// exitInvoiceSelection returns to the ordinary order list and clears its selection.
// Incrementing the bulk generation prevents an unfinished one-click request from reopening the application afterwards.
function exitInvoiceSelection() {
  oneClickGeneration++
  oneClickLoading.value = false
  invoiceSelectionMode.value = false
  selectedInvoices.value = new Map()
  pagination.page = 1
  void fetchOrders()
}

// selectInvoicePage adds eligible visible rows without losing selections from other
// pages. Existing identities remain unique because the selection is keyed by order
// ID, and the complete map is replaced once so the quote watcher observes one
// updated source set. The server limit applies to the combined selection rather
// than each page; when it is reached, remaining purchases stay available for a
// later application instead of displacing sources selected on another page.
function selectInvoicePage() {
  const next = new Map(selectedInvoices.value)
  for (const order of orders.value) {
    if (isInvoiceEligible(order) && next.size < MAX_INVOICE_ORDERS) next.set(order.id, { ...order })
  }
  selectedInvoices.value = next
  if (orders.value.some((order) => isInvoiceEligible(order) && !next.has(order.id))) {
    appStore.showError(t('invoicing.selectionLimit'))
  }
}

// removeInvoiceOrder removes one source from the application and triggers a new server quote.
function removeInvoiceOrder(id: number) {
  const next = new Map(selectedInvoices.value)
  next.delete(id)
  selectedInvoices.value = next
}

// oneClickInvoice loads eligible purchases across pages before opening the application.
// It uses the server's filtered count instead of the currently visible order page,
// and caps one request at the existing two-hundred-source checkout limit. Bulk reads
// publish their selection only after every requested page succeeds, preserving an
// existing selection on failure. Exiting selection or leaving this page invalidates
// the generation so late results cannot reopen the form or replace another selection.
async function oneClickInvoice() {
  if (oneClickLoading.value || !invoiceEnabled.value) return
  const generation = ++oneClickGeneration
  oneClickLoading.value = true
  try {
    const selected = new Map<number, PaymentOrder>()
    // The order endpoint caps each response at one hundred rows.
    const pageSize = 100
    let page = 1
    let total = 0
    do {
      const result = await paymentAPI.getMyOrders({
        page,
        page_size: pageSize,
        invoice_eligible: true,
      })
      if (generation !== oneClickGeneration) return
      total = result.data.total
      for (const order of result.data.items || []) {
        if (isInvoiceEligible(order) && selected.size < MAX_INVOICE_ORDERS)
          selected.set(order.id, { ...order })
      }
      if (!result.data.items?.length) break
      page++
    } while ((page - 1) * pageSize < total && selected.size < MAX_INVOICE_ORDERS)
    if (!selected.size) {
      appStore.showError(t('invoicing.noEligibleOrders'))
      return
    }
    selectedInvoices.value = selected
    invoiceSelectionMode.value = true
    pagination.page = 1
    void fetchOrders()
    // Leave smaller purchases selected in the list. The inline shortfall explains
    // why opening checkout would fail without losing the collected sources.
    if (shortfall.value === 0) currentView.value = 'apply'
    if (total > MAX_INVOICE_ORDERS) appStore.showError(t('invoicing.selectionLimit'))
  } catch (error) {
    if (generation === oneClickGeneration)
      appStore.showError(
        extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
      )
  } finally {
    if (generation === oneClickGeneration) oneClickLoading.value = false
  }
}

// loadInvoiceQuote publishes totals only for the latest source selection.
// Earlier requests can finish after later selections, so their results and
// loading changes are discarded; failures clear the quote and disable payment.
// Every selection change removes the previous price before requesting another,
// including deselection across pages. Unmount increments the same generation so
// navigation cannot publish an earlier account's pending quote into this page's
// controls. Small purchases remain selectable across pages. Only a selection
// meeting the combined minimum requests an authoritative fee and total.
async function loadInvoiceQuote() {
  const generation = ++invoiceQuoteGeneration
  invoiceQuote.value = null
  quoteLoading.value = shortfall.value === 0 && invoiceOrderIds.value.length > 0
  if (!quoteLoading.value) return
  try {
    const result = await invoicesAPI.quote(invoiceOrderIds.value)
    if (generation === invoiceQuoteGeneration) invoiceQuote.value = result.data
  } catch (error) {
    if (generation === invoiceQuoteGeneration)
      appStore.showError(
        extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
      )
  } finally {
    if (generation === invoiceQuoteGeneration) quoteLoading.value = false
  }
}

// invoiceCreated clears submitted source selections and refreshes the order list.
function invoiceCreated() {
  invoiceSelectionMode.value = false
  selectedInvoices.value = new Map()
  void fetchOrders()
}

// loadInvoiceSettings admits invoice views only after the buyer configuration
// arrives. A disabled application switch preserves authorized history. Email
// links cannot mount the records panel before the visibility decision succeeds.
async function loadInvoiceSettings() {
  try {
    const result = await paymentAPI.getConfig()
    // Older responses omit the membership decision. They have no allowlist and
    // continue to offer history even when the application switch is off.
    invoiceVisible.value = result.data.invoice_visible !== false
    invoiceEnabled.value = invoiceVisible.value && result.data.invoice_enabled !== false
    if (invoiceVisible.value && router.currentRoute?.value.query.invoice)
      currentView.value = 'invoices'
  } catch (error) {
    appStore.showError(
      extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
    )
  }
}

watch(invoiceOrderIds, loadInvoiceQuote)
// Reject pending quote results after navigation so the next page instance owns
// its selection and cannot inherit an obsolete response from this invoice list.
onBeforeUnmount(() => {
  invoiceQuoteGeneration++
  orderListGeneration++
  oneClickGeneration++
})

// statusFilters rebuilds translated status choices without changing their API
// values; the empty selection omits the status constraint from list requests.
const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'PROCESSING', label: t('payment.status.processing') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

// fetchOrders loads the selected page and status into the visible table.
// Failures keep existing rows and report an error. Each generation owns its
// loading result, so late reads from ordinary browsing cannot replace a filtered
// selection page after the buyer enters or exits invoice selection mode.
// Refreshed ineligible purchases leave the selection, while purchases on other
// pages remain selected until a later observation or server quote rejects them.
// Replacing the selection triggers its quote watcher, which discards the previous
// price before requesting fresh totals, so a claimed purchase cannot keep its
// earlier quote available for opening an invoice application.
async function fetchOrders() {
  const generation = ++orderListGeneration
  loading.value = true
  try {
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: invoiceSelectionMode.value ? undefined : currentFilter.value || undefined,
      invoice_eligible: invoiceSelectionMode.value || undefined,
    })
    if (generation !== orderListGeneration) return
    orders.value = res.data.items || []
    pagination.total = res.data.total || 0
    // Reconcile only rows observed on this page; clearing unseen IDs would lose
    // legitimate invoice selections retained from earlier pages.
    const ineligible = orders.value.filter(
      (order) => selectedInvoices.value.has(order.id) && !isInvoiceEligible(order),
    )
    if (ineligible.length) {
      const next = new Map(selectedInvoices.value)
      for (const order of ineligible) next.delete(order.id)
      selectedInvoices.value = next
    }
  } catch (err: unknown) {
    if (generation === orderListGeneration)
      appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    if (generation === orderListGeneration) loading.value = false
  }
}

// handlePageChange selects the requested page and starts its order reload.
function handlePageChange(page: number) {
  pagination.page = page
  fetchOrders()
}
// handlePageSizeChange resets pagination before requesting orders with the new size.
function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  fetchOrders()
}

// handleCancel selects an order for the cancellation confirmation dialog.
function handleCancel(orderId: number) {
  cancelTargetId.value = orderId
}

// confirmCancel submits the currently selected order for cancellation.
// Success closes the dialog and refreshes rows; failure retains the target for
// retry. The action loading flag spans the mutation and awaited refresh.
async function confirmCancel() {
  if (!cancelTargetId.value) return
  actionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelTargetId.value)
    appStore.showSuccess(t('common.success'))
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

// openRefundDialog selects an order and clears the previous refund reason.
function openRefundDialog(order: PaymentOrder) {
  refundTarget.value = order
  refundReason.value = ''
}

// formatOrderAmount applies the account display unit to balance-type orders.
// Subscription quantities use their saved price currency, with the payment
// currency retained for historical responses that lack a separate price unit.
function formatOrderAmount(amount: number, order: PaymentOrder): string {
  return order.order_type === 'balance'
    ? formatBalanceAmount(amount, { fractionDigits: 2 })
    : formatGatewayAmount(amount, order.amount_currency || order.currency)
}

// formatGatewayAmount delegates currency fallback and precision to the payment formatter.
function formatGatewayAmount(amount: number, currency?: string | null): string {
  return formatPaymentAmount(amount, currency)
}

// confirmRefund sends a trimmed reason for the selected refund target.
// Empty reasons do nothing. Success clears the dialog and reloads orders, while
// a failed request retains its target and reason for retry.
async function confirmRefund() {
  if (!refundTarget.value || !refundReason.value.trim()) return
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundTarget.value.id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

// canRequestRefund exposes refunds for completed balance orders from eligible providers.
// The order-type restriction follows the backend refund rule. Missing provider
// identity or an unavailable eligibility response leaves the action hidden.
function canRequestRefund(order: PaymentOrder): boolean {
  if (order.order_type !== 'balance') return false
  if (order.status !== 'COMPLETED') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

// canOpenInvoice limits document actions to Stripe orders in accepted paid states.
// The check trims the payment type but retains its case-sensitive comparison and
// includes both fully refunded and partially refunded order statuses.
function canOpenInvoice(order: PaymentOrder): boolean {
  if ((order.payment_type || '').trim() !== 'stripe') return false
  return ['PAID', 'RECHARGING', 'COMPLETED', 'PARTIALLY_REFUNDED', 'REFUNDED'].includes(
    order.status,
  )
}

// openInvoice fetches the order's document and opens its first available URL.
// Selection prefers the general URL, hosted invoice, PDF, then receipt. Missing
// documents and request failures show translated feedback and release action loading.
async function openInvoice(order: PaymentOrder) {
  actionLoading.value = true
  try {
    const res = await paymentAPI.getOrderInvoice(order.id)
    const doc = res.data
    const url = doc.url || doc.hosted_invoice_url || doc.invoice_pdf || doc.receipt_url
    if (!url) {
      appStore.showError(t('payment.errors.PAYMENT_DOCUMENT_NOT_FOUND'))
      return
    }
    window.open(url, '_blank', 'noopener,noreferrer')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

// loadRefundEligibility fills the provider-ID set used to show refund actions.
// Failed reads preserve the current set; on the initial load that set is empty,
// so no refund button appears without a successful eligibility response.
async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch {
    // Keep existing eligibility when loading fails; the initial empty set hides
    // refund actions until a successful response identifies supported providers.
  }
}

// Load the table and eligibility independently so either response can become
// visible without waiting for the other request to finish.
onMounted(() => {
  void loadInvoiceSettings()
  fetchOrders()
  loadRefundEligibility()
})
</script>

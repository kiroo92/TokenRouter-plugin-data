<template>
  <section class="mx-auto w-full max-w-3xl space-y-6">
    <header class="flex flex-wrap items-center gap-4">
      <button class="btn btn-secondary" :disabled="submitting" @click="close">{{
        t('invoicing.backToOrders')
      }}</button>
      <h2 class="text-lg font-semibold">{{ t('invoicing.apply') }}</h2>
    </header>
    <PaymentStatusPanel
      v-if="payment"
      :order-id="payment.order_id"
      :amount="payment.amount"
      :pay-amount="payment.pay_amount"
      :qr-code="payment.qr_code || ''"
      :expires-at="payment.expires_at"
      :payment-type="payment.payment_type || form.payment_type"
      :out-trade-no="payment.out_trade_no"
      :pay-url="payment.pay_url"
      order-type="service_fee"
      currency="CNY"
      @success="emit('paid')"
      @done="close"
    />
    <form v-else id="invoice-application" class="space-y-4" @submit.prevent="submit">
      <div v-if="quote" class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <dl class="space-y-2 text-sm">
          <div class="flex justify-between gap-4"
            ><dt>{{ t('invoicing.amount') }}</dt
            ><dd>{{ money(quote.amount) }}</dd></div
          >
          <div class="flex justify-between gap-4"
            ><dt>{{ t('invoicing.fee') }}</dt
            ><dd>{{ money(quote.service_fee) }}</dd></div
          >
          <div
            class="flex justify-between gap-4 border-t border-gray-200 pt-2 font-semibold dark:border-dark-700"
            ><dt>{{ t('invoicing.total') }}</dt
            ><dd class="text-primary-600 dark:text-primary-500">{{ money(quote.total) }}</dd></div
          >
        </dl>
        <p class="mt-4 text-xs text-gray-500 dark:text-dark-400">{{
          t('invoicing.totalHint', { amount: money(quote.total) })
        }}</p>
      </div>
      <section class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="mb-4 text-sm font-medium">{{
          t('invoicing.selected', { count: orders.length })
        }}</h3>
        <ul class="max-h-64 space-y-2 overflow-y-auto">
          <li
            v-for="order in orders"
            :key="order.id"
            class="flex items-center justify-between gap-4 rounded-control bg-gray-50 p-3 dark:bg-dark-800"
          >
            <div class="min-w-0">
              <p class="break-words text-sm font-medium">{{
                order.product_name ||
                t(
                  order.order_type === 'subscription'
                    ? 'payment.admin.subscriptionOrder'
                    : 'payment.admin.balanceOrder',
                )
              }}</p>
              <p class="truncate text-xs text-gray-500 dark:text-dark-400">{{
                order.out_trade_no
              }}</p>
            </div>
            <div class="flex shrink-0 items-center gap-3">
              <span class="text-sm tabular-nums">{{ money(order.pay_amount) }}</span>
              <button
                class="text-link text-sm"
                type="button"
                :disabled="submitting"
                @click="emit('remove', order.id)"
                >{{ t('invoicing.removeOrder') }}</button
              >
            </div>
          </li>
        </ul>
        <p v-if="!orders.length" class="text-sm text-gray-500 dark:text-dark-400">{{
          t('invoicing.noSelectedOrders')
        }}</p>
        <p v-else-if="shortfall > 0" role="status" class="mt-3 text-sm text-ink-secondary">
          {{ t('invoicing.shortfall', { amount: money(shortfall) }) }}
        </p>
      </section>
      <div class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="mb-4 font-medium">{{ t('invoicing.information') }}</h3>
        <div class="space-y-4">
          <div
            ><label for="invoice-tax" class="input-label">{{ t('invoicing.taxNumber') }}</label
            ><input
              id="invoice-tax"
              v-model="form.tax_number"
              class="input"
              required
              pattern="[A-Za-z0-9]{15,20}"
              maxlength="20"
              :placeholder="t('invoicing.taxPlaceholder')"
          /></div>
          <div
            ><label for="invoice-title" class="input-label">{{ t('invoicing.title') }}</label
            ><input
              id="invoice-title"
              v-model="form.title"
              class="input"
              required
              maxlength="200"
              :placeholder="t('invoicing.titlePlaceholder')"
          /></div>
          <div
            ><label for="invoice-email" class="input-label">{{ t('invoicing.email') }}</label
            ><input
              id="invoice-email"
              v-model="form.email"
              class="input"
              type="email"
              required
              maxlength="254"
              autocomplete="email"
          /></div>
          <div
            ><label for="invoice-remark" class="input-label">{{ t('invoicing.remark') }}</label
            ><textarea
              id="invoice-remark"
              v-model="form.remark"
              class="input"
              rows="3"
              maxlength="1000"
              :placeholder="t('invoicing.remarkPlaceholder')"
            />
          </div>
        </div>
      </div>
      <div v-if="quote" class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="mb-4 font-medium">{{ t('invoicing.paymentMethod') }}</h3>
        <PaymentMethodSelector
          :methods="methods"
          :selected="form.payment_type"
          @select="form.payment_type = $event"
        />
        <p v-if="!loading && !methods.length" class="text-sm text-gray-500">{{
          t('invoicing.unavailable')
        }}</p>
        <p
          v-else-if="!loading && !methods.some((method) => method.available)"
          class="text-sm text-gray-500"
          >{{ t('invoicing.amountUnavailable') }}</p
        >
      </div>
    </form>
    <div v-if="!payment">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <button
          class="btn btn-secondary"
          type="button"
          :disabled="!quote"
          @click="preview = true"
          >{{ t('invoicing.preview') }}</button
        >
        <div class="flex gap-2">
          <button class="btn btn-secondary" type="button" :disabled="submitting" @click="close">{{
            t('common.cancel')
          }}</button>
          <button
            class="btn btn-primary"
            type="submit"
            form="invoice-application"
            :disabled="loading || submitting || !quote || !selectedMethodAvailable"
            >{{
              submitting
                ? t('common.processing')
                : quote
                  ? t('invoicing.pay', { amount: money(quote.service_fee) })
                  : t('invoicing.apply')
            }}</button
          >
        </div>
      </div>
    </div>
  </section>
  <BaseDialog
    :show="preview && !!quote"
    :title="t('invoicing.previewTitle')"
    :z-index="Z_INDEX.MODAL_NESTED"
    trap-focus
    @close="preview = false"
  >
    <InvoicePreview
      v-if="quote"
      :title="form.title"
      :tax-number="form.tax_number"
      :total="quote.total"
    />
    <template #footer>
      <div class="flex justify-end">
        <button class="btn btn-secondary" type="button" @click="preview = false">{{
          t('common.close')
        }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, watch, onBeforeUnmount, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { invoicesAPI, type InvoiceQuote } from '@/api/invoices'
import { paymentAPI } from '@/api/payment'
import type { CreateOrderResult, PaymentOrder } from '@/api/payment.types'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { formatPaymentAmount } from '@/utils/payment/currency'
import { invoiceShortfall } from '@/utils/payment/invoices'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/utils/payment/paymentMethods'
import { getVisibleMethods } from '@/utils/payment/paymentFlow'
import { Z_INDEX } from '@/constants/overlay'
import { extractI18nErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PaymentMethodSelector, { type PaymentMethodOption } from './PaymentMethodSelector.vue'
import PaymentStatusPanel from './PaymentStatusPanel.vue'
import InvoicePreview from './InvoicePreview.vue'

// InvoiceApplication.vue collects invoice identity and initiates its dedicated
// service payment. A server quote supplies the fee and final invoice amount, while
// available CNY wallet methods reuse the ordinary payment selector and waiting
// panel. The parent supplies its selected source orders and handles removal events.
// Source rows show their saved purchase names, with a translated category for
// legacy records that contain no display name; invoice item naming remains separate.
//
// Removing an order invalidates the displayed quote before loading a replacement.
// Closing or unmounting prevents stale responses from publishing into another
// form. Submission retains a committed payment on success and switches to its
// status panel without issuing another request. The page disables its return
// action during submission so the buyer can observe the resulting service order;
// the application remains available in invoice records after leaving this page.
// The nested preview retains the application draft and splits its inclusive face
// amount at three percent for display without changing the server service charge.

// props supplies parent-owned purchases; removing one changes the next quote while
// leaving entered billing details intact. A created checkout owns its saved sources.
const props = defineProps<{
  orders: PaymentOrder[] // Parent-owned selected invoice sources.
}>()
// emit separates application creation, payment completion and dismissal so the
// parent can clear selected purchases without implying that their fee is paid.
const emit = defineEmits<{
  close: [] // Applicant returns to the order list.
  remove: [id: number] // Remove this selected source before checkout.
  created: [] // Durable application and payment were created.
  paid: [] // Service payment completed its invoice admission.
}>()

// Form services provide feedback, translated copy and the applicant's default
// email; the entered billing information remains local until an explicit submission.
const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const form = reactive({
  tax_number: '',
  title: '',
  email: auth.user?.email || '',
  remark: '',
  payment_type: '',
})
const quote = ref<InvoiceQuote | null>(null)
const methods = ref<PaymentMethodOption[]>([])
const loading = ref(true)
const submitting = ref(false)
const preview = ref(false)
const payment = ref<CreateOrderResult | null>(null)
let active = true
let quoteGeneration = 0
const orderIds = computed(() => props.orders.map((order) => order.id))
const shortfall = computed(() => invoiceShortfall(props.orders))

// selectedMethodAvailable prevents submission when the service charge falls outside
// the configured channel bounds, independently of the original orders' invoice principal.
const selectedMethodAvailable = computed(() =>
  methods.value.some((method) => method.type === form.payment_type && method.available),
)

// money formats invoice currency consistently across principal, fees and totals.
function money(value: number) {
  return formatPaymentAmount(value, 'CNY')
}

// close requests dismissal only after the current submission has finished.
function close() {
  if (!submitting.value) emit('close')
}

// load retrieves an authoritative quote and currently available CNY wallet methods.
// Results publish only for the latest source selection while this page remains
// mounted. Removing a source clears the previous quote before another request
// starts, so its price cannot authorize payment for the changed selection.
// A failed setup disables payment and retains the entered billing details.
//
// Limits responses advertise availability through method presence and may omit
// the optional boolean. Normalize aliases before filtering, then compare channel
// bounds with the service charge rather than the larger invoice principal.
// Provider fees remain zero here because the server quote already includes the
// entire service payment; copying ordinary recharge fees would show a different charge.
async function load() {
  if (payment.value) return
  const generation = ++quoteGeneration
  quote.value = null
  loading.value = true
  // Below the minimum, clear stale methods and suppress both requests until
  // the buyer selects enough purchases to receive a valid server quote.
  if (!orderIds.value.length || shortfall.value > 0) {
    methods.value = []
    loading.value = false
    return
  }
  try {
    const [priced, limits] = await Promise.all([
      invoicesAPI.quote(orderIds.value),
      paymentAPI.getLimits(),
    ])
    if (!active || generation !== quoteGeneration) return
    quote.value = priced.data
    methods.value = Object.entries(getVisibleMethods(limits.data.methods))
      .filter(
        ([type, method]) =>
          (isBuiltInAlipayMethod(type) || isBuiltInWxpayMethod(type)) &&
          method.available !== false &&
          (method.currency || 'CNY') === 'CNY',
      )
      .map(([type, method]) => ({
        type,
        display_name: method.display_name,
        available: !(
          method.single_min > priced.data.service_fee ||
          (method.single_max > 0 && method.single_max < priced.data.service_fee)
        ),
        fee_fixed: 0,
        fee_rate: 0,
      }))
    if (!selectedMethodAvailable.value)
      form.payment_type = methods.value.find((method) => method.available)?.type || ''
  } catch (error) {
    if (active && generation === quoteGeneration)
      app.showError(
        extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
      )
  } finally {
    if (active && generation === quoteGeneration) loading.value = false
  }
}

// submit creates one invoice service checkout after native form validation succeeds.
// The backend recomputes selection totals and atomically claims its source orders.
// A successful response switches to the existing waiting panel; failed requests
// keep applicant details so the buyer can review records before another attempt.
async function submit() {
  if (submitting.value || !quote.value || !selectedMethodAvailable.value) return
  submitting.value = true
  try {
    const result = await invoicesAPI.create({
      ...form,
      order_ids: orderIds.value,
      return_url: `${window.location.origin}/payment/result`,
    })
    payment.value = result.data
    emit('created')
  } catch (error) {
    app.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')))
  } finally {
    submitting.value = false
  }
}

watch(orderIds, load, { immediate: true })
// Discard late setup responses after closing; requests do not own state in the
// next page instance, even when they complete after that instance has mounted.
onBeforeUnmount(() => {
  active = false
  quoteGeneration++
})
</script>

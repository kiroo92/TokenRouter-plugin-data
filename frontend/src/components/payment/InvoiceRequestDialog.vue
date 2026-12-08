<template>
  <BaseDialog
    :show="show"
    :title="t('invoicing.apply')"
    :close-on-click-outside="!submitting"
    @close="close"
  >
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
        <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">{{ t('invoicing.rules') }}</p>
      </div>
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
      <div class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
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
    <template v-if="!payment" #footer>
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
                : t('invoicing.pay', { amount: money(quote?.service_fee || 0) })
            }}</button
          >
        </div>
      </div>
    </template>
  </BaseDialog>
  <BaseDialog
    :show="preview && show && !!quote"
    :title="t('invoicing.previewTitle')"
    :z-index="Z_INDEX.MODAL_NESTED"
    trap-focus
    @close="preview = false"
  >
    <div v-if="quote" class="space-y-4" data-testid="invoice-preview">
      <h3 class="py-2 text-center text-lg font-semibold text-red-600 dark:text-red-400">{{
        t('invoicing.electronicInvoice')
      }}</h3>
      <section class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <h4 class="mb-4 text-sm font-medium">{{ t('invoicing.buyerInformation') }}</h4>
        <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('invoicing.buyerName') }}</dt>
          <dd class="break-words">{{ form.title || '—' }}</dd>
          <dt class="text-gray-500 dark:text-dark-400">{{ t('invoicing.taxNumber') }}</dt>
          <dd class="break-all">{{ form.tax_number || '—' }}</dd>
        </dl>
      </section>
      <div class="overflow-x-auto rounded-surface border border-gray-200 p-4 dark:border-dark-700">
        <table class="w-full text-sm">
          <thead class="text-xs font-medium text-gray-500 dark:text-dark-400">
            <tr>
              <th class="pb-4 text-left font-medium">{{ t('invoicing.itemName') }}</th>
              <th class="whitespace-nowrap pb-4 pl-4 text-right font-medium">{{
                t('invoicing.netAmount')
              }}</th>
              <th class="whitespace-nowrap pb-4 pl-4 text-right font-medium">{{
                t('invoicing.taxRate')
              }}</th>
              <th class="whitespace-nowrap pb-4 pl-4 text-right font-medium">{{
                t('invoicing.taxAmount')
              }}</th>
            </tr>
          </thead>
          <tbody>
            <tr class="tabular-nums">
              <td class="whitespace-nowrap">{{ t('invoicing.serviceFee') }}</td>
              <td class="whitespace-nowrap pl-4 text-right">{{ money(previewAmounts.net) }}</td>
              <td class="whitespace-nowrap pl-4 text-right">3%</td>
              <td class="whitespace-nowrap pl-4 text-right">{{ money(previewAmounts.tax) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div
        class="flex items-center justify-between gap-4 rounded-surface border border-gray-200 p-4 dark:border-dark-700"
      >
        <span class="text-sm">{{ t('invoicing.taxInclusiveTotal') }}</span>
        <strong class="text-lg tabular-nums">{{ money(quote.total) }}</strong>
      </div>
      <p class="text-center text-xs text-gray-500 dark:text-dark-400">{{
        t('invoicing.previewHint')
      }}</p>
    </div>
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
import { computed, onMounted, onBeforeUnmount, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { invoicesAPI, type InvoiceQuote } from '@/api/invoices'
import { paymentAPI } from '@/api/payment'
import type { CreateOrderResult } from '@/api/payment.types'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { formatPaymentAmount } from '@/utils/payment/currency'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/utils/payment/paymentMethods'
import { getVisibleMethods } from '@/utils/payment/paymentFlow'
import { Z_INDEX } from '@/constants/overlay'
import { extractI18nErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PaymentMethodSelector, { type PaymentMethodOption } from './PaymentMethodSelector.vue'
import PaymentStatusPanel from './PaymentStatusPanel.vue'

// InvoiceRequestDialog.vue collects invoice identity and initiates its dedicated
// service payment. A server quote supplies every displayed monetary value, while
// available CNY wallet methods reuse the ordinary payment selector and waiting
// panel. The parent mounts one dialog for one immutable selection of order IDs.
//
// Closing or unmounting invalidates asynchronous setup before it can publish a
// late quote. Submission retains a committed payment on success and switches to
// its status panel without issuing another request. The dialog prevents closure
// during submission so a buyer can observe the resulting service order, and the
// application remains visible in invoice records after the dialog is dismissed.
// The nested preview retains the application draft and splits its inclusive face
// amount at three percent for display without changing the server service charge.

// props identifies the fixed source selection owned by this dialog instance;
// the parent retains pagination selections until the service checkout is created.
const props = defineProps<{
  show: boolean // Parent-owned dialog visibility flag.
  orderIds: number[] // Selection fixed for this dialog lifetime.
}>()
// emit separates application creation, payment completion and dismissal so the
// parent can clear selected purchases without implying that their fee is paid.
const emit = defineEmits<{
  close: [] // Applicant dismissed the current dialog.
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

// selectedMethodAvailable prevents submission when the service charge falls outside
// the configured channel bounds, independently of the original orders' invoice principal.
const selectedMethodAvailable = computed(() =>
  methods.value.some((method) => method.type === form.payment_type && method.available),
)

// previewAmounts splits the inclusive face amount at the reference invoice's three
// percent rate. Round the net to cents and derive tax by subtraction so displayed
// components always add to the unchanged quoted total; this never adds a payment fee.
const previewAmounts = computed(() => {
  // The reference preview includes tax in its total.
  const cents = Math.round((quote.value?.total || 0) * 100)
  const net = Math.round((cents * 100) / 103)
  return { net: net / 100, tax: (cents - net) / 100 }
})

// money formats invoice currency consistently across principal, fees and totals.
function money(value: number) {
  return formatPaymentAmount(value, 'CNY')
}

// close requests dismissal only after the current submission has finished.
function close() {
  if (!submitting.value) emit('close')
}

// load retrieves an authoritative quote and currently available CNY wallet methods.
// Results are published only while this dialog instance remains mounted. A failed
// setup leaves payment disabled and displays the original API error for correction.
//
// Limits responses advertise availability through method presence and may omit
// the optional boolean. Normalize aliases before filtering, then compare channel
// bounds with the service charge rather than the larger invoice principal.
// Provider fees remain zero here because the server quote already includes the
// entire service payment; copying ordinary recharge fees would show a different charge.
async function load() {
  try {
    const [priced, limits] = await Promise.all([
      invoicesAPI.quote(props.orderIds),
      paymentAPI.getLimits(),
    ])
    if (!active) return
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
    form.payment_type = methods.value.find((method) => method.available)?.type || ''
  } catch (error) {
    if (active)
      app.showError(
        extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
      )
  } finally {
    if (active) loading.value = false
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
      order_ids: props.orderIds,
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

onMounted(load)
// Discard late setup responses after closing; requests do not own state in the
// next dialog instance, even when they complete after that instance has mounted.
onBeforeUnmount(() => {
  active = false
})
</script>

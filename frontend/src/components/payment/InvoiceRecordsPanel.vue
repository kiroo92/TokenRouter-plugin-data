<template>
  <TablePageLayout v-if="admin">
    <template #filters>
      <div class="flex items-center justify-between gap-2">
        <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('invoicing.managementHint') }}</p>
        <button class="btn btn-secondary" :disabled="loading" @click="load">{{
          t('common.refresh')
        }}</button>
      </div>
    </template>
    <template #table>
      <DataTable
        :columns="columns"
        :data="records"
        :loading="loading"
        column-order-storage-key="admin-invoices-column-order"
      >
        <template #cell-id="{ row }">
          <span class="font-mono text-sm">#{{ row.id }}</span>
          <p class="mt-1 text-xs text-gray-500">{{
            row.created_at ? formatOrderDateTime(row.created_at) : ''
          }}</p>
        </template>
        <template #cell-applicant="{ row }">
          <p class="font-medium">{{ row.title }}</p>
          <p class="mt-1 text-xs text-gray-500">{{ row.email }} · #{{ row.user_id }}</p>
        </template>
        <template #cell-total="{ row }">
          <p class="font-semibold tabular-nums">{{ money(row.total) }}</p>
          <p class="mt-1 text-xs text-gray-500"
            >{{ t('invoicing.fee') }} {{ money(row.service_fee) }}</p
          >
        </template>
        <template #cell-status="{ row }">
          <p>{{ t(`invoicing.status.${row.status}`) }}</p>
          <p class="mt-1 text-xs text-gray-500">{{
            t(`payment.status.${row.payment_status.toLowerCase()}`, row.payment_status)
          }}</p>
        </template>
        <template #cell-email_status="{ row }">
          <span v-if="row.status === 'issued'">{{
            t(`invoicing.delivery.${row.email_status}`)
          }}</span>
          <span v-else class="text-gray-400">—</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-wrap gap-2">
            <button class="btn btn-secondary btn-sm" :disabled="busy" @click="selectUpload(row)">{{
              t('invoicing.details')
            }}</button>
            <button
              v-if="row.status === 'pending' && row.payment_status === 'COMPLETED'"
              class="btn btn-primary btn-sm"
              :disabled="busy"
              @click="selectUpload(row)"
              >{{ t('invoicing.upload') }}</button
            >
            <button
              v-if="row.status === 'issued'"
              class="btn btn-secondary btn-sm"
              :disabled="busy"
              @click="download(row)"
              >{{ t('invoicing.download') }}</button
            >
            <button
              v-if="row.status === 'issued' && row.email_status === 'failed'"
              class="btn btn-secondary btn-sm"
              :disabled="busy"
              @click="retryEmail(row)"
              >{{ t('invoicing.retryEmail') }}</button
            >
          </div>
        </template>
      </DataTable>
    </template>
    <template #pagination>
      <Pagination :page="page" :total="total" :page-size="20" @update:page="changePage" />
    </template>
  </TablePageLayout>
  <div v-else class="space-y-4">
    <div class="flex justify-end"
      ><button class="btn btn-secondary" :disabled="loading" @click="load">{{
        t('common.refresh')
      }}</button></div
    >
    <p v-if="!loading && !records.length" class="py-8 text-center text-sm text-gray-500">{{
      t('invoicing.empty')
    }}</p>
    <article
      v-for="record in records"
      :key="record.id"
      class="rounded-surface border border-gray-200 p-4 dark:border-dark-700"
    >
      <div class="flex flex-wrap items-start justify-between gap-2">
        <div
          ><h3 class="font-medium">#{{ record.id }} · {{ record.title }}</h3
          ><p class="mt-2 text-sm text-gray-500">{{ record.email }}</p></div
        >
        <span
          class="rounded-compact bg-primary-50 px-2 py-1 text-xs text-primary-600 dark:bg-primary-500/8 dark:text-primary-500"
          >{{ t(`invoicing.status.${record.status}`) }}</span
        >
      </div>
      <dl class="mt-4 grid gap-2 text-sm sm:grid-cols-3">
        <div
          ><dt class="text-gray-500">{{ t('invoicing.amount') }}</dt
          ><dd class="mt-1 tabular-nums">{{ money(record.amount) }}</dd></div
        >
        <div
          ><dt class="text-gray-500">{{ t('invoicing.fee') }}</dt
          ><dd class="mt-1 tabular-nums">{{ money(record.service_fee) }}</dd></div
        >
        <div
          ><dt class="text-gray-500">{{ t('invoicing.total') }}</dt
          ><dd class="mt-1 font-semibold tabular-nums">{{ money(record.total) }}</dd></div
        >
      </dl>
      <p class="mt-4 text-sm">{{ t('invoicing.taxNumber') }}：{{ record.tax_number }}</p>
      <p class="mt-2 break-all text-xs text-gray-500"
        >{{ t('invoicing.orderIds') }}：{{ record.order_ids.map((id) => `#${id}`).join(', ') }}</p
      >
      <p class="mt-2 text-xs text-gray-500"
        >{{ t('invoicing.feeOrder') }}：#{{ record.fee_order_id }} ·
        {{ t(`payment.status.${record.payment_status.toLowerCase()}`, record.payment_status) }}</p
      >
      <p v-if="record.remark" class="mt-2 whitespace-pre-wrap text-sm">{{ record.remark }}</p>
      <p v-if="record.status === 'issued'" class="mt-2 text-xs text-gray-500">{{
        t(`invoicing.delivery.${record.email_status}`)
      }}</p>
      <div class="mt-4 flex flex-wrap gap-2">
        <button
          v-if="record.status === 'issued'"
          class="btn btn-secondary"
          :disabled="busy"
          @click="download(record)"
          >{{ t('invoicing.download') }}</button
        >
        <button
          v-if="
            record.status === 'awaiting_payment' &&
            ['PENDING', 'PROCESSING', 'PAID', 'RECHARGING'].includes(record.payment_status)
          "
          class="btn btn-primary"
          :disabled="busy"
          @click="continuePayment(record)"
          >{{ t('invoicing.continuePayment') }}</button
        >
      </div>
    </article>
    <PaymentStatusPanel
      v-if="payment"
      :order-id="payment.id"
      :amount="payment.amount"
      :pay-amount="payment.pay_amount"
      :qr-code="payment.qr_code || ''"
      :expires-at="payment.expires_at"
      :payment-type="payment.payment_type"
      :out-trade-no="payment.out_trade_no"
      :pay-url="payment.pay_url || ''"
      order-type="service_fee"
      currency="CNY"
      @success="load"
      @done="
        payment = null;
        load();
      "
    />
    <Pagination
      v-if="total > 20"
      :page="page"
      :total="total"
      :page-size="20"
      @update:page="changePage"
    />
  </div>
  <BaseDialog
    v-if="admin"
    :show="!!uploadTarget"
    :title="t('invoicing.details')"
    @close="!busy && (uploadTarget = null)"
  >
    <template v-if="uploadTarget">
      <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-3 text-sm">
        <dt class="text-gray-500">{{ t('invoicing.title') }}</dt
        ><dd class="break-words">{{ uploadTarget.title }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.taxNumber') }}</dt
        ><dd class="break-all">{{ uploadTarget.tax_number }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.email') }}</dt
        ><dd class="break-all">{{ uploadTarget.email }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.orderIds') }}</dt
        ><dd class="break-words">{{ uploadTarget.order_ids.map((id) => `#${id}`).join(', ') }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.amount') }}</dt
        ><dd>{{ money(uploadTarget.amount) }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.fee') }}</dt
        ><dd>{{ money(uploadTarget.service_fee) }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.total') }}</dt
        ><dd class="font-semibold">{{ money(uploadTarget.total) }}</dd>
        <dt class="text-gray-500">{{ t('invoicing.itemName') }}</dt
        ><dd>{{ t('invoicing.serviceFee') }}</dd>
        <dt v-if="uploadTarget.remark" class="text-gray-500">{{ t('invoicing.remark') }}</dt
        ><dd v-if="uploadTarget.remark" class="whitespace-pre-wrap">{{ uploadTarget.remark }}</dd>
      </dl>
      <form
        v-if="uploadTarget.status === 'pending' && uploadTarget.payment_status === 'COMPLETED'"
        :key="uploadTarget.id"
        id="invoice-issue"
        class="mt-4 space-y-4 border-t border-gray-200 pt-4 dark:border-dark-700"
        @submit.prevent="issue"
      >
        <p class="text-sm text-gray-500">{{ t('invoicing.uploadHint') }}</p>
        <input
          type="file"
          accept=".pdf,.png,.jpg,.jpeg"
          :aria-label="t('invoicing.upload')"
          required
          @change="selectFile"
        />
        <label class="flex items-start gap-2 text-sm"
          ><input v-model="confirmed" type="checkbox" class="checkbox mt-1" required /><span>{{
            t('invoicing.confirmIssue')
          }}</span></label
        >
      </form>
    </template>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button class="btn btn-secondary" :disabled="busy" @click="uploadTarget = null">{{
          t('common.close')
        }}</button>
        <button
          v-if="uploadTarget?.status === 'pending' && uploadTarget.payment_status === 'COMPLETED'"
          class="btn btn-primary"
          type="submit"
          form="invoice-issue"
          :disabled="busy || !file || !confirmed"
          >{{ t('invoicing.upload') }}</button
        >
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { saveAs } from 'file-saver'
import { invoicesAPI, type InvoiceRecord } from '@/api/invoices'
import { paymentAPI } from '@/api/payment'
import type { PaymentOrder } from '@/api/payment.types'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatPaymentAmount } from '@/utils/payment/currency'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import PaymentStatusPanel from './PaymentStatusPanel.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/table/DataTable.vue'
import type { Column } from '@/components/common/table/types'
import { formatOrderDateTime } from '@/utils/payment/orderUtils'

// InvoiceRecordsPanel.vue presents authenticated invoice history and manual
// administrator issuance in role-specific record layouts. The selected role chooses
// the endpoint; backend middleware and ownership checks independently authorize
// every list, upload and download. A failed email remains visible beside the
// already issued document and offers an explicit administrator retry.
//
// List generations discard older refresh results after pagination changes or
// unmount. File selection belongs to one application and is cleared when another
// upload target is chosen. Mutations finish by refreshing persisted state, so an
// uncertain response cannot imply that an invoice or its email was not published.

// props fixes the authenticated audience for this mounted panel and its API
// requests; switching audience requires the parent to mount another record instance.
const props = defineProps<{
  admin?: boolean // Selects guarded administrator invoice endpoints.
}>()

// Record state belongs to this mounted panel and separates list loading from
// document operations, while generation invalidates obsolete asynchronous list responses.
const { t } = useI18n()
const app = useAppStore()
const records = ref<InvoiceRecord[]>([])
const page = ref(1)
const total = ref(0)
const loading = ref(false)
const busy = ref(false)
const uploadTarget = ref<InvoiceRecord | null>(null)
const file = ref<File | null>(null)
const confirmed = ref(false)
const payment = ref<PaymentOrder | null>(null)
let generation = 0

// columns keeps administrator requests in a full-page table with stable identities,
// separate delivery state and direct actions; locale changes refresh each heading.
const columns = computed<Column[]>(() => [
  { key: 'id', label: t('invoicing.requestNumber') },
  { key: 'applicant', label: t('invoicing.buyerInformation') },
  { key: 'total', label: t('invoicing.total') },
  { key: 'status', label: t('common.status') },
  { key: 'email_status', label: t('invoicing.emailDelivery') },
  { key: 'actions', label: t('common.actions') },
])

// money formats every invoice value in its fixed CNY currency.
function money(value: number) {
  return formatPaymentAmount(value, 'CNY')
}

// load publishes only the latest requested invoice page for this mounted panel.
// Failures retain previous records and show feedback; stale completions cannot clear
// a newer loading state or overwrite the page selected by the administrator.
// The generation also changes on unmount, keeping a response from this audience
// from publishing after navigation. Each invocation captures its generation
// before dispatch; only that matching invocation may replace records, publish
// the server count, or clear the current loading indicator when it finishes.
async function load() {
  const request = ++generation
  loading.value = true
  try {
    const result = await invoicesAPI.list(props.admin, page.value)
    if (request !== generation) return
    records.value = result.data.items
    total.value = result.data.total
  } catch (error) {
    if (request === generation)
      app.showError(
        extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')),
      )
  } finally {
    if (request === generation) loading.value = false
  }
}

// changePage selects a record page before issuing its authoritative reload.
function changePage(value: number) {
  page.value = value
  void load()
}

// selectUpload clears the previous document before editing another invoice application.
function selectUpload(value: InvoiceRecord) {
  uploadTarget.value = value
  file.value = null
  confirmed.value = false
}

// selectFile retains the chosen upload and rejects oversized files before submission.
// The client limit improves immediate feedback; the authenticated upload endpoint
// independently enforces size and media type before persisting any private document.
function selectFile(event: Event) {
  const selected = (event.target as HTMLInputElement).files?.[0] || null
  // Match the server's ten MiB limit before accepting a local file; unsupported
  // sizes keep submission disabled instead of sending a document that must fail.
  file.value = selected && selected.size <= 10 * 1024 * 1024 ? selected : null
  if (selected && !file.value) app.showError(t('invoicing.uploadHint'))
}

// issue publishes the reviewed document, then refreshes its persistent delivery state.
// An issued response with failed email displays separate feedback. Errors retain
// the selected document while refreshed records reveal any already committed publication.
async function issue() {
  if (!file.value || !uploadTarget.value || !confirmed.value || busy.value) return
  busy.value = true
  try {
    const result = await invoicesAPI.issue(uploadTarget.value.id, file.value)
    if (result.data.email_status === 'failed') app.showError(t('invoicing.emailFailed'))
    else app.showSuccess(t('invoicing.issued'))
    uploadTarget.value = null
  } catch (error) {
    app.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')))
  } finally {
    busy.value = false
    await load()
  }
}

// download saves authenticated document bytes using the persisted invoice filename.
async function download(record: InvoiceRecord) {
  busy.value = true
  try {
    const result = await invoicesAPI.download(record.id, props.admin)
    saveAs(result.data, record.filename)
  } catch (error) {
    app.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')))
  } finally {
    busy.value = false
  }
}

// retryEmail requests an explicit failed-notification retry and reloads its outcome.
async function retryEmail(record: InvoiceRecord) {
  busy.value = true
  try {
    const result = await invoicesAPI.retryEmail(record.id)
    if (result.data.email_status === 'failed') app.showError(t('invoicing.emailFailed'))
    else app.showSuccess(t('common.success'))
  } catch (error) {
    app.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')))
  } finally {
    busy.value = false
    await load()
  }
}

// continuePayment restores the existing service checkout without creating another charge.
async function continuePayment(record: InvoiceRecord) {
  busy.value = true
  try {
    payment.value = (await paymentAPI.getOrder(record.fee_order_id)).data
  } catch (error) {
    app.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('invoicing.requestFailed')))
  } finally {
    busy.value = false
  }
}

onMounted(load)
// Invalidate outstanding list responses when the owning panel disappears so a
// later result cannot publish into another role's newly mounted record panel.
onBeforeUnmount(() => {
  generation++
})
</script>

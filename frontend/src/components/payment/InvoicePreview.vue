<template>
  <div class="space-y-4" data-testid="invoice-preview">
    <h3 class="py-2 text-center text-lg font-semibold text-red-600 dark:text-red-400">{{
      t('invoicing.electronicInvoice')
    }}</h3>
    <section class="rounded-surface border border-gray-200 p-4 dark:border-dark-700">
      <h4 class="mb-4 text-sm font-medium">{{ t('invoicing.buyerInformation') }}</h4>
      <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
        <dt class="text-gray-500 dark:text-dark-400">{{ t('invoicing.buyerName') }}</dt>
        <dd class="break-words">{{ title || '—' }}</dd>
        <dt class="text-gray-500 dark:text-dark-400">{{ t('invoicing.taxNumber') }}</dt>
        <dd class="break-all">{{ taxNumber || '—' }}</dd>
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
      <strong class="text-lg tabular-nums">{{ money(total) }}</strong>
    </div>
    <p class="text-center text-xs text-gray-500 dark:text-dark-400">{{
      t('invoicing.previewHint')
    }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatPaymentAmount } from '@/utils/payment/currency'

// InvoicePreview.vue renders buyer identity and a tax-inclusive service line for
// application previews and buyer history. Both surfaces use the same three-percent
// illustrative tax split, while the administrator's uploaded invoice remains the
// authoritative document and the displayed total never changes the payment charge.

// props supplies display values from either the application draft or a saved
// request; missing identity text is shown as a placeholder until the buyer enters it.
const props = defineProps<{
  title: string // Buyer company display name.
  taxNumber: string // Buyer taxpayer identification number.
  total: number // Tax-inclusive CNY face amount.
}>()

// Preview labels and amounts share one presentation across requests and saved
// records, so the tax calculation never depends on payment or delivery status.
const { t } = useI18n()
// previewAmounts splits included tax without adding any charge to the saved total.
// Round the net amount to cents, then derive tax by subtraction so both displayed
// amounts add to the face value even when division produces fractional cents.
const previewAmounts = computed(() => {
  // The reference invoice includes three-percent tax in its total.
  const cents = Math.round(props.total * 100)
  const net = Math.round((cents * 100) / 103)
  return { net: net / 100, tax: (cents - net) / 100 }
})

// money formats preview values in the invoice's fixed CNY currency.
function money(value: number) {
  return formatPaymentAmount(value, 'CNY')
}
</script>

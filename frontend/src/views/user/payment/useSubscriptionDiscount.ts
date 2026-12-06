import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { paymentAPI } from '@/api/payment'
import type { SubscriptionDiscountQuote, SubscriptionPlan } from '@/api/payment.types'
import { extractI18nErrorMessage } from '@/utils/apiError'

/**
 * useSubscriptionDiscount.ts manages applying a code to the selected subscription
 * and payment method. Quotes come from the server and do not reserve a use;
 * checkout submits the code and quoted percentage, letting the server reserve
 * capacity and reject changed terms when it creates the actual order.
 *
 * Editing the code, changing plans or switching payment methods clears the
 * applied quote. Request generations prevent a late response for previous input
 * from restoring an invalid discount or enabling submission. Disposing the scope
 * invalidates outstanding responses as well. Errors remain visible beside the
 * code input so a rejected code cannot be mistaken for an applied reduction.
 */

/**
 * useSubscriptionDiscount creates page-owned input, quote and request state.
 * Call during setup with the selected plan and method refs; applying requires
 * both selections. Scope disposal prevents later network completion from publishing.
 *
 * The applied-code ref is empty until a current request succeeds, and the buyer
 * must apply edited input again. The returned quote is tied to both selection
 * refs; clearing it also invalidates outstanding work, so neither an old success
 * nor an old failure can overwrite the next request's visible state.
 */
export function useSubscriptionDiscount(plan: Ref<SubscriptionPlan | null>, method: Ref<string>) {
  // Input and generation belong to this mounted purchase page; quotes are valid
  // only while their code, plan and method continue to match these inputs.
  const { t } = useI18n()
  const input = ref('')
  const quote = ref<SubscriptionDiscountQuote | null>(null)
  const applying = ref(false)
  const error = ref('')
  let generation = 0
  const appliedCode = computed(() => quote.value?.code ?? '')
  const appliedPercent = computed(() => quote.value?.pay_percent ?? 0)

  /** clearQuote invalidates in-flight responses and removes applied pricing and errors. */
  function clearQuote() {
    // Every selection edit invalidates earlier requests, including their finally
    // blocks, so they cannot release a newer request's loading indicator.
    generation++
    quote.value = null
    applying.value = false
    error.value = ''
  }

  /**
   * apply requests authoritative pricing for the current selection and code.
   * Empty input or missing selection produces no request. Only the current request
   * generation may publish its quote, error, or completion state.
   *
   * A newer input edit clears the quote immediately while an older request can
   * still complete in the background. Its result is discarded by the generation
   * comparison, keeping the payment summary and submitted code tied to the same
   * buyer selection. Failed requests expose their server reason for localization.
   */
  async function apply() {
    clearQuote()
    if (!plan.value || !method.value || !input.value.trim()) return
    const current = generation
    applying.value = true
    try {
      const response = await paymentAPI.quoteSubscriptionDiscount(
        plan.value.id,
        method.value,
        input.value.trim(),
      )
      if (current === generation) quote.value = response.data
    } catch (cause) {
      if (current === generation)
        error.value = extractI18nErrorMessage(
          cause,
          t,
          'payment.errors',
          t('payment.discountInvalid'),
        )
    } finally {
      if (current === generation) applying.value = false
    }
  }

  // Synchronous invalidation prevents submission between a selection edit and
  // Vue's next render, even when a previous quote is still being displayed.
  watch([input, () => plan.value?.id, method], clearQuote, { flush: 'sync' })
  onScopeDispose(clearQuote)
  return { input, quote, applying, error, appliedCode, appliedPercent, apply, clearQuote }
}

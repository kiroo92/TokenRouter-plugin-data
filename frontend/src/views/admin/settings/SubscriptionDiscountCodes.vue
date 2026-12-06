<template>
  <SettingsCard
    :title="t('payment.discountCodesTitle')"
    :description="t('payment.discountCodesHint')"
  >
    <template #actions>
      <button type="button" class="btn btn-secondary" :disabled="loading || saving" @click="load">{{
        t('common.refresh')
      }}</button>
      <button
        type="button"
        class="btn btn-primary"
        :disabled="loading || saving"
        @click="openEditor()"
        >{{ t('payment.discountCodeCreate') }}</button
      >
    </template>
    <p v-if="error" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
    <p v-if="loading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</p>
    <p v-else-if="codes.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{
      t('payment.discountCodesEmpty')
    }}</p>
    <div v-else class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead class="text-gray-500 dark:text-dark-400"
          ><tr>
            <th class="py-2 font-medium">{{ t('payment.discountCode') }}</th>
            <th class="py-2 font-medium">{{ t('payment.discountPayPercent') }}</th>
            <th class="py-2 font-medium">{{ t('payment.discountUsage') }}</th>
            <th class="py-2 font-medium">{{ t('common.status') }}</th>
            <th class="py-2 font-medium">{{ t('common.actions') }}</th>
          </tr></thead
        >
        <tbody class="divide-y divide-gray-100 dark:divide-dark-700"
          ><tr v-for="code in codes" :key="code.id">
            <td class="py-3 font-mono">{{ code.code }}</td>
            <td class="py-3 tabular-nums">{{ code.pay_percent }}%</td>
            <td class="py-3 tabular-nums">{{
              t('payment.discountUsageCounts', {
                used: code.used_count,
                reserved: code.reserved_count,
                max: code.max_uses || t('payment.discountUnlimited'),
              })
            }}</td>
            <td class="py-3">{{ t(code.enabled ? 'common.enabled' : 'common.disabled') }}</td>
            <td class="py-3"
              ><button
                type="button"
                class="btn btn-secondary"
                :disabled="saving"
                @click="openEditor(code)"
                >{{ t('common.edit') }}</button
              ></td
            >
          </tr></tbody
        >
      </table>
    </div>
  </SettingsCard>
  <BaseDialog
    :show="editing"
    :title="t(editId === null ? 'payment.discountCodeCreate' : 'payment.discountCodeEdit')"
    @close="editing = false"
  >
    <form id="subscription-discount-form" class="space-y-4" @submit.prevent="save">
      <div>
        <label for="subscription-discount-code" class="input-label">{{
          t('payment.discountCode')
        }}</label>
        <input
          id="subscription-discount-code"
          v-model="draft.code"
          :disabled="editId !== null"
          class="input font-mono"
          required
          pattern="[A-Za-z0-9][A-Za-z0-9_-]{2,31}"
          maxlength="32"
        />
      </div>
      <div>
        <label for="subscription-discount-percent" class="input-label">{{
          t('payment.discountPayPercent')
        }}</label>
        <input
          id="subscription-discount-percent"
          v-model.number="draft.pay_percent"
          class="input"
          type="number"
          min="0.01"
          max="99.99"
          step="0.01"
          required
        />
        <p class="input-hint">{{ t('payment.discountPayPercentHint') }}</p>
      </div>
      <SettingToggleRow
        id="subscription-discount-enabled"
        v-model="draft.enabled"
        :label="t('common.enabled')"
      />
      <div class="grid grid-cols-2 gap-4">
        <div
          ><label for="subscription-discount-max" class="input-label">{{
            t('payment.discountMaxUses')
          }}</label
          ><input
            id="subscription-discount-max"
            v-model.number="draft.max_uses"
            class="input"
            type="number"
            min="0"
            step="1"
            required
        /></div>
        <div
          ><label for="subscription-discount-user" class="input-label">{{
            t('payment.discountUserUses')
          }}</label
          ><input
            id="subscription-discount-user"
            v-model.number="draft.max_uses_per_user"
            class="input"
            type="number"
            min="0"
            step="1"
            required
        /></div>
      </div>
      <p class="input-hint">{{ t('payment.discountLimitsHint') }}</p>
      <div>
        <label for="subscription-discount-expiry" class="input-label">{{
          t('payment.discountExpiry')
        }}</label>
        <input
          id="subscription-discount-expiry"
          v-model="deadline"
          class="input"
          type="datetime-local"
        />
        <p class="input-hint">{{ t('payment.discountExpiryHint') }}</p>
      </div>
      <fieldset class="space-y-2">
        <legend class="input-label">{{ t('payment.discountPlans') }}</legend>
        <p class="input-hint">{{ t('payment.discountPlansHint') }}</p>
        <label v-for="plan in plans" :key="plan.id" class="flex items-center gap-2 text-sm">
          <input v-model="draft.plan_ids" type="checkbox" :value="plan.id" class="checkbox" />{{
            plan.name
          }}
        </label>
      </fieldset>
      <p v-if="saveError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{
        saveError
      }}</p>
    </form>
    <template #footer
      ><button
        type="button"
        class="btn btn-secondary"
        :disabled="saving"
        @click="editing = false"
        >{{ t('common.cancel') }}</button
      ><button
        type="submit"
        form="subscription-discount-form"
        class="btn btn-primary"
        :disabled="saving"
        >{{ t('common.save') }}</button
      ></template
    >
  </BaseDialog>
</template>

<script setup lang="ts">
import { onMounted, ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminPaymentAPI } from '@/api/admin/payment'
import type {
  SubscriptionDiscountCode,
  SubscriptionDiscountInput,
  SubscriptionPlan,
} from '@/api/payment.types'
import { extractI18nErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SettingsCard from '@/components/common/settings/SettingsCard.vue'
import SettingToggleRow from '@/components/common/settings/SettingToggleRow.vue'

/**
 * SubscriptionDiscountCodes.vue administers reusable subscription discount policies
 * through dedicated payment endpoints. Code identifiers stay immutable, while
 * administrators can change rates, limits, eligible plans and expiration or
 * disable future use. Paid and reserved counts come from persisted orders.
 *
 * The dialog owns a detached draft; saving persists it independently of the
 * surrounding bulk settings form. Failed writes retain the draft and display
 * the server error. The local deadline converts to an explicit UTC instant on
 * submission, and an empty value removes expiration. List refresh follows a
 * successful write so the displayed counts and enabled state reflect storage.
 */

// List and modal state belong to this mounted payment settings panel. Editing a
// detached draft never changes list values before the save request succeeds.
const { t } = useI18n()
const codes = ref<SubscriptionDiscountCode[]>([])
const plans = ref<SubscriptionPlan[]>([])
const loading = ref(false)
const error = ref('')
const saving = ref(false)
const saveError = ref('')
const editing = ref(false)
const editId = ref<number | null>(null)
const deadline = ref('')
const draft = reactive<SubscriptionDiscountInput>({
  code: '',
  pay_percent: 88,
  enabled: true,
  max_uses: 0,
  max_uses_per_user: 1,
  plan_ids: [],
  expires_at: null,
})

/**
 * load refreshes persisted policies and plans for this administrator panel.
 * A concurrent load is ignored; errors remain visible and retain the previous
 * list so an unavailable API does not appear as an empty campaign history.
 */
async function load() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const [policyResponse, planResponse] = await Promise.all([
      adminPaymentAPI.getDiscountCodes(),
      adminPaymentAPI.getPlans(),
    ])
    codes.value = policyResponse.data
    plans.value = planResponse.data
  } catch (cause) {
    error.value = extractI18nErrorMessage(
      cause,
      t,
      'payment.errors',
      t('payment.discountLoadFailed'),
    )
  } finally {
    loading.value = false
  }
}

/**
 * openEditor copies an existing policy or initializes an 88-percent-payable draft.
 * Missing code creates a new identifier; existing code edits keep that identifier
 * disabled. Plan arrays are detached so checkbox changes remain local until saved.
 * Loading or saving prevents opening another editor that an older response could close.
 */
function openEditor(code?: SubscriptionDiscountCode) {
  if (saving.value || loading.value) return
  editId.value = code?.id ?? null
  Object.assign(
    draft,
    code ?? {
      code: '',
      pay_percent: 88,
      enabled: true,
      max_uses: 0,
      max_uses_per_user: 1,
      plan_ids: [],
      expires_at: null,
    },
  )
  draft.plan_ids = [...(code?.plan_ids ?? [])]
  const date = code?.expires_at ? new Date(code.expires_at) : null
  // Convert the saved instant to browser wall time only for datetime-local editing.
  deadline.value = date
    ? new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
    : ''
  saveError.value = ''
  editing.value = true
}

/**
 * save persists the complete policy and refreshes the administrator list.
 * A failure retains the dialog draft. Successful persistence closes the editor
 * before refresh, whose independent error cannot imply the saved write rolled back.
 */
async function save() {
  if (saving.value) return
  saving.value = true
  saveError.value = ''
  try {
    await adminPaymentAPI.saveDiscountCode(editId.value, {
      code: draft.code.trim().toUpperCase(),
      pay_percent: draft.pay_percent,
      enabled: draft.enabled,
      max_uses: draft.max_uses,
      max_uses_per_user: draft.max_uses_per_user,
      plan_ids: [...draft.plan_ids],
      expires_at: deadline.value ? new Date(deadline.value).toISOString() : null,
    })
    // Close only after persistence succeeds; refresh can fail independently and
    // must not leave the saved draft available for an accidental duplicate create.
    editing.value = false
    await load()
  } catch (cause) {
    saveError.value = extractI18nErrorMessage(
      cause,
      t,
      'payment.errors',
      t('payment.discountSaveFailed'),
    )
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

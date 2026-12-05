<template>
  <SettingsSection
    :title="t('admin.settings.payment.rechargeBonusTitle')"
    :hint="t('admin.settings.payment.rechargeBonusHint')"
  >
    <SettingRow
      id="recharge-bonus-mode"
      label-for="recharge-bonus-mode"
      field
      :label="t('admin.settings.payment.rechargeBonusMode')"
    >
      <Select
        id="recharge-bonus-mode"
        v-model="form.payment_recharge_bonus_mode"
        :options="modeOptions"
      />
    </SettingRow>
    <RuleListEditor
      :items="form.payment_recharge_bonus_tiers"
      :max="20"
      :empty-text="t('admin.settings.payment.rechargeBonusEmpty')"
      :add-label="t('admin.settings.payment.rechargeBonusAdd')"
      test-id="recharge-bonus-tiers"
      @add="addTier"
      @remove="form.payment_recharge_bonus_tiers.splice($event, 1)"
    >
      <template #row="{ item, index }">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label :for="`recharge-tier-min-${index}`" class="input-label">{{
              t('admin.settings.payment.rechargeBonusMin')
            }}</label>
            <input
              :id="`recharge-tier-min-${index}`"
              v-model.number="item.min_amount"
              type="number"
              min="0"
              step="0.01"
              required
              class="input"
            />
          </div>
          <div>
            <label :for="`recharge-tier-percent-${index}`" class="input-label">{{
              t('admin.settings.payment.rechargeBonusPercent')
            }}</label>
            <input
              :id="`recharge-tier-percent-${index}`"
              v-model.number="item.bonus_percent"
              type="number"
              min="0"
              :max="form.payment_recharge_bonus_mode === 'discount' ? 99.99 : 1000"
              step="0.01"
              required
              class="input"
            />
          </div>
        </div>
      </template>
    </RuleListEditor>
    <div>
      <label for="recharge-bonus-end" class="input-label">{{
        t('admin.settings.payment.rechargeBonusEndsAt')
      }}</label>
      <input id="recharge-bonus-end" v-model="localDeadline" type="datetime-local" class="input" />
      <p class="input-hint">{{ t('admin.settings.payment.rechargeBonusEndsAtHint') }}</p>
    </div>
    <div>
      <label for="recharge-bonus-notice" class="input-label">{{
        t('admin.settings.payment.rechargeBonusNotice')
      }}</label>
      <textarea
        id="recharge-bonus-notice"
        v-model="form.payment_recharge_bonus_notice"
        rows="3"
        maxlength="10000"
        class="input"
      />
    </div>
  </SettingsSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import RuleListEditor from '@/components/common/RuleListEditor.vue'
import Select from '@/components/common/Select.vue'
import SettingRow from '@/components/common/settings/SettingRow.vue'
import SettingsSection from '@/components/common/settings/SettingsSection.vue'
import type { PaymentSettingsForm } from './usePaymentSettings'

/**
 * RechargeBonusSettings.vue edits the upstream recharge modes, tier rows and
 * notice within the shared settings draft. Empty tiers disable benefits. The
 * administrator chooses thresholds and percentages without fixed presets, while
 * the backend validates duplicate thresholds and mode-specific percentage limits.
 *
 * The optional deadline is edited in the browser's local timezone and stored as
 * an explicit UTC instant. Loaded timestamps convert back to local input values;
 * clearing the input removes the deadline. The parent owns saving and discarding
 * the complete draft, so changing tabs or editing these controls performs no
 * independent settings request.
 */

// The parent owns the shared mutable draft and its save/discard lifecycle.
const props = defineProps<{
  form: PaymentSettingsForm // Parent-owned mutable payment draft.
}>()
// Settings panels edit the same stable draft object; the parent hydrates its
// fields in place and owns persistence, matching the surrounding payment panel.
const { form } = props
const { t } = useI18n()
const modeOptions = computed(() => [
  { value: 'bonus', label: t('admin.settings.payment.rechargeBonusModeBonus') },
  { value: 'discount', label: t('admin.settings.payment.rechargeBonusModeDiscount') },
])

// The input uses local wall time; persistence always includes the timezone so
// backend deadlines remain stable when administrators use different timezones.
const localDeadline = computed({
  get() {
    const value = form.payment_recharge_bonus_ends_at
    if (!value) return ''
    const date = new Date(value)
    if (!Number.isFinite(date.getTime())) return ''
    // Shift only for datetime-local formatting; the persisted instant remains unchanged.
    return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
  },
  set(value: string) {
    form.payment_recharge_bonus_ends_at = value ? new Date(value).toISOString() : ''
  },
})

/** addTier appends an editable threshold without enabling an automatic percentage benefit. */
function addTier() {
  form.payment_recharge_bonus_tiers.push({ min_amount: 0, bonus_percent: 0 })
}
</script>

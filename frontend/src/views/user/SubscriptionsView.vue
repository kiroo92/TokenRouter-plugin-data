<template>
  <AppLayout>
    <div class="space-y-4">
      <section v-if="!loading && resetCards.length" class="card space-y-4 p-6">
        <div>
          <h2 class="text-base font-semibold text-gray-900 dark:text-dark-50">{{
            t('userSubscriptions.resetCards.title')
          }}</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{
            t('userSubscriptions.resetCards.description')
          }}</p>
        </div>
        <div
          v-for="resetCard in resetCards"
          :key="resetCard.id"
          class="flex flex-col gap-2 border-t border-gray-100 pt-4 dark:border-dark-700 sm:flex-row sm:items-center sm:justify-between"
        >
          <div>
            <p class="text-sm font-medium text-gray-900 dark:text-dark-50"
              >{{ resetCard.plan_name }} · #{{ resetCard.id }}</p
            >
            <p class="text-xs text-gray-500 dark:text-dark-400"
              >{{
                t('userSubscriptions.resetCards.cap', {
                  amount: formatBalanceAmount(resetCard.limit_usd),
                })
              }}
              · {{ formatDateTimeToMinute(new Date(resetCard.expires_at)) }}
              {{ t('userSubscriptions.expires') }}</p
            >
            <p class="text-xs text-gray-500 dark:text-dark-400">{{
              t('userSubscriptions.resetCards.bound', { id: resetCard.source_subscription_id })
            }}</p>
            <p v-if="resetCard.used_at" class="text-xs text-gray-500 dark:text-dark-400">{{
              t('userSubscriptions.resetCards.used', {
                amount: formatBalanceAmount(resetCard.credited_usd),
                id: resetCard.target_subscription_id,
              })
            }}</p>
          </div>
          <button
            v-if="resetCard.status === 'available'"
            type="button"
            class="btn btn-primary btn-sm"
            data-testid="use-reset-card"
            :disabled="usingResetCard"
            @click="openResetCard(resetCard)"
            >{{ t('userSubscriptions.resetCards.use') }}</button
          >
          <span v-else class="badge badge-gray">{{
            t(`userSubscriptions.resetCards.status.${resetCard.status}`)
          }}</span>
        </div>
      </section>
      <div
        v-if="loading"
        class="grid gap-4 lg:grid-cols-2"
        role="status"
        :aria-label="t('common.loading')"
        aria-busy="true"
        data-loading-skeleton
      >
        <article
          v-for="card in 2"
          :key="card"
          class="card flex flex-col overflow-hidden"
          aria-hidden="true"
        >
          <header
            class="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:items-end sm:justify-between sm:px-6"
          >
            <div class="min-w-0 flex-1 space-y-2">
              <div class="flex items-center gap-2">
                <Skeleton :width="112" :height="20" class="max-w-full" />
                <Skeleton :width="48" :height="18" class="shrink-0 rounded-full" />
              </div>
              <Skeleton :width="176" :height="14" class="max-w-full" />
            </div>
            <Skeleton :width="0" :height="28" class="w-full shrink-0 sm:w-24" />
          </header>
          <div
            class="grid grid-cols-2 border-y border-gray-100 dark:border-dark-700 sm:grid-cols-3"
          >
            <div
              v-for="field in 3"
              :key="field"
              class="space-y-2 px-4 py-3 sm:px-6"
              :class="
                field === 3
                  ? 'col-span-2 border-t border-gray-100 dark:border-dark-700 sm:col-span-1 sm:border-t-0'
                  : 'border-r border-gray-100 dark:border-dark-700'
              "
            >
              <Skeleton :width="68" :height="12" class="max-w-full" />
              <Skeleton :width="88" :height="14" class="max-w-full" />
            </div>
          </div>
          <div class="space-y-4 px-4 py-4 sm:px-6">
            <div v-for="period in 3" :key="period">
              <div class="flex justify-between gap-3">
                <Skeleton :width="76" :height="16" />
                <Skeleton :width="88" :height="16" />
              </div>
              <Skeleton :height="6" class="mt-2 rounded-full" />
              <Skeleton :width="112" :height="12" class="mt-1.5" />
            </div>
          </div>
        </article>
      </div>

      <div v-else-if="subscriptionCards.length === 0" class="card">
        <EmptyState :title="t('userSubscriptions.noActiveSubscriptions')">
          <template #icon>
            <Icon name="creditCard" size="lg" class="empty-state-icon" />
          </template>
        </EmptyState>
      </div>

      <p
        v-if="!loading && subscriptionCards.length"
        class="text-sm text-gray-500 dark:text-dark-400"
      >
        {{ t('userSubscriptions.orderDescription') }}
      </p>
      <div v-if="!loading && subscriptionCards.length" class="grid gap-4 lg:grid-cols-2">
        <!-- Each purchased subscription retains its own dates, quota, and controls even when several cards use the same plan. -->
        <article
          v-for="(card, index) in subscriptionCards"
          :key="card.id"
          class="card flex flex-col overflow-hidden"
        >
          <header
            class="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:items-end sm:justify-between sm:px-6"
          >
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="truncate text-base font-semibold text-gray-900 dark:text-dark-50">
                  {{ card.plan?.name || `Plan #${card.plan_id}` }}
                </h3>
                <span
                  :class="['badge', card.status === 'active' ? 'badge-success' : 'badge-warning']"
                >
                  <span
                    :class="[
                      'h-1.5 w-1.5 rounded-full',
                      card.status === 'active' ? 'bg-emerald-500' : 'bg-amber-500',
                    ]"
                  />
                  {{ t(`userSubscriptions.status.${card.status}`) }}
                </span>
                <span class="badge badge-gray">
                  {{ t('userSubscriptions.useOrder', { order: index + 1 }) }}
                </span>
                <span class="text-xs text-gray-500 dark:text-dark-400">#{{ card.id }}</span>
              </div>
              <p
                v-if="card.plan?.description"
                class="mt-1 text-sm text-gray-500 dark:text-dark-400"
              >
                {{ card.plan.description }}
              </p>
            </div>

            <div class="flex shrink-0 items-center gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-icon-sm"
                data-testid="subscription-move-up"
                :aria-label="t('userSubscriptions.moveUp')"
                :title="t('userSubscriptions.moveUp')"
                :disabled="index === 0 || savingOrder || revoking"
                @click="moveSubscription(index, -1)"
              >
                <Icon name="arrowUp" size="sm" />
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-icon-sm"
                data-testid="subscription-move-down"
                :aria-label="t('userSubscriptions.moveDown')"
                :title="t('userSubscriptions.moveDown')"
                :disabled="index === subscriptionCards.length - 1 || savingOrder || revoking"
                @click="moveSubscription(index, 1)"
              >
                <Icon name="arrowDown" size="sm" />
              </button>
              <button
                v-if="canRevokeSubscription(card)"
                type="button"
                data-testid="revoke-subscription"
                class="btn btn-danger btn-sm flex-1 sm:flex-none"
                :disabled="revoking || savingOrder"
                @click="openRevokeDialog(card)"
              >
                <Icon name="ban" size="sm" />
                {{ t('userSubscriptions.revoke') }}
              </button>
              <button
                type="button"
                class="btn btn-primary btn-sm flex-1 sm:flex-none"
                @click="
                  router.push({
                    path: '/purchase',
                    query: { tab: 'subscription', plan: String(card.plan_id) },
                  })
                "
              >
                <Icon name="refresh" size="sm" />
                {{ t('userSubscriptions.buyAnother') }}
              </button>
            </div>
          </header>

          <!-- Groups occupy a full row in the narrow two-column layout; larger screens align all three metadata items with corresponding separators. -->
          <dl class="grid grid-cols-2 border-y border-gray-100 dark:border-dark-700 sm:grid-cols-3">
            <div class="border-r border-gray-100 px-4 py-3 dark:border-dark-700 sm:px-6">
              <dt class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('userSubscriptions.startsAt') }}
              </dt>
              <dd class="mt-1 text-sm font-medium tabular-nums text-gray-900 dark:text-dark-100">
                {{ formatDateOnly(new Date(card.starts_at)) }}
              </dd>
            </div>
            <div class="px-4 py-3 sm:border-r sm:border-gray-100 sm:px-6 sm:dark:border-dark-700">
              <dt class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('userSubscriptions.expires') }}
              </dt>
              <dd class="mt-1 text-sm font-medium" :class="getExpirationClass(card.expires_at)">
                {{ card.expiration.primary }}
              </dd>
              <dd
                v-if="card.expiration.secondary"
                class="mt-0.5 text-xs tabular-nums text-gray-500 dark:text-dark-400"
              >
                {{ card.expiration.secondary }}
              </dd>
            </div>
            <div
              class="col-span-2 border-t border-gray-100 px-4 py-3 dark:border-dark-700 sm:col-span-1 sm:border-t-0 sm:px-6"
            >
              <dt class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('userSubscriptions.groupAccess') }}
              </dt>
              <dd
                v-if="card.plan?.groups_restricted && card.plan.applicable_groups?.length"
                class="mt-1 flex flex-wrap gap-1.5"
              >
                <span
                  v-for="group in card.plan.applicable_groups"
                  :key="group.id"
                  class="rounded-compact bg-surface-strong px-2 py-0.5 text-xs text-gray-700 dark:text-dark-200"
                >
                  {{ group.name || `#${group.id}` }}
                </span>
              </dd>
              <dd
                v-else
                class="mt-1 text-sm font-medium"
                :class="
                  card.plan?.groups_restricted
                    ? 'text-amber-700 dark:text-amber-300'
                    : 'text-gray-900 dark:text-dark-100'
                "
              >
                {{
                  card.plan?.groups_restricted
                    ? t('userSubscriptions.restrictedGroups')
                    : t('userSubscriptions.allGroups')
                }}
              </dd>
            </div>
          </dl>

          <div class="flex-1 px-4 py-4 sm:px-6">
            <p
              v-if="(card.active?.reset_credit_usd || 0) > 0"
              class="mb-4 text-sm text-primary-600 dark:text-primary-400"
            >
              {{
                t('userSubscriptions.resetCards.remaining', {
                  amount: formatBalanceAmount(card.active?.reset_credit_usd || 0),
                })
              }}
            </p>

            <div v-if="card.active" class="space-y-4">
              <div v-for="window in usageWindows(card.active)" :key="window.key">
                <div class="flex items-baseline justify-between gap-3">
                  <span class="text-sm font-medium text-gray-700 dark:text-dark-100">
                    {{ window.label }}
                  </span>
                  <span class="text-sm tabular-nums">
                    <span class="font-medium text-gray-900 dark:text-dark-50">
                      {{ formatBalanceAmount(window.used) }}
                    </span>
                    <span class="text-gray-400 dark:text-dark-500">
                      / {{ formatBalanceAmount(window.limit) }}
                    </span>
                  </span>
                </div>
                <div class="relative mt-2 h-1.5 overflow-hidden rounded-full bg-surface-strong">
                  <div
                    class="absolute inset-y-0 left-0 rounded-full transition-[width,background-color] duration-layout"
                    :class="getProgressBarClass(window.used, window.limit)"
                    :style="{ width: getProgressWidth(window.used, window.limit) }"
                  />
                </div>
                <div
                  class="mt-1.5 flex items-center justify-between gap-3 text-xs text-gray-500 dark:text-dark-400"
                >
                  <span>{{
                    window.window_start ? formatUsageWindow(card.active, window) : ''
                  }}</span>
                  <span class="tabular-nums">{{
                    getUsagePercentLabel(window.used, window.limit)
                  }}</span>
                </div>
              </div>

              <div v-if="usageWindows(card.active).length === 0" class="flex items-center gap-3">
                <div
                  class="flex h-9 w-9 shrink-0 items-center justify-center rounded-compact bg-emerald-50 text-xl text-emerald-600 dark:bg-emerald-500/10 dark:text-emerald-400"
                >
                  ∞
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-900 dark:text-dark-50">
                    {{ t('userSubscriptions.unlimited') }}
                  </p>
                  <p class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('userSubscriptions.unlimitedDesc') }}
                  </p>
                </div>
              </div>
            </div>

            <p
              v-else
              class="rounded-control bg-amber-50 px-3 py-2 text-sm text-amber-700 dark:bg-amber-500/10 dark:text-amber-300"
            >
              {{ t('userSubscriptions.pendingOnly') }}
            </p>
          </div>
        </article>
      </div>
    </div>
    <ConfirmDialog
      :show="resetTarget !== null"
      :title="t('userSubscriptions.resetCards.use')"
      :message="
        t('userSubscriptions.resetCards.confirm', {
          amount: formatBalanceAmount(resetPreviewAmount),
        })
      "
      :confirm-text="t('userSubscriptions.resetCards.use')"
      :loading="usingResetCard"
      @confirm="confirmResetCard"
      @cancel="closeResetCard"
    >
      <p class="text-sm font-medium text-gray-900 dark:text-dark-50">{{
        t('userSubscriptions.resetCards.bound', { id: resetTarget?.source_subscription_id })
      }}</p>
      <p v-if="!resetBoundSubscription" class="text-sm text-amber-700 dark:text-amber-300">{{
        t('userSubscriptions.resetCards.noTarget')
      }}</p>
    </ConfirmDialog>
    <ConfirmDialog
      :show="revokeTarget !== null"
      :title="t('userSubscriptions.revokeTitle')"
      :message="revokeDialogMessage"
      :confirm-text="t('userSubscriptions.revoke')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      :loading="revoking"
      @confirm="confirmRevoke"
      @cancel="closeRevokeDialog"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { getLocale } from '@/i18n'
import { useLocaleRefresh } from '@/composables/useLocaleRefresh'
import Skeleton from '@/components/common/Skeleton.vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useSubscriptionStore } from '@/stores/subscriptions'
import subscriptionsAPI, {
  type RevokeSubscriptionResponse,
  type SubscriptionResetCard,
} from '@/api/subscriptions'
import type { SubscriptionPlan } from '@/api/payment.types'
import type { UserSubscription } from '@/api/subscriptions.types'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { useBalanceDisplay } from '@/composables/useBalanceDisplay'
import { formatDateOnly, formatDateTimeToMinute } from '@/utils/format'
import {
  getExpirationDateRelation,
  getRemainingDurationParts,
  isOneTimeDailyQuota,
  highestQuotaExhausted,
  type RemainingDurationParts,
} from '@/utils/subscriptionQuota'

// SubscriptionsView.vue displays each purchased subscription with its own
// lifetime, quota windows, and automatic spending rank. Repeated purchases of
// one plan remain separate cards. Up and down controls persist their order;
// the server skips ineligible grants during automatic funding and keeps legacy
// queued subscriptions inactive until their saved start time.
//
// Reordering and revocation disable conflicting controls until the mutation
// finishes. The displayed order changes after persistence succeeds, then shared
// subscription state refreshes independently. A refresh failure cannot undo a
// successful server mutation, so it is logged separately from saving errors.
// Purchase cards remain bound to their originating paid grant and display restored
// welfare separately from the original quota and its unchanged refresh time.

// SubscriptionCard pairs one issued grant with display metadata and expiry labels.
type SubscriptionCard = {
  id: number // Purchased subscription identity.
  plan_id: number // Source product identity.
  plan?: SubscriptionPlan // Available plan display metadata.
  status: 'active' | 'pending' // Displayed eligibility state.
  starts_at: string // Inclusive activation start timestamp.
  expires_at: string // Exclusive subscription expiry timestamp.
  // active supplies usage and revocation controls only for an active grant.
  // Queued records keep their saved start date and show no current quota usage.
  active?: UserSubscription // Active quota-bearing grant.

  expiration: {
    primary: string // Relative expiration summary text.
    secondary: string // Precise expiration timestamp text.
  } // Derived expiry display labels.
}

// Page navigation, subscription state, translations, and configured balance formatting
// supply independent subscription actions and their usage presentation.
const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const subscriptionStore = useSubscriptionStore()
const { formatBalanceAmount } = useBalanceDisplay()

// subscriptions retains fetched subscription records; loading tracks list retrieval while
// revokeTarget and revoking own the exhausted-subscription confirmation flow.
const subscriptions = ref<UserSubscription[]>([])
const loading = ref(true)
const revokeTarget = ref<SubscriptionCard | null>(null)
const revoking = ref(false)
// savingOrder serializes rank changes and blocks revocation until saving completes.
const savingOrder = ref(false)
// Purchase benefits retain their server identity; the selected target is an
// originating paid subscription and remains fixed during redemption.
const resetCards = ref<SubscriptionResetCard[]>([])
const resetTarget = ref<SubscriptionResetCard | null>(null)
const usingResetCard = ref(false)

// resetBoundSubscription resolves only the card's originating paid grant.
// Another active grant of the same plan cannot replace a frozen or expired
// bound subscription; the server repeats this identity check at redemption.
const resetBoundSubscription = computed(() =>
  subscriptions.value.find(
    (sub) =>
      sub.id === resetTarget.value?.source_subscription_id &&
      sub.status === 'active' &&
      (sub.weekly_limit_usd || 0) > 0,
  ),
)

// resetPreviewAmount estimates restored credit from the displayed weekly use.
// The authoritative result excludes unsettled holds and rechecks the cap at use.
const resetPreviewAmount = computed(() => {
  return Math.min(
    resetTarget.value?.limit_usd || 0,
    resetBoundSubscription.value?.weekly_usage_usd || 0,
  )
})

// openResetCard selects one available purchase benefit for its bound paid
// subscription. A pending redemption keeps its card and grant identity fixed;
// another purchase of the same plan cannot receive this card's benefit.
function openResetCard(card: SubscriptionResetCard) {
  if (usingResetCard.value || card.status !== 'available') return
  resetTarget.value = card
}

// closeResetCard dismisses the selection after outstanding redemption completes.
function closeResetCard() {
  if (usingResetCard.value) return
  resetTarget.value = null
}

// confirmResetCard submits the fixed card and its originating grant once. Its server
// result is authoritative; later list refresh errors cannot reverse a successful
// redemption, so refresh failures are logged independently from mutation failures.
async function confirmResetCard() {
  if (!resetTarget.value || !resetBoundSubscription.value || usingResetCard.value) return
  usingResetCard.value = true
  try {
    const used = await subscriptionsAPI.useResetCard(
      resetTarget.value.id,
      resetTarget.value.source_subscription_id,
    )
    resetTarget.value = null
    resetCards.value = resetCards.value.map((card) => (card.id === used.id ? used : card))
    appStore.showSuccess(
      t('userSubscriptions.resetCards.success', { amount: formatBalanceAmount(used.credited_usd) }),
    )
    // The purchase benefit has committed. Refresh visible and shared quota
    // views without reissuing redemption when either subsequent request fails.
    await loadSubscriptions()
    await subscriptionStore
      .fetchActiveSubscriptions(true)
      .catch((error) => console.error('Failed to refresh reset-card benefit:', error))
  } catch (error) {
    console.error('Failed to use subscription reset card:', error)
    appStore.showError(t('userSubscriptions.resetCards.failed'))
  } finally {
    usingResetCard.value = false
  }
}

// subscriptionCards keeps the server's consumption order and exposes every
// active or queued purchase separately, including repeated purchases of one plan.
// Cards follow the confirmed server order across repeated purchases.
const subscriptionCards = computed<SubscriptionCard[]>(() =>
  subscriptions.value
    .filter((subscription) => subscription.status === 'active' || subscription.status === 'pending')
    .map((subscription) => ({
      id: subscription.id,
      plan_id: subscription.plan_id,
      plan: subscription.plan,
      status: subscription.status as 'active' | 'pending',
      starts_at: subscription.starts_at,
      expires_at: subscription.expires_at,
      active: subscription.status === 'active' ? subscription : undefined,
      expiration: getExpirationParts(subscription.expires_at),
    })),
)

// moveSubscription moves one eligible card by a single position and saves the
// complete visible order. The rendered order changes after server confirmation;
// failed saves keep the previous order and offer a localized retry message.
// Shared active-state refresh runs after success and cannot reverse persisted ranks.
// Controls stay disabled for the request so another reorder or revocation cannot
// race with the pending save.
async function moveSubscription(index: number, direction: -1 | 1) {
  if (savingOrder.value || revoking.value) return
  const nextIndex = index + direction
  const ids = subscriptionCards.value.map((subscription) => subscription.id)
  if (nextIndex < 0 || nextIndex >= ids.length) return
  const movedID = ids[index]
  ids[index] = ids[nextIndex]
  ids[nextIndex] = movedID
  savingOrder.value = true
  try {
    await subscriptionsAPI.reorderSubscriptions(ids)
    // Apply confirmed ranks locally before refreshing, so a refresh failure
    // cannot replace a completed save with a misleading mutation error.
    const ranks = new Map(ids.map((id, rank) => [id, rank]))
    subscriptions.value = subscriptions.value
      .map((subscription) => ({
        ...subscription,
        consumption_priority: ranks.get(subscription.id) ?? subscription.consumption_priority,
      }))
      .sort((a, b) => (ranks.get(a.id) ?? ids.length) - (ranks.get(b.id) ?? ids.length))
    appStore.showSuccess(t('userSubscriptions.orderSaved'))
    await subscriptionStore.fetchActiveSubscriptions(true).catch((error) => {
      console.error('Failed to refresh subscriptions after reordering:', error)
    })
  } catch (error) {
    console.error('Failed to save subscription order:', error)
    appStore.showError(t('userSubscriptions.orderFailed'))
  } finally {
    savingOrder.value = false
  }
}

// loadSubscriptions replaces the list with the current account subscriptions. Failure
// reports a localized error and retains the previously fetched records, with the loading
// flag reset after every request.
async function loadSubscriptions() {
  try {
    loading.value = true
    const [items, cards] = await Promise.all([
      subscriptionsAPI.getMySubscriptions(),
      subscriptionsAPI.getResetCards(),
    ])
    subscriptions.value = items
    resetCards.value = cards
  } catch (error) {
    console.error('Failed to load subscriptions:', error)
    appStore.showError(t('userSubscriptions.failedToLoad'))
  } finally {
    loading.value = false
  }
}

// usageWindows returns positive configured daily, weekly, and monthly quota windows with
// their recorded usage and start times. Missing usage becomes zero, while absent or
// nonpositive limits omit that window.
function usageWindows(subscription: UserSubscription) {
  return [
    {
      key: 'daily',
      label: t('userSubscriptions.daily'),
      used: subscription.daily_usage_usd || 0,
      limit: subscription.daily_limit_usd,
      window_start: subscription.daily_window_start,
      hours: 24,
    },
    {
      key: 'weekly',
      label: t('userSubscriptions.weekly'),
      used: subscription.weekly_usage_usd || 0,
      limit: subscription.weekly_limit_usd,
      window_start: subscription.weekly_window_start,
      hours: 168,
    },
    {
      key: 'monthly',
      label: t('userSubscriptions.monthly'),
      used: subscription.monthly_usage_usd || 0,
      limit: subscription.monthly_limit_usd,
      window_start: subscription.monthly_window_start,
      hours: 720,
    },
  ].filter((window) => window.limit != null && window.limit > 0)
}

// canRevokeSubscription checks whether an active grant has exhausted its
// highest configured quota and can show the self-revocation action.
function canRevokeSubscription(card: SubscriptionCard): boolean {
  return (
    card.active != null &&
    !(card.active.reset_credit_usd && card.active.reset_credit_usd > 0) &&
    highestQuotaExhausted(card.active)
  )
}

// revokeDialogMessage reports whether a same-plan successor is visible when
// confirmation is open. The server determines which grant can replace an
// explicitly bound subscription after checking current quota and eligibility.
const revokeDialogMessage = computed(() => {
  const target = revokeTarget.value
  if (!target) return ''
  if (
    subscriptionCards.value.some(
      (subscription) =>
        subscription.id !== target.id &&
        subscription.plan_id === target.plan_id &&
        (subscription.status === 'pending' ||
          (subscription.active &&
            usageWindows(subscription.active).every(
              (window) => window.limit != null && window.used < window.limit,
            ))),
    )
  ) {
    return t('userSubscriptions.revokeConfirmWithReplacement')
  }
  return t('userSubscriptions.revokeConfirmWithoutReplacement')
})

// openRevokeDialog selects one card only when its active subscription is eligible for
// revocation. Busy revocations ignore new selections, keeping the confirmation target stable
// during the server operation.
function openRevokeDialog(card: SubscriptionCard) {
  if (revoking.value || savingOrder.value || !canRevokeSubscription(card)) return
  revokeTarget.value = card
}

// closeRevokeDialog clears the confirmation target unless a revocation is in progress.
// Keeping the target while busy lets the current request finish before the dialog can be
// dismissed.
function closeRevokeDialog() {
  if (revoking.value) return
  revokeTarget.value = null
}

// confirmRevoke revokes the selected exhausted active subscription and coordinates
// subsequent list and store refreshes. A mutation failure closes the target, reports
// failure, and reloads the list to reflect current server eligibility. Success reports the
// returned replacement information before reloading records and refreshing active
// subscription state. A later active-store refresh failure is logged separately because
// revocation already succeeded, and the busy guard resets at the end.
async function confirmRevoke() {
  const target = revokeTarget.value
  const subscriptionID = target?.active?.id
  if (!subscriptionID || revoking.value) return

  revoking.value = true
  try {
    let result: RevokeSubscriptionResponse
    try {
      result = await subscriptionsAPI.revokeExhaustedSubscription(subscriptionID)
    } catch (error) {
      console.error('Failed to revoke subscription:', error)
      revokeTarget.value = null
      appStore.showError(t('userSubscriptions.revokeFailed'))
      await loadSubscriptions()
      return
    }

    revokeTarget.value = null
    showRevokeSuccess(result)
    await loadSubscriptions()
    // Revocation has succeeded before refreshing the shared active list. Log refresh failure
    // separately so the completed subscription change retains its success feedback.
    await subscriptionStore.fetchActiveSubscriptions(true).catch((error) => {
      console.error('Failed to refresh active subscriptions after revoke:', error)
    })
  } finally {
    revoking.value = false
  }
}

// showRevokeSuccess reports whether the server activated a replacement subscription after
// revocation. Replacement feedback includes the returned rebound API-key count; a missing
// replacement ID uses the ordinary success message.
function showRevokeSuccess(result: RevokeSubscriptionResponse) {
  if (result.replacement_subscription_id != null) {
    appStore.showSuccess(
      t('userSubscriptions.revokeSuccessWithReplacement', {
        count: result.rebound_api_key_count,
      }),
    )
    return
  }
  appStore.showSuccess(t('userSubscriptions.revokeSuccess'))
}

// getProgressWidth returns a quota-bar percentage capped at one hundred. Missing or zero
// limits produce zero width, while callers pass the usage and positive limit from a visible
// window.
function getProgressWidth(used: number, limit: number | null): string {
  if (!limit || limit === 0) return '0%'
  // Clamp over-limit usage so the bar stays inside its track.
  return `${Math.min((used / limit) * 100, 100)}%`
}

// getUsagePercentLabel returns the floored quota percentage capped at one hundred. Missing
// or zero limits omit the text label, matching the card's treatment of unconfigured usage
// windows.
function getUsagePercentLabel(used: number, limit: number | null): string {
  if (!limit || limit === 0) return ''
  // Floor the capped percentage to avoid rounding nearly full usage upward.
  return `${Math.floor(Math.min((used / limit) * 100, 100))}%`
}

// getProgressBarClass colors quota usage by seventy and ninety percent thresholds. Missing
// or zero limits use neutral gray, and increasing utilization selects warning then
// exhausted-near-limit colors.
function getProgressBarClass(used: number, limit: number | null): string {
  if (!limit || limit === 0) return 'bg-gray-400'
  // Compare percentage thresholds to distinguish near-exhausted windows from earlier warnings.
  const percentage = (used / limit) * 100
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 70) return 'bg-orange-500'
  return 'bg-green-500'
}

// getExpirationParts separates relative subscription expiry text from its precise local date
// and minute. Invalid dates use the shared formatter result alone; valid dates distinguish
// expired, today, tomorrow, and later calendar-day counts.
function getExpirationParts(expiresAt: string): {
  primary: string // Relative expiration summary text.
  secondary: string // Precise expiration timestamp text.
} {
  const now = new Date()
  const expires = new Date(expiresAt)
  const relation = getExpirationDateRelation(expires, now)
  // An invalid date has no calendar relation; retain the formatter's result as
  // the primary label so the secondary label does not repeat it.
  if (relation === null) return { primary: formatDateTimeToMinute(expires), secondary: '' }
  const date = formatDateTimeToMinute(expires)
  if (relation === 'expired')
    return { primary: t('userSubscriptions.status.expired'), secondary: date }
  if (relation === 'today') return { primary: t('common.today'), secondary: date }
  if (relation === 'tomorrow') return { primary: t('common.tomorrow'), secondary: date }
  const days = diffLocalCalendarDays(expires, now)
  return { primary: t('userSubscriptions.daysRemaining', { days }), secondary: date }
}

// getExpirationClass selects expiry emphasis using the current local calendar date. Invalid
// or elapsed timestamps use the expired color, with three-day and seven-day thresholds
// marking increasingly near expiration.
function getExpirationClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  if (!Number.isFinite(expires.getTime()) || expires.getTime() <= now.getTime()) {
    return 'font-medium text-red-600 dark:text-red-400'
  }
  const days = diffLocalCalendarDays(expires, now)
  if (days <= 0) return 'font-medium text-red-600 dark:text-red-400'
  // Escalate expiry emphasis as the remaining local calendar days decrease.
  if (days <= 3) return 'text-red-600 dark:text-red-400'
  if (days <= 7) return 'text-orange-600 dark:text-orange-400'
  return 'text-gray-900 dark:text-dark-100'
}

// diffLocalCalendarDays counts calendar-day boundaries between valid local dates.
// Callers provide parsed valid Dates, and time-of-day differences within the same
// calendar date do not contribute to the returned whole-day count.
function diffLocalCalendarDays(target: Date, base: Date): number {
  // Compare calendar dates as UTC days so daylight-saving offsets cannot change
  // the displayed day count between local midnights.
  const targetDay = Date.UTC(target.getFullYear(), target.getMonth(), target.getDate())
  const baseDay = Date.UTC(base.getFullYear(), base.getMonth(), base.getDate())
  return Math.round((targetDay - baseDay) / (1000 * 60 * 60 * 24))
}

// formatDurationParts formats the two largest relevant duration units using the application
// locale. Day values include hours, hour values include minutes, and shorter durations show
// their remaining minutes.
function formatDurationParts(parts: RemainingDurationParts): string {
  const values: Array<[number, string]> =
    parts.days > 0
      ? [
          [parts.days, 'day'],
          [parts.hours, 'hour'],
        ]
      : parts.hours > 0
        ? [
            [parts.hours, 'hour'],
            [parts.minutes, 'minute'],
          ]
        : [[parts.minutes, 'minute']]
  return values
    .map(([value, unit]) =>
      new Intl.NumberFormat(getLocale(), { style: 'unit', unit, unitDisplay: 'narrow' }).format(
        value,
      ),
    )
    .join(' ')
}

// formatUsageWindow selects expiry or reset wording for a displayed quota window. One-time
// daily quotas use subscription expiry, and ordinary windows also use expiry when another
// full window would exceed the subscription lifetime. Otherwise the current window start and
// its fixed hour duration determine reset time. Invalid or elapsed duration calculations
// display the inactive-window label so the card avoids a negative countdown.
function formatUsageWindow(
  subscription: UserSubscription,
  window: ReturnType<typeof usageWindows>[number],
): string {
  if (window.key === 'daily' && isOneTimeDailyQuota(subscription)) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    return parts
      ? t('userSubscriptions.quotaEndsIn', { time: formatDurationParts(parts) })
      : t('userSubscriptions.windowNotActive')
  }
  if (isQuotaWindowEndingAtSubscriptionExpiry(subscription, window)) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    return parts
      ? t('userSubscriptions.quotaEndsIn', { time: formatDurationParts(parts) })
      : t('userSubscriptions.windowNotActive')
  }
  return t('userSubscriptions.resetIn', {
    time: formatResetTime(window.window_start, window.hours),
  })
}

// isQuotaWindowEndingAtSubscriptionExpiry reports whether another full quota window would
// overrun subscription expiry. It starts from the current window timestamp, advances one
// fixed window to the next start, then compares the end of that following window with the
// subscription expiry. The display uses this decision to describe quota ending with the
// subscription rather than promising another full reset window. Missing or invalid
// timestamps return false for ordinary reset formatting.
function isQuotaWindowEndingAtSubscriptionExpiry(
  subscription: UserSubscription,
  window: ReturnType<typeof usageWindows>[number],
): boolean {
  if (!window.window_start) return false
  const windowStart = new Date(window.window_start).getTime()
  const expiresAt = new Date(subscription.expires_at).getTime()
  if (!Number.isFinite(windowStart) || !Number.isFinite(expiresAt)) return false

  // Express quota hours as elapsed milliseconds for timestamp comparisons.
  const windowMs = window.hours * 60 * 60 * 1000
  const nextWindowStart = windowStart + windowMs
  return nextWindowStart + windowMs > expiresAt
}

// formatResetTime formats the remaining duration until a quota window resets. Missing starts
// or elapsed or invalid reset instants use the inactive-window label, and windowHours
// supplies the fixed elapsed-hour span.
function formatResetTime(windowStart: string | null, windowHours: number): string {
  if (!windowStart) return t('userSubscriptions.windowNotActive')
  const start = new Date(windowStart)
  // Reset windows advance by elapsed hours across local clock changes.
  const end = new Date(start.getTime() + windowHours * 60 * 60 * 1000)
  const parts = getRemainingDurationParts(end)
  return parts ? formatDurationParts(parts) : t('userSubscriptions.windowNotActive')
}

onMounted(() => {
  loadSubscriptions()
})
useLocaleRefresh(loadSubscriptions)
</script>

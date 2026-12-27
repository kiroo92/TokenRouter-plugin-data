<template>
  <Teleport to="body">
    <div v-if="visible" class="annual-popup" @keydown="key">
      <div
        ref="card"
        class="card-shell"
        role="dialog"
        aria-modal="true"
        aria-labelledby="annual-popup-title"
      >
        <button
          type="button"
          class="close"
          data-test="close"
          :aria-label="t('common.close')"
          @click="dismiss"
        >
          ×
        </button>
        <svg class="art" viewBox="0 0 360 236" aria-hidden="true">
          <rect width="360" height="226" :fill="COLOR.blue" />
          <circle cx="288" cy="74" r="38" :fill="COLOR.sun" />
          <path v-for="(d, i) in SPARKS" :key="i" class="spark" :d="d" :fill="COLOR.cream" />
          <g transform="translate(92 6) scale(0.25)">
            <path :d="HEAD" :fill="COLOR.cream" />
            <path :d="CHIN" :fill="COLOR.ice" />
            <path :d="NOSE" :fill="COLOR.navy" />
            <ellipse class="blink" cx="408" cy="460" rx="36" ry="29" :fill="COLOR.navy" />
          </g>
          <path d="M0 206c46-22 92 12 150 4s96-30 148-16s44 10 62 4v38H0Z" :fill="COLOR.cream" />
        </svg>
        <div class="body">
          <p class="eyebrow">{{ t('annualReport.popup.ready', { year }) }}</p>
          <h2 id="annual-popup-title">{{ t('annualReport.popup.title') }}</h2>
          <p class="mystery" aria-hidden="true">
            <span v-for="i in 4" :key="i" :style="{ '--i': i }">?</span>
          </p>
          <p class="teaser">
            {{ t('annualReport.popup.requests') }}<br />{{ t('annualReport.popup.model') }}
          </p>
        </div>
        <div class="foot">
          <button ref="primary" type="button" class="open" data-test="open" @click="openReport">
            {{ t('annualReport.popup.open') }} →
          </button>
          <button type="button" class="later" data-test="later" @click="dismiss">
            {{ t('annualReport.popup.later') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { getStats } from '@/api/usage'
import { useAnnouncementStore } from '@/stores/announcements'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { markPopupSeen, popupSeen, reportPeriod, reportTimezone } from '@/utils/annualPeriod'
import { CHIN, COLOR, HEAD, NOSE } from './bear'

// AnnualReportPopup.vue invites a signed-in reader to the year report once per
// account and year. It stays quiet for accounts without usage and yields to the
// announcement popup and the onboarding tour instead of stacking on them.

// The shell delays announcements after sign-in; open later than that.
const OPEN_DELAY_MS = 3500
const TOUR_POLL_MS = 1000
const SPARKS = [
  [40, 44, 11],
  [96, 92, 7],
  [206, 34, 6],
].map(
  ([x, y, r]) =>
    `M${x} ${y - r}Q${x} ${y} ${x + r} ${y}Q${x} ${y} ${x} ${y + r}Q${x} ${y} ${x - r} ${y}Q${x} ${y} ${x} ${y - r}Z`,
)

const { t } = useI18n()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const announcements = useAnnouncementStore()

const year = ref(0)
const pending = ref(false)
const card = ref<HTMLElement>()
const primary = ref<HTMLButtonElement>()
const visible = computed(() => pending.value && !announcements.currentPopup)
let timer: ReturnType<typeof setTimeout> | undefined

// openWhenFree holds the popup back while the guided tour owns the screen.
function openWhenFree() {
  if (document.body.classList.contains('driver-active'))
    timer = setTimeout(openWhenFree, TOUR_POLL_MS)
  else pending.value = true
}

watch(
  () => auth.user?.id,
  async (id, _previous, onCleanup) => {
    let current = true
    onCleanup(() => {
      current = false
      clearTimeout(timer)
    })
    pending.value = false
    if (!id) return
    const period = reportPeriod(
      undefined,
      reportTimezone(app.cachedPublicSettings?.server_timezone),
    )
    if (!period || popupSeen(id, period.year)) return
    try {
      const stats = await getStats({
        start_date: period.start,
        end_date: period.end,
        timezone: period.timezone,
      })
      if (!current || !stats.total_requests) return
    } catch {
      return // Without a usage answer, try again on the next visit.
    }
    year.value = period.year
    timer = setTimeout(openWhenFree, OPEN_DELAY_MS)
  },
  { immediate: true },
)
onBeforeUnmount(() => clearTimeout(timer))

watch(visible, async (open) => {
  if (!open) return
  await nextTick()
  primary.value?.focus()
})

function dismiss() {
  if (auth.user?.id) markPopupSeen(auth.user.id, year.value)
  pending.value = false
}

function openReport() {
  dismiss()
  void router.push({ path: '/annual-report', query: { year: String(year.value) } })
}

// Escape dismisses; Tab stays inside the dialog while it is open.
function key(event: KeyboardEvent) {
  if (event.key === 'Escape') return dismiss()
  if (event.key !== 'Tab') return
  const buttons = Array.from(card.value?.querySelectorAll('button') ?? [])
  const index = buttons.indexOf(document.activeElement as HTMLButtonElement)
  const next = (index + (event.shiftKey ? -1 : 1) + buttons.length) % buttons.length
  buttons[next]?.focus()
  event.preventDefault()
}
</script>
<style scoped>
.annual-popup {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: grid;
  place-items: center;
  overflow-y: auto;
  padding: 24px;
  background: rgb(6 16 32 / 62%);
}
.card-shell {
  position: relative;
  width: min(360px, 100%);
  overflow: hidden;
  border-radius: var(--radius-dialog);
  color: #0c1e37;
  text-align: center;
  transform: rotate(-1.2deg);
  animation: land 0.9s cubic-bezier(0.2, 1.2, 0.3, 1) both;
}
.close {
  position: absolute;
  top: 14px;
  right: 14px;
  width: 30px;
  height: 30px;
  border-radius: 9999px;
  background: rgb(12 30 55 / 35%);
  color: #fff9ec;
  font-size: 19px;
  line-height: 30px;
}
.art {
  display: block;
  width: 100%;
  margin-bottom: -2px;
}
.body {
  padding: 6px 24px 22px;
  background: #fff9ec;
}
.eyebrow,
.teaser {
  color: #425777;
  font-size: 13px;
  line-height: 1.7;
}
h2 {
  margin-top: 4px;
  font-size: 25px;
  font-weight: 900;
}
.mystery {
  display: flex;
  justify-content: center;
  gap: 8px;
  margin: 14px 0 12px;
}
.mystery span {
  width: 44px;
  height: 52px;
  border-radius: var(--radius-surface);
  background: #dceeff;
  color: #1464da;
  font-size: 28px;
  font-weight: 900;
  line-height: 52px;
  animation: flip 2.6s ease-in-out calc(1s + var(--i) * 0.16s) infinite;
}
.foot {
  padding: 20px 24px 10px;
  background: #0c1e37;
}
.open {
  width: 100%;
  padding: 13px 0;
  border-radius: 9999px;
  background: #ffb547;
  color: #0c1e37;
  font-size: 16px;
  font-weight: 800;
}
.later {
  padding: 10px 20px;
  color: #a1d5ff;
  font-size: 13px;
}
.blink {
  animation: blink 4.6s 1.6s infinite;
  transform-box: fill-box;
  transform-origin: center;
}
.spark {
  animation: twinkle 2.8s ease-in-out infinite alternate;
  transform-box: fill-box;
  transform-origin: center;
}
@keyframes land {
  from {
    opacity: 0;
    transform: translateY(-70px) rotate(6deg);
  }
}
@keyframes flip {
  0%,
  30%,
  100% {
    transform: rotateY(0);
  }
  15% {
    transform: rotateY(180deg);
  }
}
@keyframes blink {
  0%,
  93%,
  100% {
    transform: scaleY(1);
  }
  96% {
    transform: scaleY(0.08);
  }
}
@keyframes twinkle {
  from {
    opacity: 0.35;
    transform: scale(0.45);
  }
}
@media (prefers-reduced-motion: reduce) {
  .card-shell,
  .mystery span,
  .blink,
  .spark {
    animation: none;
  }
}
</style>

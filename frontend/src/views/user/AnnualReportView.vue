<template>
  <div v-if="phase" class="state" role="status">
    <p>{{ t(`annualReport.${phase}`) }}</p>
    <button v-if="phase === 'failed'" type="button" @click="attempt++">
      {{ t('annualReport.retry') }}
    </button>
  </div>
  <AnnualDeck
    v-else-if="report"
    :key="`${report.period.year}`"
    :pages="pages"
    :report="report"
    :site-name="siteName"
    :site-logo="logo"
  />
</template>
<script setup lang="ts">
import { computed, markRaw, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { getDashboardModels, getDashboardTrend, getStats } from '@/api/usage'
import { getResetCards } from '@/api/subscriptions'
import { getAffiliateDetail } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { sanitizeUrl } from '@/utils/url'
import { markPopupSeen, reportPeriod, reportTimezone } from '@/utils/annualPeriod'
import AnnualDeck, { type DeckPage } from './annual/AnnualDeck.vue'
import { COLOR } from '@/components/annual/bear'
import { summarize, type AnnualReport } from './annual/report'
import CacheScene from './annual/scenes/CacheScene.vue'
import CalendarScene from './annual/scenes/CalendarScene.vue'
import CoverScene from './annual/scenes/CoverScene.vue'
import HoursScene from './annual/scenes/HoursScene.vue'
import ModelsScene from './annual/scenes/ModelsScene.vue'
import MonthsScene from './annual/scenes/MonthsScene.vue'
import ResetScene from './annual/scenes/ResetScene.vue'
import TitleScene from './annual/scenes/TitleScene.vue'
import { TITLE_ART } from './annual/titleArt'
import { earnedTitles } from './annual/titles'

// AnnualReportView.vue loads the signed-in dashboard scope for the link-only
// year report and chooses which scenes the data can support. Monthly statistics
// are required; every other source only adds its own scene when available.
const app = useAppStore()
const auth = useAuthStore()
const route = useRoute()
const { t } = useI18n()

const siteName = computed(() => app.siteName)
const logo = computed(
  () => sanitizeUrl(app.siteLogo || '', { allowRelative: true, allowDataUrl: true }) || '/logo.svg',
)
const report = shallowRef<AnnualReport>()
const phase = ref<'loading' | 'failed' | 'invalid' | 'empty' | null>('loading')
const inviteCode = ref('')
const selected = ref(0)
const attempt = ref(0)

const link = computed(() => {
  const register = `${window.location.origin}/register`
  return inviteCode.value ? `${register}?aff=${encodeURIComponent(inviteCode.value)}` : register
})

const pages = computed<DeckPage[]>(() => {
  const r = report.value
  if (!r) return []
  const titles = earnedTitles(r)
  const title = TITLE_ART[(titles[selected.value] ?? titles[0]).id]
  const scene = (
    id: string,
    component: DeckPage['component'],
    bg: string,
    ink: string,
    available = true,
  ) => (available ? [{ id, component: markRaw(component), bg, ink }] : [])
  return [
    ...scene('cover', CoverScene, COLOR.blue, COLOR.cream),
    ...scene('calendar', CalendarScene, COLOR.pale, COLOR.navy, r.activeDays > 0),
    ...scene('months', MonthsScene, COLOR.cream, COLOR.navy),
    ...scene('models', ModelsScene, COLOR.blue, COLOR.cream, r.models.length > 0),
    ...scene('hours', HoursScene, COLOR.navy, COLOR.cream, r.hourTotal > 0),
    ...scene('cache', CacheScene, COLOR.cream, COLOR.navy, (r.cacheRate ?? 0) > 0),
    ...scene('reset', ResetScene, COLOR.blue, COLOR.cream, r.resetCount > 0),
    {
      id: 'title',
      component: markRaw(TitleScene),
      bg: title.page,
      ink: COLOR.cream,
      props: {
        titles,
        selected: selected.value,
        link: link.value,
        invited: inviteCode.value !== '',
        siteName: siteName.value,
        siteLogo: logo.value,
      },
      select: (index: number) => {
        selected.value = index
      },
    },
  ]
})

// Invalidate the whole result on account, calendar or year changes so a slow
// response belonging to the previous visitor never replaces the new page.
watch(
  () =>
    [
      auth.user?.id,
      route.query.year,
      app.cachedPublicSettings?.server_timezone,
      attempt.value,
    ] as const,
  async ([id, year, zone], _, onCleanup) => {
    let current = true
    onCleanup(() => {
      current = false
    })
    report.value = undefined
    inviteCode.value = ''
    selected.value = 0
    phase.value = 'loading'
    if (!id) return
    const period = reportPeriod(year, reportTimezone(zone))
    if (!period) {
      phase.value = 'invalid'
      return
    }
    const range = { start_date: period.start, end_date: period.end, timezone: period.timezone }
    try {
      const [months, models, daily, hourly, cards, affiliate] = await Promise.all([
        Promise.all(
          period.months.map((month) =>
            getStats({ start_date: month.start, end_date: month.end, timezone: period.timezone }),
          ),
        ),
        getDashboardModels(range).then(
          (response) => response.models ?? [],
          () => [],
        ),
        getDashboardTrend({ ...range, granularity: 'day' }).then(
          (response) => response.trend ?? [],
          () => [],
        ),
        getDashboardTrend({ ...range, start_date: period.hourStart, granularity: 'hour' }).then(
          (response) => response.trend ?? [],
          () => [],
        ),
        getResetCards().catch(() => []),
        app.cachedPublicSettings?.affiliate_enabled
          ? getAffiliateDetail().catch(() => null)
          : Promise.resolve(null),
      ])
      if (!current) return
      const summary = summarize(period, { months, models, daily, hourly, cards })
      if (!summary.requests) {
        phase.value = 'empty'
        return
      }
      inviteCode.value = affiliate?.aff_code ?? ''
      report.value = summary
      phase.value = null
      // Someone who has seen the report needs no invitation to it.
      markPopupSeen(id, period.year)
    } catch {
      if (current) phase.value = 'failed'
    }
  },
  { immediate: true },
)
</script>
<style scoped>
.state {
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 16px;
  min-height: 100svh;
  padding: 24px;
  --annual-surface: #1464da;
  background: var(--annual-surface);
  color: #fff9ec;
  font-size: 18px;
  text-align: center;
}
.state button {
  padding: 8px 24px;
  border: 1px solid currentcolor;
  border-radius: 9999px;
}
</style>

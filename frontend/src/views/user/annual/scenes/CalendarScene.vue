<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <g v-if="!view.m" class="a peek" style="--d: 0.9s">
        <BearHead :x="view.W - 440" :y="grid.y - 225" :scale="0.3" />
      </g>
      <g class="a rise" style="--d: 0.15s">
        <rect v-bind="grid.sheet" :fill="COLOR.cream" />
      </g>
      <template v-for="cell in grid.cells" :key="cell.date">
        <rect
          v-if="cell.unknown"
          v-bind="cell.box"
          fill="none"
          :stroke="UNKNOWN"
          stroke-dasharray="2 2"
        />
        <rect
          v-else
          v-bind="cell.box"
          class="a pop day"
          :style="{ '--d': `${cell.delay}s` }"
          :fill="cell.fill"
        >
          <title>{{ cell.label }}</title>
        </rect>
      </template>
      <text
        v-for="label in grid.labels"
        :key="label.text"
        :x="label.x"
        :y="label.y"
        :text-anchor="label.anchor"
        :font-size="view.m ? 10 : 13"
        :fill="COLOR.muted"
      >
        {{ label.text }}
      </text>
      <SnowWave
        v-if="!view.m"
        :width="view.W"
        :height="view.H"
        :y="view.H - 56"
        :color="COLOR.blue"
        :amplitude="22"
        :length="480"
        :seconds="16"
      />
    </svg>

    <div
      class="at ink-navy"
      :style="
        view.m
          ? { left: '28px', top: '84px', width: '334px' }
          : { left: '72px', top: '140px', width: `${view.W - 560}px` }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '27px' : '46px' }">
        {{ t('annualReport.calendar.lead') }}<br v-if="view.m" />
        {{ t('annualReport.calendar.streak', { count: report.streak }) }}
      </h2>
      <p v-if="!view.m" class="a rise ink-muted" style="--d: 0.3s; margin-top: 10px">
        {{ busiest }}
      </p>
      <p v-if="report.partialCalendar" class="a rise ink-muted note" style="--d: 0.4s">
        {{ t('annualReport.calendar.since', { date: day(report.firstDay) }) }}
      </p>
    </div>

    <p
      v-if="view.m"
      class="at a rise ink-muted busiest"
      :style="{ left: '28px', top: `${view.H - 62}px`, width: '334px', '--d': '0.5s' }"
    >
      {{ busiest }}
    </p>
    <p
      v-else
      class="at ink-muted legend"
      :style="{ left: `${grid.sheet.x + 30}px`, top: `${grid.sheet.y + grid.sheet.height - 36}px` }"
    >
      {{ t('annualReport.calendar.less') }}
      <i v-for="shade in [EMPTY, ...LEVELS]" :key="shade" :style="{ background: shade }" />
      {{ t('annualReport.calendar.more') }}
      <i :style="{ background: COLOR.sun }" />
      {{ t('annualReport.calendar.peak') }}
    </p>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BearHead from '../art/BearHead.vue'
import SnowWave from '../art/SnowWave.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport, CalendarDay } from '../report'
import type { View } from '../view'

// CalendarScene.vue lays the year out as tiles on an ice sheet: week columns on
// desktop, two half-year blocks of week rows on a portrait screen.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { count, day, month } = useReportFormat()

const EMPTY = '#E6EDF5'
const LEVELS = [COLOR.ice, '#6FB4F5', COLOR.blue, COLOR.deep]
const UNKNOWN = '#D5DFEB'
const HALF = 27

const busiest = computed(() =>
  t('annualReport.calendar.busiest', {
    date: day(props.report.peak?.date ?? props.report.period.start),
    count: count(props.report.peak?.amount ?? 0),
  }),
)

function shade(item: CalendarDay) {
  if (item.date === props.report.peak?.date) return COLOR.sun
  if (!item.amount) return EMPTY
  const level = Math.floor(Math.sqrt(item.amount / (props.report.peak?.amount || 1)) * 4)
  return LEVELS[Math.min(3, level)]
}

const grid = computed(() => {
  const { W, H, m } = props.view
  const days = props.report.days
  const offset = (new Date(days[0].date).getUTCDay() + 6) % 7
  const size = m ? Math.min(17.4, (H - 320) / HALF) : Math.min(25, (W - 220) / 53)
  const x = m ? 50 : (W - size * 53) / 2
  const y = m ? 226 : H * 0.5
  const right = W - 50 - size * 7
  const place = (index: number) => {
    const week = Math.floor((offset + index) / 7)
    const weekday = (offset + index) % 7
    if (!m) return { x: x + week * size, y: y + weekday * size, delay: 0.35 + week * 0.017 }
    const row = week % HALF
    return {
      x: (week < HALF ? x : right) + weekday * size,
      y: y + row * size,
      delay: 0.3 + row * 0.03,
    }
  }
  const cells = days.map((item, i) => {
    const at = place(i)
    return {
      date: item.date,
      // Days ahead, and days older than the stored records, have no known value.
      unknown: item.future || (props.report.partialCalendar && item.date < props.report.firstDay),
      delay: at.delay,
      fill: shade(item),
      box: { x: at.x, y: at.y, width: size * 0.8, height: size * 0.8, rx: size * 0.22 },
      label: t(item.amount ? 'annualReport.calendar.cell' : 'annualReport.calendar.none', {
        date: day(item.date),
        count: count(item.amount),
      }),
    }
  })
  const labels = Array.from({ length: 12 }, (_, i) => {
    const first = days.findIndex((item) => Number(item.date.slice(5, 7)) === i + 1)
    const week = Math.floor((offset + first) / 7)
    if (!m) return { text: month(i), x: x + week * size, y: y - 18, anchor: 'start' }
    const left = week < HALF
    return {
      text: month(i),
      x: left ? x - 6 : right + size * 7 + 2,
      y: y + (week % HALF) * size + size * 0.7,
      anchor: left ? 'end' : 'start',
    }
  })
  const sheet = m
    ? { x: 10, y: y - 24, width: W - 20, height: size * HALF + 40, rx: 22 }
    : { x: x - 30, y: y - 52, width: size * 53 + 54, height: size * 7 + 110, rx: 30 }
  return { y, cells, labels, sheet }
})
</script>
<style scoped>
.note {
  margin-top: 8px;
  font-size: 13px;
}
.busiest {
  text-align: center;
  font-size: 15px;
}
.legend {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
}
.legend i {
  display: inline-block;
  width: 13px;
  height: 13px;
  border-radius: var(--radius-compact);
}
</style>

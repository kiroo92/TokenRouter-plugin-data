<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <SparkleShape
        v-for="(star, i) in STARS"
        :key="i"
        :x="star[0] * view.W"
        :y="star[1] * view.H"
        :size="view.m ? 6 + (i % 3) * 2 : 9 + (i % 3) * 4"
        :color="i % 3 ? COLOR.cream : COLOR.ice"
        :delay="i * 0.35"
      />
      <line
        v-for="bar in bars"
        :key="bar.hour"
        class="a draw"
        :style="{ '--d': `${0.4 + bar.hour * 0.035}s`, '--len': bar.length }"
        :stroke-dasharray="`${bar.length} ${bar.length + 40}`"
        v-bind="bar.line"
        :stroke="bar.color"
        :stroke-width="view.m ? 11 : 22"
        stroke-linecap="round"
      >
        <title>{{ bar.hour }}:00 · {{ count(report.hours[bar.hour]) }}</title>
      </line>
      <g class="a pop" style="--d: 0.2s">
        <circle :cx="dial.x" :cy="dial.y" :r="dial.r" :fill="COLOR.cream" />
        <circle
          v-for="([x, y, r], i) in CRATERS"
          :key="i"
          :cx="dial.x + x * dial.r"
          :cy="dial.y + y * dial.r"
          :r="r * dial.r"
          fill="#F1E8D4"
        />
      </g>
      <g class="a rise" style="--d: 0.5s" text-anchor="middle">
        <text
          :x="dial.x"
          :y="dial.y + (view.m ? 6 : 12)"
          :font-size="view.m ? 32 : 60"
          font-weight="800"
          :fill="COLOR.navy"
        >
          {{ String(report.peakHour).padStart(2, '0') }}:00
        </text>
        <text
          :x="dial.x"
          :y="dial.y + (view.m ? 28 : 48)"
          :font-size="view.m ? 11 : 15"
          font-weight="600"
          :fill="COLOR.muted"
        >
          {{ t('annualReport.hours.peak') }}
        </text>
      </g>
      <text
        v-for="tick in ticks"
        :key="tick.hour"
        :x="tick.x"
        :y="tick.y"
        text-anchor="middle"
        :font-size="view.m ? 11 : 15"
        :fill="COLOR.ice"
      >
        {{ tick.hour }}:00
      </text>
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="view.H - (view.m ? 18 : 54)"
        :color="COLOR.blue"
        :amplitude="20"
        :length="420"
        :seconds="18"
      />
    </svg>

    <div
      class="at"
      :style="
        view.m
          ? { left: '28px', top: `${view.H - 184}px`, width: '334px' }
          : { left: '72px', top: `${view.H * 0.34}px`, width: `${Math.min(540, view.W - 720)}px` }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '26px' : '48px' }">
        {{ t(`annualReport.hours.${part}`) }}
        <span class="accent">{{ report.peakHour }}:00</span>
        <br />{{ t('annualReport.hours.title') }}
      </h2>
      <p
        class="a rise"
        style="--d: 0.4s; margin-top: 10px"
        :style="{ fontSize: view.m ? '14px' : '19px' }"
      >
        {{ t(`annualReport.hours.${part}Note`) }}
      </p>
      <p class="a rise ink-ice since" style="--d: 0.5s">
        {{ t('annualReport.hours.since', { date: day(report.period.hourStart) }) }}
      </p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import SnowWave from '../art/SnowWave.vue'
import SparkleShape from '../art/SparkleShape.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// HoursScene.vue draws a 24 hour dial around the moon from the stored hourly
// buckets and names the reader's busiest hour.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { count, day } = useReportFormat()

const CRATERS = [
  [-0.42, -0.38, 0.17],
  [0.5, 0.34, 0.12],
  [-0.28, 0.55, 0.08],
]
const STARS = [
  [0.08, 0.2],
  [0.3, 0.13],
  [0.46, 0.7],
  [0.55, 0.17],
  [0.94, 0.2],
  [0.9, 0.68],
  [0.12, 0.66],
]
const part = computed(() => {
  const hour = props.report.peakHour
  if (hour >= 22 || hour < 5) return 'late'
  if (hour < 10) return 'morning'
  return hour < 18 ? 'day' : 'evening'
})
const dial = computed(() => {
  const { W, H, m } = props.view
  return m
    ? { x: W / 2, y: H * 0.4, r: 62, length: Math.min(84, H * 0.11) }
    : { x: W - 450, y: H * 0.5, r: 122, length: Math.min(176, H * 0.2) }
})
const bars = computed(() => {
  const max = Math.max(...props.report.hours, 1)
  const inner = dial.value.r + (props.view.m ? 14 : 22)
  return props.report.hours.map((value, hour) => {
    const angle = ((hour + 0.5) / 24) * Math.PI * 2 - Math.PI / 2
    const length = Math.max(3, (value / max) * dial.value.length)
    const point = (radius: number) => [
      dial.value.x + Math.cos(angle) * radius,
      dial.value.y + Math.sin(angle) * radius,
    ]
    const [x1, y1] = point(inner)
    const [x2, y2] = point(inner + length)
    return {
      hour,
      length,
      line: { x1, y1, x2, y2 },
      color:
        hour === props.report.peakHour ? COLOR.sun : value / max > 0.55 ? COLOR.ice : COLOR.blue,
    }
  })
})
const ticks = computed(() =>
  [0, 6, 12, 18].map((hour) => {
    const angle = (hour / 24) * Math.PI * 2 - Math.PI / 2
    const radius = dial.value.r + dial.value.length + (props.view.m ? 30 : 52)
    return {
      hour,
      x: dial.value.x + Math.cos(angle) * radius,
      y: dial.value.y + Math.sin(angle) * radius + 5,
    }
  }),
)
</script>
<style scoped>
.since {
  margin-top: 8px;
  font-size: 12px;
  opacity: 0.8;
}
</style>

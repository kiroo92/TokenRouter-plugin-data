<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <g class="a sunup" style="--d: 0.5s">
        <circle
          :cx="view.m ? 330 : view.W * 0.66"
          :cy="view.m ? 110 : 200"
          :r="view.m ? 26 : 60"
          :fill="COLOR.sun"
        />
      </g>
      <CloudShape
        :x="view.m ? 262 : view.W * 0.76"
        :y="view.m ? 168 : 150"
        :scale="view.m ? 0.6 : 1.2"
        :color="COLOR.pale"
        :seconds="22"
      />
      <rect :y="water" :width="view.W" :height="view.H - water" :fill="COLOR.blue" />
      <g
        v-for="(berg, i) in bergs"
        :key="i"
        class="a surge"
        :style="{ '--d': `${0.25 + i * 0.07}s`, transformOrigin: `0 ${water}px` }"
      >
        <template v-if="berg.value">
          <title>{{ berg.label }}</title>
          <path :d="berg.face" :fill="berg.peak ? COLOR.blue : COLOR.ice" />
          <path :d="berg.shade" :fill="berg.peak ? COLOR.deep : COLOR.soft" />
          <path
            :d="berg.under"
            :fill="berg.peak ? COLOR.ice : COLOR.mid"
            :opacity="berg.peak ? 0.95 : 0.75"
          />
        </template>
      </g>
      <g v-for="(berg, i) in bergs" :key="`label-${i}`" text-anchor="middle">
        <text
          :x="berg.center"
          :y="view.H - (view.m ? 30 : 34)"
          :font-size="view.m ? 10 : 16"
          :font-weight="berg.peak ? 800 : 500"
          :fill="COLOR.cream"
        >
          {{ view.m ? i + 1 : month(i) }}
        </text>
        <text
          v-if="berg.peak"
          class="a pop"
          style="--d: 1.6s"
          :x="berg.tip.x"
          :y="berg.tip.y"
          :font-size="view.m ? 14 : 22"
          font-weight="800"
          :fill="COLOR.blue"
        >
          {{ count(berg.value) }}
        </text>
      </g>
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="water"
        :color="COLOR.cream"
        :amplitude="7"
        :length="240"
        :seconds="7"
        outline
      />
    </svg>

    <div
      class="at ink-navy"
      :style="
        view.m
          ? { left: '28px', top: '86px', width: '240px' }
          : { left: '72px', top: '164px', width: `${view.W * 0.55}px` }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '30px' : '54px' }">
        {{ t('annualReport.months.title', { month: month(report.peakMonth) }) }}
      </h2>
      <p class="a rise ink-muted" style="--d: 0.3s; margin-top: 10px">
        {{ t('annualReport.months.detail', { count: count(report.months[report.peakMonth]) }) }}
      </p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CloudShape from '../art/CloudShape.vue'
import SnowWave from '../art/SnowWave.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// MonthsScene.vue shows monthly requests as twelve icebergs; the height above
// the waterline carries the value and the reflection is decoration.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { count, month } = useReportFormat()

const water = computed(() => Math.round(props.view.H * (props.view.m ? 0.64 : 0.69)))

const bergs = computed(() => {
  const { W, m } = props.view
  const max = Math.max(...props.report.months, 1)
  const tallest = m ? Math.min(290, water.value - 260) : Math.min(310, water.value - 290)
  const step = (W - (m ? 24 : 168)) / 12
  const w = step * (m ? 0.92 : 0.9)
  const base = water.value
  return props.report.months.map((value, i) => {
    const h = (value / max) * tallest
    const x = (m ? 12 : 84) + i * step
    const at = (px: number, py: number) => `${x + w * px} ${base - h * py}`
    const depth = h * 0.5
    return {
      value,
      peak: i === props.report.peakMonth,
      label: t('annualReport.months.cell', { month: month(i), count: count(value) }),
      center: x + w / 2,
      tip: { x: x + w * 0.46, y: base - h - (m ? 12 : 18) },
      face: `M${x} ${base}L${at(0.22, 0.62)}L${at(0.46, 1)}L${at(0.64, 0.78)}L${at(0.78, 0.84)}L${x + w} ${base}Z`,
      shade: `M${at(0.46, 1)}L${at(0.64, 0.78)}L${at(0.78, 0.84)}L${x + w} ${base}L${x + w * 0.52} ${base}Z`,
      under: `M${x} ${base}H${x + w}L${x + w * 0.8} ${base + depth * 0.72}L${x + w * 0.5} ${base + depth}L${x + w * 0.2} ${base + depth * 0.66}Z`,
    }
  })
})
</script>

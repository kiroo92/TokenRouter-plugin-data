<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <rect :y="berg.water" :width="view.W" :height="view.H - berg.water" :fill="COLOR.blue" />
      <CloudShape
        :x="view.m ? 250 : view.W * 0.4"
        :y="view.m ? 110 : 100"
        :scale="view.m ? 0.6 : 1.1"
        :color="COLOR.pale"
        :seconds="20"
      />
      <g class="a lift" style="--d: 0.15s">
        <g class="bob" style="--t: 5s">
          <template v-for="(band, i) in berg.bands" :key="band.key">
            <clipPath :id="`${uid}-${i}`">
              <rect x="0" :y="band.top" :width="view.W" :height="band.bottom - band.top + 0.6" />
            </clipPath>
            <path :clip-path="`url(#${uid}-${i})`" :d="berg.path" :fill="band.fill">
              <title>{{ band.name }} {{ percent(band.share) }}</title>
            </path>
          </template>
          <path :d="berg.shade" :fill="COLOR.navy" opacity="0.13" pointer-events="none" />
        </g>
      </g>
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="berg.water"
        :color="COLOR.cream"
        :amplitude="8"
        :length="260"
        :seconds="8"
        outline
      />
      <g
        v-for="(band, i) in berg.bands"
        :key="band.key"
        class="a rise"
        :style="{ '--d': `${1.2 + i * 0.12}s` }"
        :fill="band.ink"
      >
        <line
          :x1="band.from"
          :y1="band.middle"
          :x2="berg.labelX - 10"
          :y2="band.labelY"
          :stroke="band.ink"
          stroke-opacity="0.35"
          stroke-width="2"
        />
        <text :x="berg.labelX" :y="band.labelY - (view.m ? 6 : 8)" :font-size="view.m ? 11 : 15">
          {{ band.name }} {{ percent(band.share) }}
        </text>
        <text
          :x="berg.labelX"
          :y="band.labelY + (view.m ? 11 : 18)"
          :font-size="view.m ? 15 : 24"
          font-weight="800"
        >
          {{ compact(band.value) }}
        </text>
      </g>
    </svg>

    <div
      class="at"
      :class="{ 'ink-navy': !view.m }"
      :style="
        view.m
          ? { left: '28px', top: `${view.H - 140}px`, width: '334px' }
          : { left: '72px', top: '140px', width: '420px' }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '27px' : '48px' }">
        {{ t('annualReport.cache.title', { pct: percent(report.cacheRate ?? 0) }) }}<br />
        {{ t('annualReport.cache.subtitle') }}
      </h2>
      <p
        class="a rise"
        :class="{ 'ink-muted': !view.m }"
        style="--d: 0.35s; margin-top: 10px"
        :style="{ fontSize: view.m ? '13px' : '19px' }"
      >
        {{ t('annualReport.cache.note') }}
      </p>
    </div>
    <p
      v-if="!view.m"
      class="at a rise total"
      :style="{ left: '72px', top: `${view.H - 76}px`, '--d': '0.45s' }"
    >
      {{ t('annualReport.cache.total', { value: compact(report.tokens) }) }}
    </p>
  </div>
</template>
<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import CloudShape from '../art/CloudShape.vue'
import SnowWave from '../art/SnowWave.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import { BERG_OUTLINE, BERG_RIDGE, cutDepth } from '../iceberg'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// CacheScene.vue splits one iceberg by token share. Cache reads are the part
// below the waterline, so the hidden bulk is the input that was not recomputed.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { compact, percent } = useReportFormat()
const uid = useId()

const berg = computed(() => {
  const { W, H, m } = props.view
  const cx = m ? 148 : W - 500
  const top = m ? 86 : 118
  const height = m ? H * 0.56 : H - 190
  const half = m ? 132 : 270
  const tok = props.report.tok
  const total = tok.output + tok.write + tok.input + tok.read || 1
  const parts = [
    { key: 'output', value: tok.output, fill: COLOR.sun, ink: COLOR.navy },
    { key: 'write', value: tok.write, fill: COLOR.soft, ink: COLOR.navy },
    { key: 'input', value: tok.input, fill: COLOR.blue, ink: COLOR.navy },
    { key: 'read', value: tok.read, fill: COLOR.ice, ink: COLOR.cream },
  ]
  const point = ([x, y]: number[]) => `${cx + x * half} ${top + y * height}`
  let above = 0
  let previous = top
  let labelY = top + 24
  const bands = parts.map((part) => {
    above += part.value / total
    const bottom = part.key === 'read' ? top + height : top + cutDepth(Math.min(1, above)) * height
    const middle = (previous + bottom) / 2
    labelY = Math.max(middle, labelY)
    const band = {
      ...part,
      name: t(`annualReport.cache.${part.key}`),
      share: part.value / total,
      top: previous,
      bottom,
      middle,
      labelY,
      from: cx + half * 0.3,
    }
    previous = bottom
    labelY += m ? 46 : 62
    return band
  })
  return {
    bands,
    water: bands[3].top,
    labelX: m ? 268 : cx + half + 40,
    path: `M${BERG_OUTLINE.map(point).join('L')}Z`,
    shade: `M${BERG_RIDGE.map(point).join('L')}Z`,
  }
})
</script>
<style scoped>
.total {
  font-size: 20px;
  font-weight: 700;
}
</style>

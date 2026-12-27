<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <g v-for="i in 7" :key="`ripple-${i}`" class="cloud" :style="{ '--t': `${8 + i}s` }">
        <path
          :d="ripple(i - 1)"
          fill="none"
          :stroke="COLOR.mid"
          stroke-width="4"
          stroke-linecap="round"
        />
      </g>
      <g
        v-for="(floe, i) in floes"
        :key="floe.name"
        class="a pop"
        :style="{ '--d': `${0.3 + i * 0.13}s` }"
      >
        <g class="bob" :style="{ '--p': `${i * 0.9}s` }">
          <title>{{ floe.name }} · {{ percent(floe.share) }}</title>
          <ellipse
            :cx="floe.x"
            :cy="floe.y + floe.depth"
            :rx="floe.r * 1.14"
            :ry="floe.r * 0.72"
            fill="none"
            :stroke="COLOR.mid"
            stroke-width="3"
          />
          <path :d="floe.side" :fill="COLOR.ice" />
          <path :d="floe.top" :fill="COLOR.cream" />
          <text
            :x="floe.x"
            :y="floe.y + floe.nameY"
            text-anchor="middle"
            :font-size="floe.nameSize"
            font-weight="700"
            :fill="COLOR.navy"
          >
            {{ floe.short }}
          </text>
          <text
            :x="floe.x"
            :y="floe.y + floe.shareY"
            text-anchor="middle"
            :font-size="floe.shareSize"
            font-weight="800"
            :fill="COLOR.blue"
          >
            {{ percent(floe.share) }}
          </text>
        </g>
      </g>
    </svg>

    <div
      class="at"
      :style="
        view.m
          ? { left: '28px', top: '86px', width: '334px' }
          : { left: '72px', top: `${view.H * 0.34}px`, width: '440px' }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '24px' : '48px' }">
        {{ t('annualReport.models.title') }}
      </h2>
      <p class="headline a rise ink-ice name" :class="{ small: view.m }" style="--d: 0.3s">
        {{ report.models[0].name }}
      </p>
      <p v-if="!view.m" class="a rise" style="--d: 0.45s; margin-top: 16px; font-size: 20px">
        {{ t('annualReport.models.share', { pct: percent(report.topShare) }) }}
      </p>
      <p class="a rise" style="--d: 0.5s" :style="{ fontSize: view.m ? '14px' : '20px' }">
        {{ t('annualReport.models.total', { count: report.modelCount }) }}
      </p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// ModelsScene.vue floats the most used models as ice floes whose area follows
// their request share; everything beyond the top five shares one floe.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { percent } = useReportFormat()

// Irregular but stable outlines, one per floe.
function outline(x: number, y: number, r: number, seed: number) {
  const points = Array.from({ length: 11 }, (_, i) => {
    const angle = (i / 11) * Math.PI * 2
    const noise = Math.abs((Math.sin((seed + 1) * 12.9898 + i * 78.233) * 43758.5453) % 1)
    const k = 0.86 + noise * 0.2
    const px = x + Math.cos(angle) * r * k
    const py = y + Math.sin(angle) * r * 0.6 * k
    return `${px.toFixed(1)} ${py.toFixed(1)}`
  })
  return `M${points.join('L')}Z`
}

function ripple(i: number) {
  const { W, H, m } = props.view
  const x = (i * 397 + 80) % W
  const y = (m ? 220 : 110) + ((i * 263) % (H - (m ? 260 : 160)))
  return `M${x} ${y}q18 -9 36 0t36 0`
}

const floes = computed(() => {
  const { W, H, m } = props.view
  const shown = props.report.models
  const others = props.report.modelCount - shown.length
  const items = shown.map((item) => ({ name: item.name, share: item.share }))
  if (others > 0)
    items.push({
      name: t('annualReport.models.others', { count: others }),
      share: 1 - shown.reduce((total, item) => total + item.share, 0),
    })
  const spots = m
    ? [
        [195, 0.4],
        [96, 0.57],
        [294, 0.6],
        [104, 0.74],
        [292, 0.77],
        [196, 0.89],
      ].map(([x, y]) => [x, y * H])
    : [
        [270, 0.36],
        [650, 0.27],
        [610, 0.6],
        [190, 0.68],
        [730, 0.82],
        [420, 0.83],
      ].map(([x, y]) => [W - 880 + x, y * H])
  return items.map((item, i) => {
    const [x, y] = spots[i]
    const first = i === 0
    const r = Math.max(m ? 46 : 86, (m ? 150 : 330) * Math.sqrt(item.share))
    const depth = m ? 10 : 20
    const limit = first ? 22 : m ? 18 : 19
    return {
      ...item,
      short: item.name.length > limit ? `${item.name.slice(0, limit - 1)}…` : item.name,
      x,
      y,
      r,
      depth,
      top: outline(x, y, r, i),
      side: outline(x, y + depth, r, i),
      nameY: first ? (m ? 4 : 0) : m ? 0 : -2,
      nameSize: first ? (m ? 12 : 21) : m ? (item.name.length > 15 ? 9 : 10.5) : 15,
      shareY: first ? (m ? 26 : 40) : m ? 16 : 24,
      shareSize: first ? (m ? 18 : 32) : m ? 12 : 20,
    }
  })
})
</script>
<style scoped>
.name {
  font-size: 38px;
  overflow-wrap: anywhere;
}
.name.small {
  font-size: 26px;
}
</style>

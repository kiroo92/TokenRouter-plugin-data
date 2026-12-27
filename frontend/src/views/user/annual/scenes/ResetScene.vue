<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`">
      <CloudShape
        :x="view.W * 0.12"
        :y="view.m ? view.H * 0.3 : 120"
        :scale="view.m ? 0.7 : 1.1"
        :color="COLOR.ice"
        :opacity="0.3"
        :seconds="23"
      />
      <g class="a peek" style="--d: 1.5s">
        <BearHead v-bind="bear" body />
      </g>
      <g v-for="card in cards" :key="card.n" :transform="card.transform">
        <g class="a drop" :style="{ '--d': `${0.35 + card.n * 0.14}s` }">
          <g class="bob" :style="{ '--p': `${card.n * 0.6}s`, '--t': '3.4s' }">
            <g :transform="`scale(${card.scale})`">
              <rect
                x="-66"
                y="-92"
                width="150"
                height="207"
                rx="18"
                :fill="COLOR.navy"
                opacity="0.22"
              />
              <rect
                x="-75"
                y="-103"
                width="150"
                height="207"
                rx="18"
                :fill="card.last ? COLOR.sun : COLOR.cream"
              />
              <g transform="translate(0 -26)">
                <line
                  v-for="j in 3"
                  :key="j"
                  x1="-24"
                  x2="24"
                  :transform="`rotate(${(j - 1) * 60})`"
                  :stroke="card.last ? COLOR.navy : COLOR.blue"
                  stroke-width="7"
                  stroke-linecap="round"
                />
              </g>
              <g text-anchor="middle" :fill="COLOR.navy">
                <text y="44" font-size="20" font-weight="800">
                  {{ t('annualReport.reset.card') }}
                </text>
                <text y="76" font-size="15" opacity="0.6">No.{{ card.n + 1 }}</text>
              </g>
            </g>
          </g>
        </g>
      </g>
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="view.H - (view.m ? 48 : 70)"
        :color="COLOR.navy"
        :amplitude="22"
        :length="440"
        :seconds="17"
      />
    </svg>

    <div
      class="at"
      :style="
        view.m
          ? { left: '28px', top: '96px', width: '334px' }
          : { left: '72px', top: `${view.H * 0.33}px`, width: '480px' }
      "
    >
      <h2 class="headline a rise" :style="{ fontSize: view.m ? '30px' : '52px' }">
        {{ t('annualReport.reset.title', { count: report.resetCount }) }}<br />
        <span class="accent">
          {{ t('annualReport.reset.restored', { credit: money(report.restored) }) }}
        </span>
      </h2>
      <p
        class="a rise"
        style="--d: 0.4s; margin-top: 12px"
        :style="{ fontSize: view.m ? '14px' : '19px' }"
      >
        {{ t('annualReport.reset.note') }}
      </p>
      <p class="a rise ink-ice quota" style="--d: 0.5s">{{ t('annualReport.reset.quota') }}</p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BearHead from '../art/BearHead.vue'
import CloudShape from '../art/CloudShape.vue'
import SnowWave from '../art/SnowWave.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// ResetScene.vue drops one card per redeemed reset, up to nine; the headline
// keeps the exact count and restored quota.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { money } = useReportFormat()

const bear = computed(() => {
  const { W, H, m } = props.view
  return m ? { x: 15, y: H - 215, scale: 0.33 } : { x: W - 780, y: H - 330, scale: 0.5 }
})
const cards = computed(() => {
  const { W, H, m } = props.view
  const total = Math.min(props.report.resetCount, 9)
  const columns = Math.min(total, 3)
  const rows = Math.ceil(total / 3)
  // Short phones have less room between the copy and the bear.
  const width = m ? (rows > 2 || H < 760 ? 72 : 96) : rows > 2 ? 100 : 136
  const gapX = width * 1.22
  const gapY = width * 1.38 * 1.12
  const cx = m ? W / 2 : W - 450
  const cy = m ? H * 0.54 : H * 0.4
  return Array.from({ length: total }, (_, i) => {
    const x = cx + ((i % 3) - (columns - 1) / 2) * gapX
    const y = cy + (Math.floor(i / 3) - (rows - 1) / 2) * gapY - (i % 3 === 1 ? 12 : 0)
    return {
      n: i,
      last: i === total - 1,
      scale: width / 150,
      transform: `translate(${x} ${y}) rotate(${[-6, 2, 7, 5, -3, -7][i % 6]})`,
    }
  })
})
</script>
<style scoped>
.quota {
  margin-top: 8px;
  font-size: 12px;
}
</style>

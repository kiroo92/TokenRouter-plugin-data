<template>
  <div class="scene">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`" aria-hidden="true">
      <g class="a sunup" style="--d: 0.2s">
        <circle
          :cx="view.m ? 300 : view.W - 290"
          :cy="view.m ? view.H * 0.4 : 250"
          :r="view.m ? 50 : 86"
          :fill="COLOR.ice"
          opacity="0.38"
        />
      </g>
      <CloudShape
        :x="view.m ? 230 : view.W * 0.42"
        :y="view.m ? 90 : 120"
        :scale="view.m ? 0.8 : 1.3"
        :color="COLOR.ice"
        :opacity="0.28"
        :seconds="24"
      />
      <g class="a enter" style="--d: 0.15s">
        <BearHead v-bind="bear" body />
      </g>
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="view.H - (view.m ? 180 : 122)"
        :color="COLOR.navy"
        :amplitude="view.m ? 20 : 34"
        :length="view.m ? 390 : 720"
        :seconds="view.m ? 14 : 22"
      />
    </svg>

    <div
      class="at"
      :style="
        view.m
          ? { left: '28px', top: '96px', width: '334px' }
          : { left: '72px', top: '178px', width: '640px' }
      "
    >
      <p class="a rise lead" :class="{ small: view.m }">
        {{ t(byDay ? 'annualReport.cover.lead' : 'annualReport.cover.leadRequests') }}
      </p>
      <p class="a rise figure" :class="{ small: view.m, long: !byDay }" style="--d: 0.25s">
        <CountUp :value="byDay ? report.activeDays : report.requests" :format="count" />
        <span class="unit">
          {{ t(byDay ? 'annualReport.cover.days' : 'annualReport.cover.requestUnit') }}
        </span>
      </p>
      <p v-if="byDay" class="a rise ink-ice since" style="--d: 0.55s">
        {{
          t(report.partialCalendar ? 'annualReport.cover.partial' : 'annualReport.cover.first', {
            date: day(report.firstDay),
          })
        }}
      </p>
    </div>

    <dl class="at stats" :class="{ small: view.m }">
      <div
        v-for="(item, i) in stats"
        :key="item.label"
        class="a rise"
        :style="{ '--d': `${0.7 + i * 0.08}s` }"
      >
        <dd><CountUp :value="item.value" :format="item.format" /></dd>
        <dt class="ink-ice">{{ item.label }}</dt>
      </div>
    </dl>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BearHead from '../art/BearHead.vue'
import CloudShape from '../art/CloudShape.vue'
import CountUp from '../art/CountUp.vue'
import SnowWave from '../art/SnowWave.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import type { View } from '../view'

// CoverScene.vue opens the report with the number of active days. When no daily
// record is stored any more, the headline falls back to the request total.
const props = defineProps<{ report: AnnualReport; view: View }>()
const { t } = useI18n()
const { count, compact, day } = useReportFormat()

const byDay = computed(() => props.report.activeDays > 0)
const bear = computed(() => {
  const { W, H, m } = props.view
  if (!m) return { x: W - 800, y: H - 790, scale: 0.82 }
  const scale = Math.min(0.43, (H - 500) / 800)
  return { x: 10, y: H - 160 - scale * 960, scale }
})
const stats = computed(() => {
  const r = props.report
  const items = [
    { label: t('annualReport.cover.requests'), value: r.requests, format: count },
    { label: t('annualReport.cover.tokens'), value: r.tokens, format: compact },
    { label: t('annualReport.cover.models'), value: r.modelCount, format: count },
    { label: t('annualReport.cover.streak'), value: r.streak, format: count },
  ]
  return items.filter((item) => item.value > 0)
})
</script>
<style scoped>
.lead {
  font-size: 34px;
  font-weight: 600;
}
.lead.small {
  font-size: 22px;
}
.figure {
  margin: 4px 0;
  font-size: 260px;
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.04em;
  white-space: nowrap;
}
.figure.small {
  font-size: 150px;
}
.figure.long {
  font-size: 130px;
}
.figure.long.small {
  font-size: 62px;
}
.unit {
  margin-left: 8px;
  font-size: 54px;
  letter-spacing: 0;
}
.figure.small .unit {
  font-size: 30px;
}
.since {
  font-size: 18px;
}
.stats {
  bottom: 22px;
  left: 72px;
  display: flex;
  gap: 56px;
}
.stats dd {
  margin: 0;
  font-size: 32px;
  font-weight: 700;
}
.stats dt {
  font-size: 14px;
}
.stats.small {
  right: 28px;
  bottom: 24px;
  left: 28px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px 24px;
}
.stats.small dd {
  font-size: 27px;
}
.stats.small dt {
  font-size: 12px;
}
</style>

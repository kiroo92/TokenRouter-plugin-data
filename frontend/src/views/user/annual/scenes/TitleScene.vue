<template>
  <div class="scene" :style="{ background: art.page }">
    <svg class="art" :viewBox="`0 0 ${view.W} ${view.H}`" aria-hidden="true">
      <SparkleShape
        v-for="(star, i) in STARS"
        :key="i"
        :x="star[0] * view.W"
        :y="star[1] * view.H"
        :size="view.m ? 6 : 11"
        :color="COLOR.cream"
        :delay="i * 0.4"
      />
      <SnowWave
        :width="view.W"
        :height="view.H"
        :y="view.H - (view.m ? 26 : 54)"
        color="#FFFFFF22"
        :amplitude="24"
        :length="520"
        :seconds="20"
      />
    </svg>

    <div class="share" :class="{ portrait: view.m }" :style="{ '--page': art.page }">
      <div class="who">
        <p class="a rise" style="--d: 0.15s">{{ t('annualReport.share.label') }}</p>
        <h2 class="a rise" style="--d: 0.25s">{{ name }}</h2>
        <p class="a rise line" style="--d: 0.4s">{{ line }}</p>
        <div v-if="titles.length > 1" class="a rise unlocked" style="--d: 0.5s">
          <span>{{ t('annualReport.share.unlocked', { count: titles.length }) }}</span>
          <button type="button" data-test="next-title" @click="next">
            {{ t('annualReport.share.next') }} ({{ selected + 1 }}/{{ titles.length }})
          </button>
        </div>
      </div>
      <div class="frame">
        <img
          v-if="card"
          class="share-card"
          :src="card"
          :alt="t('annualReport.share.alt', { year: report.period.year, name })"
        />
      </div>
      <div class="actions a rise" style="--d: 0.55s">
        <button type="button" data-test="save" :disabled="!card" @click="save">
          {{ t('annualReport.share.save') }}
        </button>
        <button type="button" class="ghost" data-test="copy" @click="copy">
          {{ t(invited ? 'annualReport.share.copy' : 'annualReport.share.copyPlain') }}
        </button>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import SnowWave from '../art/SnowWave.vue'
import SparkleShape from '../art/SparkleShape.vue'
import { COLOR } from '@/components/annual/bear'
import { useReportFormat } from '../format'
import type { AnnualReport } from '../report'
import { renderShareCard } from '../shareCard'
import { TITLE_ART } from '../titleArt'
import type { EarnedTitle } from '../titles'
import type { View } from '../view'

// TitleScene.vue closes the report: the headline title, a card rendered locally
// with the reader's invite link, and buttons to save it or copy that link.
const props = defineProps<{
  report: AnnualReport
  view: View
  titles: EarnedTitle[]
  selected: number
  link: string
  invited: boolean // Whether the link carries the reader's invite code.
  siteName: string
  siteLogo: string
}>()
const emit = defineEmits<{ select: [index: number] }>()
const { t, locale } = useI18n()
const { count, compact } = useReportFormat()
const { copyToClipboard } = useClipboard()

const STARS = [
  [0.06, 0.2],
  [0.4, 0.14],
  [0.52, 0.78],
  [0.93, 0.2],
  [0.94, 0.72],
]
const title = computed(() => props.titles[props.selected] ?? props.titles[0])
const art = computed(() => TITLE_ART[title.value.id])
const name = computed(() => t(`annualReport.titles.${title.value.id}.name`))
const line = computed(() => t(`annualReport.titles.${title.value.id}.line`, title.value.params))
const card = ref('')

// Only the newest render may land when the reader flips titles quickly.
watch(
  () => [title.value.id, locale.value, props.link] as const,
  async (_value, _previous, onCleanup) => {
    let current = true
    onCleanup(() => {
      current = false
    })
    const r = props.report
    const image = await renderShareCard({
      title: title.value.id,
      siteName: props.siteName,
      logo: props.siteLogo,
      eyebrow: t('annualReport.share.eyebrow', { year: r.period.year }),
      name: name.value,
      line: line.value,
      stats: [
        { value: compact(r.tokens), label: t('annualReport.share.tokens') },
        { value: count(r.requests), label: t('annualReport.share.requests') },
        ...(r.activeDays
          ? [{ value: count(r.activeDays), label: t('annualReport.share.days') }]
          : []),
        ...(r.models.length
          ? [{ value: r.models[0].name, label: t('annualReport.share.model') }]
          : []),
      ],
      footnote: t('annualReport.yearTitle', { year: r.period.year }),
      slogan: t('annualReport.share.slogan'),
      tagline: t('annualReport.share.tagline'),
      link: props.link,
    }).catch(() => '')
    if (current) card.value = image
  },
  { immediate: true },
)

function next() {
  emit('select', (props.selected + 1) % props.titles.length)
}
function save() {
  const anchor = document.createElement('a')
  anchor.href = card.value
  anchor.download = `${props.report.period.year}-${name.value}.png`
  anchor.click()
}
function copy() {
  void copyToClipboard(props.link, t('annualReport.share.copied'))
}
</script>
<style scoped>
.share {
  position: absolute;
  inset: 0;
  display: grid;
  grid-template:
    'who frame' auto
    'actions frame' auto / 1fr auto;
  align-content: center;
  column-gap: 72px;
  padding: 0 150px 0 140px;
  color: var(--annual-cream);
}
.who {
  grid-area: who;
  align-self: end;
  font-size: 20px;
  line-height: 1.7;
}
.who h2 {
  margin: 2px 0 12px;
  font-size: 80px;
  font-weight: 900;
  line-height: 1.2;
}
.line {
  max-width: 26em;
  text-wrap: pretty;
}
.unlocked {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 14px;
  font-size: 14px;
}
.unlocked button {
  padding: 6px 16px;
  border: 1px solid currentcolor;
  border-radius: 9999px;
}
.frame {
  grid-area: frame;
  align-self: center;
  width: 396px;
  height: 763px;
}
.share-card {
  width: 100%;
  height: 100%;
  border-radius: var(--radius-dialog);
  object-fit: contain;
  animation: land 1.1s cubic-bezier(0.2, 1.2, 0.3, 1) 0.45s both;
}
@keyframes land {
  from {
    opacity: 0;
    transform: translateY(-70px) rotate(6deg);
  }
}
.actions {
  grid-area: actions;
  align-self: start;
  display: flex;
  gap: 16px;
  margin-top: 30px;
}
.actions button {
  padding: 15px 32px;
  border: 2px solid var(--annual-cream);
  border-radius: 9999px;
  background: var(--annual-cream);
  color: var(--page);
  font-size: 17px;
  font-weight: 700;
}
.actions button.ghost {
  background: transparent;
  color: var(--annual-cream);
}
.share.portrait {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 68px 22px 26px;
}
.portrait .who {
  align-self: stretch;
  font-size: 13px;
  line-height: 1.55;
  text-align: center;
}
.portrait .who h2 {
  margin: 0 0 4px;
  font-size: 34px;
}
.portrait .line {
  margin: 0 auto;
}
.portrait .unlocked {
  justify-content: center;
  margin-top: 8px;
  font-size: 12px;
}
.portrait .frame {
  flex: 1;
  width: 100%;
  height: auto;
  min-height: 0;
}
.portrait .actions {
  align-self: center;
  gap: 10px;
  margin: 0;
}
.portrait .actions button {
  padding: 11px 20px;
  font-size: 14px;
}
</style>

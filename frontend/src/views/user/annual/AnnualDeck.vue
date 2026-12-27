<template>
  <main
    class="annual"
    :style="{ '--ink': page.ink, background: page.bg }"
    @wheel.prevent="wheel"
    @touchstart.passive="startTouch"
    @touchend.passive="endTouch"
    @touchcancel="touchStart = null"
  >
    <header class="brand">
      <img :src="siteLogo" alt="" />
      <strong>{{ siteName }}</strong>
    </header>
    <div class="meta">{{ t('annualReport.yearTitle', { year: report.period.year }) }}</div>

    <div
      class="stage"
      :style="{
        width: `${view.W}px`,
        height: `${view.H}px`,
        transform: `translateX(${view.left}px) scale(${view.scale})`,
      }"
    >
      <Transition :name="direction" :duration="900">
        <section
          :key="page.id"
          class="slide"
          :style="{ background: page.bg, '--base': turned ? '0.4s' : '0s' }"
          :aria-label="t(`annualReport.pages.${page.id}`)"
        >
          <svg class="crest" viewBox="0 0 1440 56" preserveAspectRatio="none" aria-hidden="true">
            <path
              d="M0 40C160 6 340 4 520 26S900 58 1100 34S1340 6 1440 22V56H0Z"
              :fill="page.bg"
            />
          </svg>
          <component
            :is="page.component"
            :report="report"
            :view="view"
            v-bind="page.props"
            @select="page.select?.($event)"
          />
        </section>
      </Transition>
    </div>

    <nav class="rail" :aria-label="t('annualReport.chapters')">
      <button
        v-for="(item, i) in pages"
        :key="item.id"
        type="button"
        :class="{ on: i === index }"
        :aria-label="t(`annualReport.pages.${item.id}`)"
        :aria-current="i === index ? 'page' : undefined"
        @click="go(i)"
      />
    </nav>
    <div class="bars" aria-hidden="true">
      <i v-for="(item, i) in pages" :key="item.id" :class="{ done: i <= index }" />
    </div>
  </main>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AnnualReport } from './report'
import { useView } from './view'
import './annual.css'

// AnnualDeck.vue shows one scene per screen. One wheel gesture, swipe or key
// press turns one page; the next scene floods up behind a snow crest and going
// back drains the current one away.
export interface DeckPage {
  id: string
  bg: string // Scene background, also the colour of its snow crest.
  ink: string // Colour of the fixed brand and progress chrome.
  component: Component
  props?: Record<string, unknown>
  select?: (value: number) => void
}

const props = defineProps<{
  pages: DeckPage[]
  report: AnnualReport
  siteName: string
  siteLogo: string
}>()
const { t } = useI18n()
const view = useView()
const index = ref(0)
const turned = ref(false)
const direction = ref<'flood' | 'drain'>('flood')
const page = computed(() => props.pages[Math.min(index.value, props.pages.length - 1)])

let lockedUntil = 0
let travelled = 0
let lastWheel = 0

function go(next: number) {
  const target = Math.min(Math.max(next, 0), props.pages.length - 1)
  if (target === index.value) return
  direction.value = target > index.value ? 'flood' : 'drain'
  turned.value = true
  index.value = target
}

// Trackpad inertia keeps extending the lock so one gesture never skips a page.
function wheel(event: WheelEvent) {
  if (event.ctrlKey) return
  const now = performance.now()
  if (now < lockedUntil) {
    lockedUntil = Math.max(lockedUntil, now + 180)
    return
  }
  if (now - lastWheel > 220) travelled = 0
  lastWheel = now
  travelled += event.deltaY
  if (Math.abs(travelled) > 28) {
    go(index.value + Math.sign(travelled))
    travelled = 0
    lockedUntil = now + 950
  }
}

let touchStart: number | null = null
function startTouch(event: TouchEvent) {
  touchStart = event.touches[0].clientY
}
function endTouch(event: TouchEvent) {
  if (touchStart === null) return
  const distance = touchStart - event.changedTouches[0].clientY
  if (Math.abs(distance) > 46) go(index.value + Math.sign(distance))
  touchStart = null
}

function key(event: KeyboardEvent) {
  if (event.key === ' ' && event.target instanceof HTMLButtonElement) return
  const forward = ['ArrowDown', 'ArrowRight', 'PageDown', ' '].includes(event.key)
  const back = ['ArrowUp', 'ArrowLeft', 'PageUp'].includes(event.key)
  if (forward) go(index.value + 1)
  else if (back) go(index.value - 1)
  else if (event.key === 'Home') go(0)
  else if (event.key === 'End') go(props.pages.length - 1)
  else return
  event.preventDefault()
}
onMounted(() => window.addEventListener('keydown', key))
onBeforeUnmount(() => window.removeEventListener('keydown', key))
</script>
<style scoped>
.brand,
.meta,
.rail,
.bars {
  position: absolute;
  z-index: var(--annual-chrome);
  color: var(--ink);
  transition: color 0.5s 0.35s;
}
.brand {
  top: 28px;
  left: max(20px, 5vw);
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 18px;
}
.brand img {
  width: 38px;
  height: 38px;
  border-radius: 9999px;
  box-shadow: 0 0 0 2px currentcolor;
  object-fit: cover;
}
.meta {
  top: 39px;
  right: max(20px, 5vw);
  font-size: 13px;
  opacity: 0.75;
}
.rail {
  top: 50%;
  right: 22px;
  display: grid;
  gap: 9px;
  transform: translateY(-50%);
}
.rail button {
  width: 8px;
  height: 8px;
  border-radius: 9999px;
  background: currentcolor;
  opacity: 0.3;
  transition:
    height 0.45s,
    opacity 0.45s;
}
.rail button.on {
  height: 30px;
  opacity: 1;
}
.bars {
  display: none;
}
@media (max-aspect-ratio: 1/1) {
  .brand {
    top: 22px;
    font-size: 16px;
  }
  .brand img {
    width: 32px;
    height: 32px;
  }
  .meta {
    top: 30px;
    font-size: 12px;
  }
  .rail {
    display: none;
  }
  .bars {
    top: 9px;
    right: 20px;
    left: 20px;
    display: flex;
    gap: 4px;
  }
  .bars i {
    flex: 1;
    height: 3px;
    border-radius: 9999px;
    background: currentcolor;
    opacity: 0.25;
    transition: opacity 0.4s;
  }
  .bars i.done {
    opacity: 1;
  }
}
</style>

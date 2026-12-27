<template>
  <!-- A fixed 720x440 drawing scales with its column; narrow screens stack the cards instead. -->
  <div ref="box" class="scene" @mouseleave="paused = false" @focusout="paused = false">
    <div class="stage" :style="{ '--stage-scale': scale }">
      <div class="scene-card request">
        <p class="request-head">
          <span class="text-link">{{ t('home.landing.scene.request') }}</span>
          <span :key="active" class="request-status">200 OK</span>
        </p>
        <pre class="request-body">{{ requestSample }}</pre>
      </div>

      <svg class="wires" viewBox="0 0 720 440" aria-hidden="true">
        <path class="wire wire-active" :d="`M272 ${HUB_Y}H362`" />
        <path
          v-for="(card, index) in cards"
          :key="card.route.vendor"
          class="wire"
          :class="{ 'wire-active': index === active }"
          :d="card.wire"
        />
        <!-- Re-keying the dot restarts its travel for every newly selected route. -->
        <circle
          :key="active"
          class="pulse"
          r="5"
          :style="{ offsetPath: `path('M272 ${HUB_Y}H362 ${cards[active]?.travel ?? ''}')` }"
        />
      </svg>

      <div class="hub">
        <img :src="logo" :alt="siteName" class="h-full w-full rounded-full object-contain" />
      </div>
      <p class="hub-name truncate">{{ siteName }}</p>

      <button
        v-for="(card, index) in cards"
        :key="card.route.vendor"
        type="button"
        class="scene-card upstream"
        :style="{ '--card-top': `${card.top}px` }"
        :aria-pressed="index === active"
        @mouseenter="select(index)"
        @focus="select(index)"
        @click="select(index)"
      >
        <span class="flex items-center gap-2.5 text-sm font-semibold">
          <ProviderIcon :brand="card.route.vendor" size="20px" />
          <span class="truncate">{{ card.route.vendor }}</span>
        </span>
        <code class="upstream-path">{{ PROTOCOL_PATHS[card.route.protocol] }}</code>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
// LandingRouteScene.vue animates one API request travelling through the gateway to a
// model developer. Hover, focus or click holds a route; reduced motion shows the first.

import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ProtocolID } from '@/api/protocols.types'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import type { LandingRoute } from './landingCatalog'

const props = defineProps<{
  routes: LandingRoute[] // Upstream cards in display order.
  logo: string // Gateway node artwork.
  siteName: string // Gateway node label.
}>()

const { t } = useI18n()

const PROTOCOL_PATHS: Partial<Record<ProtocolID, string>> = {
  anthropic_messages: '/v1/messages',
  openai_responses: '/v1/responses',
  openai_chat_completions: '/v1/chat/completions',
  gemini_generate_content: '/v1beta/models/{model}:generateContent',
}

const STAGE_WIDTH = 720
const STAGE_HEIGHT = 440
const HUB_Y = 220
const CARD_HEIGHT = 74
const CARD_STEP = 84
const ROUTE_INTERVAL_MS = 2600

const box = ref<HTMLElement | null>(null)
const scale = ref(1)
const active = ref(0)
const paused = ref(false)

// cards centers the upstream column vertically and precomputes each connector.
const cards = computed(() => {
  const first = (STAGE_HEIGHT - (props.routes.length * CARD_STEP - (CARD_STEP - CARD_HEIGHT))) / 2
  return props.routes.map((route, index) => {
    const top = first + index * CARD_STEP
    const middle = top + CARD_HEIGHT / 2
    const travel = `L398 ${HUB_Y}C445 ${HUB_Y} 438 ${middle} 488 ${middle}`
    return { route, top, travel, wire: `M398 ${HUB_Y}${travel.slice(travel.indexOf('C'))}` }
  })
})

const requestSample = computed(() => {
  const route = props.routes[active.value]
  if (!route) return ''
  if (route.protocol === 'gemini_generate_content') {
    return `POST /v1beta/models/\n  ${route.model}:generateContent\n{\n  "contents": [...]\n}`
  }
  return `POST ${PROTOCOL_PATHS[route.protocol]}\n{\n  "model": "${route.model}",\n  "stream": true\n}`
})

// select holds the chosen route until the pointer or focus leaves the scene.
function select(index: number) {
  paused.value = true
  active.value = index
}

// A shorter catalog can arrive after the rotation has advanced past its end.
watch(
  () => props.routes,
  () => (active.value = 0),
)

let timer: number | undefined
let observer: ResizeObserver | undefined

onMounted(() => {
  observer = new ResizeObserver(([entry]) => {
    if (entry) scale.value = entry.contentRect.width / STAGE_WIDTH
  })
  if (box.value) observer.observe(box.value)
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  timer = window.setInterval(() => {
    if (!paused.value && props.routes.length > 0) {
      active.value = (active.value + 1) % props.routes.length
    }
  }, ROUTE_INTERVAL_MS)
})

onUnmounted(() => {
  observer?.disconnect()
  window.clearInterval(timer)
})
</script>

<style scoped>
/* Narrow screens: a two-column grid with the request and gateway spanning both. */
.scene {
  min-width: 0;
}

.stage {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.wires,
.hub-name {
  display: none;
}

.scene-card {
  min-width: 0;
  border: 1px solid theme('colors.primary.500 / 18%');
  border-radius: var(--radius-surface);
  background: var(--surface-base);
  text-align: left;
}

.request {
  grid-column: 1 / -1;
  padding: 16px 12px;
}

.request-head {
  display: flex;
  justify-content: space-between;
  @apply text-xs font-semibold;
}

.request-status {
  @apply font-mono text-emerald-600 dark:text-emerald-300;
  animation: status-arrive 1.2s var(--motion-ease);
}

.request-body {
  overflow: hidden;
  padding-top: 10px;
  text-overflow: ellipsis;
  @apply font-mono text-xs leading-6;
}

.hub {
  grid-column: 1 / -1;
  justify-self: center;
  width: 60px;
  height: 60px;
  margin: 10px 0;
  padding: 6px;
  border-radius: 9999px;
  background: var(--surface-base);
  box-shadow: 0 0 0 10px theme('colors.primary.500 / 10%');
}

.upstream {
  padding: 12px 14px;
  cursor: pointer;
  transition:
    border-color var(--motion-layout) var(--motion-ease),
    transform var(--motion-layout) var(--motion-ease);
}

.upstream[aria-pressed='true'] {
  border-color: theme('colors.primary.600');
  box-shadow: 0 0 0 1px theme('colors.primary.600');
}

.upstream-path {
  display: block;
  overflow: hidden;
  margin-top: 4px;
  text-overflow: ellipsis;
  white-space: nowrap;
  @apply text-xs text-gray-500 dark:text-dark-400;
}

@screen sm {
  .scene {
    position: relative;
    aspect-ratio: 720 / 440;
  }

  .stage {
    position: absolute;
    top: 0;
    left: 0;
    display: block;
    width: 720px;
    height: 440px;
    transform: scale(var(--stage-scale));
    transform-origin: 0 0;
  }

  .wires {
    position: absolute;
    inset: 0;
    display: block;
    overflow: visible;
  }

  .request {
    position: absolute;
    top: 138px;
    left: 0;
    width: 272px;
  }

  .hub {
    position: absolute;
    top: 184px;
    left: 326px;
    width: 72px;
    height: 72px;
    margin: 0;
  }

  .hub-name {
    position: absolute;
    top: 284px;
    left: 302px;
    display: block;
    width: 120px;
    text-align: center;
    @apply text-sm font-bold;
  }

  .upstream {
    position: absolute;
    top: var(--card-top);
    left: 488px;
    width: 232px;
    height: 74px;
  }

  .upstream[aria-pressed='true'] {
    transform: translateX(-6px);
  }

  .upstream-path {
    margin-left: 30px;
  }
}

.wire {
  fill: none;
  stroke: theme('colors.primary.700 / 55%');
  stroke-width: 1.3;
  stroke-dasharray: 4 7;
}

.wire-active {
  stroke: theme('colors.primary.600');
  stroke-width: 2.4;
  stroke-dasharray: none;
}

.pulse {
  fill: theme('colors.primary.600');
  opacity: 0;
  animation: pulse-travel 1.1s var(--motion-ease);
}

@keyframes pulse-travel {
  from {
    offset-distance: 0%;
    opacity: 1;
  }

  to {
    offset-distance: 100%;
    opacity: 1;
  }
}

@keyframes status-arrive {
  0%,
  90% {
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .pulse,
  .request-status {
    animation: none;
  }

  .upstream {
    transition: none;
  }
}
</style>

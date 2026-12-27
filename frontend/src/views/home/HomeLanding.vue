<template>
  <div class="landing relative z-10">
    <section class="relative overflow-hidden border-b border-black/6 dark:border-dark-800">
      <canvas ref="terrain" class="terrain" aria-hidden="true"></canvas>
      <div
        class="hero-grid relative mx-auto grid max-w-7xl items-center gap-8 px-6 py-12 md:px-8 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]"
      >
        <div>
          <h1
            class="whitespace-pre-line text-4xl/tight font-bold tracking-tight text-gray-950 dark:text-white sm:text-5xl/tight xl:text-6xl/tight"
          >
            {{ title }}
          </h1>
          <p class="mt-5 max-w-md text-lg leading-8 text-gray-600 dark:text-dark-300">{{ lead }}</p>
          <div class="mt-7 flex flex-wrap gap-3">
            <router-link :to="primaryPath" class="btn btn-primary min-h-11 px-6">
              {{ primaryLabel }}
              <Icon name="arrowRight" size="sm" :stroke-width="2" />
            </router-link>
            <router-link to="/models" class="btn btn-secondary min-h-11 px-6">
              {{ t('home.exploreMarketplace') }}
            </router-link>
          </div>
          <div
            class="mt-4 inline-flex max-w-full items-center rounded-control border control-surface text-sm"
          >
            <span
              class="hidden whitespace-nowrap border-r border-black/8 px-3.5 py-2 text-gray-500 dark:border-dark-600 dark:text-dark-400 sm:block"
            >
              Base URL
            </span>
            <code class="truncate px-3.5 py-2 font-mono">{{ baseUrl }}</code>
            <button type="button" class="text-link px-3.5 py-2" @click="copyToClipboard(baseUrl)">
              {{ t('common.copy') }}
            </button>
          </div>
        </div>
        <LandingRouteScene
          v-if="routes.length"
          :routes="routes"
          :logo="logo"
          :site-name="siteName"
        />
      </div>
    </section>

    <section v-if="vendors.length" class="border-b border-black/6 py-7 dark:border-dark-800">
      <h2 class="text-center text-sm text-gray-500 dark:text-dark-400">
        {{ t('home.landing.vendors') }}
      </h2>
      <div class="marquee mt-5">
        <ul v-for="copy in 2" :key="copy" class="marquee-strip" :aria-hidden="copy === 2">
          <li
            v-for="(vendor, index) in vendorStrip"
            :key="`${vendor}-${index}`"
            class="flex items-center gap-2.5 whitespace-nowrap px-6 text-lg font-semibold sm:px-9"
            :aria-hidden="index >= vendors.length"
          >
            <ProviderIcon :brand="vendor" size="26px" />
            {{ vendor }}
          </li>
        </ul>
      </div>
    </section>

    <div class="mx-auto max-w-6xl px-6 md:px-8">
      <section v-if="groupRows.length" class="pt-20" aria-labelledby="landing-models">
        <h2 id="landing-models" class="landing-heading">{{ t('home.landing.models.title') }}</h2>
        <p class="landing-lead">{{ t('home.landing.models.description') }}</p>
        <ul class="mt-9 border-t-2 border-gray-950 dark:border-dark-500">
          <li
            v-for="row in groupRows"
            :key="row.id"
            class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-7 gap-y-3 border-b border-black/6 py-6 dark:border-dark-700 md:grid-cols-[14rem_minmax(0,1fr)_7rem]"
          >
            <h3 class="flex min-w-0 items-center gap-2.5 text-lg font-semibold">
              <ProviderIcon :brand="row.brand" size="22px" />
              <span class="min-w-0 break-words">{{ row.name }}</span>
            </h3>
            <ul class="order-3 col-span-2 flex flex-wrap gap-2 md:order-none md:col-span-1">
              <li
                v-for="model in row.models"
                :key="model"
                class="max-w-full truncate rounded-control border control-surface px-3 py-1 font-mono text-xs"
              >
                {{ model }}
              </li>
              <li
                v-if="row.hiddenModelCount"
                class="px-1 py-1 text-xs text-gray-500 dark:text-dark-400"
              >
                +{{ row.hiddenModelCount }}
              </li>
            </ul>
            <p v-if="row.rate !== null" class="text-right">
              <span class="block text-3xl font-bold tabular-nums text-primary-700">
                {{ row.rate }}×
              </span>
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('home.landing.models.rate') }}
              </span>
            </p>
          </li>
        </ul>
        <router-link to="/models" class="text-link mt-5 inline-block text-sm font-semibold">
          {{ t('home.landing.models.viewAll') }}
        </router-link>
      </section>

      <section
        class="grid items-start gap-10 pt-20"
        :class="{ 'lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]': activeClient }"
        aria-labelledby="landing-connect"
      >
        <div>
          <h2 id="landing-connect" class="landing-heading">
            {{ t('home.landing.connect.title') }}
          </h2>
          <ol class="mt-8 space-y-6">
            <li v-for="(step, index) in STEPS" :key="step" class="flex gap-4">
              <span
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-600 text-sm font-bold text-white"
              >
                {{ index + 1 }}
              </span>
              <div>
                <h3 class="font-semibold">{{ t(`home.steps.${step}.title`) }}</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
                  {{ t(`home.steps.${step}.description`) }}
                </p>
              </div>
            </li>
          </ol>
        </div>

        <div v-if="activeClient" class="card min-w-0 overflow-hidden">
          <div
            class="flex flex-wrap items-center justify-between gap-2 border-b border-black/6 p-3 dark:border-dark-700"
          >
            <div v-segmented class="segmented" role="tablist">
              <button
                v-for="client in clientTabs"
                :key="client.key"
                type="button"
                role="tab"
                :aria-selected="client.key === activeClient.key"
                class="segmented-item px-3 py-1.5 text-xs"
                :class="{ 'segmented-item-active': client.key === activeClient.key }"
                @click="selectedClient = client.key"
              >
                {{ client.label }}
              </button>
            </div>
            <button
              type="button"
              class="text-link px-2 text-sm"
              @click="copyToClipboard(activeClient.snippet)"
            >
              {{ t('common.copy') }}
            </button>
          </div>
          <pre class="min-h-72 overflow-x-auto p-5 font-mono text-xs leading-6">{{
            activeClient.snippet
          }}</pre>
          <p class="px-5 pb-3 text-xs text-gray-500 dark:text-dark-400">
            {{ t('home.landing.connect.groupHint') }}
          </p>
          <div
            v-if="backupEndpoint || docUrl"
            class="flex flex-wrap justify-between gap-2 border-t border-black/6 px-5 py-3 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400"
          >
            <span v-if="backupEndpoint" class="break-all">
              {{ backupEndpoint.name }} {{ backupEndpoint.endpoint }}
            </span>
            <a
              v-if="docUrl"
              :href="docUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="text-link ml-auto"
            >
              {{ t('home.steps.apiKey.docs') }}
            </a>
          </div>
        </div>
      </section>

      <section class="pb-24 pt-20" aria-labelledby="landing-abilities">
        <h2 id="landing-abilities" class="landing-heading">
          {{ t('home.landing.abilities.title') }}
        </h2>
        <div class="mt-8 grid gap-x-14 md:grid-cols-2">
          <article
            v-for="ability in abilities"
            :key="ability"
            class="border-t border-black/6 py-6 dark:border-dark-700"
          >
            <h3 class="text-lg font-semibold">
              {{ t(`home.landing.abilities.${ability}.title`) }}
            </h3>
            <p class="mt-1.5 max-w-md text-sm leading-6 text-gray-500 dark:text-dark-400">
              {{ t(`home.landing.abilities.${ability}.description`) }}
            </p>
          </article>
        </div>
      </section>
    </div>

    <section class="overflow-hidden bg-primary-600 text-white">
      <div
        class="mx-auto flex max-w-6xl flex-col items-start justify-between gap-6 px-6 pt-14 md:flex-row md:items-center md:px-8 md:pt-0"
      >
        <div class="md:py-20">
          <h2 class="text-3xl font-bold">{{ t('home.landing.cta.title') }}</h2>
          <router-link :to="primaryPath" class="btn btn-secondary mt-6 min-h-11 px-6">
            {{ primaryLabel }}
          </router-link>
        </div>
        <img :src="logo" alt="" class="-mb-16 h-60 w-60 self-end object-contain md:h-72 md:w-72" />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
// HomeLanding.vue renders the custom built-in home page selected by the administrator.
// Vendors, routes, rate rows and client snippets all derive from the public catalog
// and site settings; HomeView supplies the shared header, footer and catalog load.

import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MarketplaceGroup } from '@/api/marketplace.types'
import type { ProtocolID } from '@/api/protocols.types'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useTheme } from '@/composables/useTheme'
import { vSegmented } from '@/directives/segmented'
import { useAppStore } from '@/stores/app'
import { buildClientConfig, gatewayRoot, unixQuote, type ClientKind } from '@/utils/clientConfig'
import { sanitizeUrl } from '@/utils/url'
import LandingRouteScene from './LandingRouteScene.vue'
import { landingGroupRows, landingRoutes, landingVendors, modelForProtocol } from './landingCatalog'
import { paintTerrain } from './landingTerrain'

const props = defineProps<{
  groups: MarketplaceGroup[] // Public marketplace catalog; empty while loading or after failure.
  siteName: string // Configured brand name.
  siteLogo: string // Sanitized brand artwork, or empty.
  docUrl: string // Sanitized documentation link, or empty.
  title: string // Hero heading; newlines split it.
  lead: string // Hero supporting sentence.
  primaryPath: string // Sign-in or dashboard destination.
  primaryLabel: string // Label for the primary destination.
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { isDark } = useTheme()
const { copyToClipboard } = useClipboard()

const STEPS = ['signup', 'recharge', 'apiKey'] as const
const MARQUEE_MIN_ITEMS = 10

const logo = computed(() => props.siteLogo || '/logo.svg')
const featuredIds = computed(() => appStore.cachedPublicSettings?.home_featured_models ?? [])
const baseUrl = computed(() =>
  gatewayRoot(appStore.cachedPublicSettings?.api_base_url || window.location.origin),
)
const backupEndpoint = computed(() => {
  const endpoint = appStore.cachedPublicSettings?.custom_endpoints?.[0]
  return endpoint && sanitizeUrl(endpoint.endpoint) ? endpoint : null
})

const vendors = computed(() => landingVendors(props.groups))
const routes = computed(() => landingRoutes(props.groups, featuredIds.value))
const groupRows = computed(() => landingGroupRows(props.groups, featuredIds.value))

// vendorStrip repeats short vendor lists so one marquee copy spans a wide screen.
const vendorStrip = computed(() => {
  const strip: string[] = []
  while (vendors.value.length > 0 && strip.length < MARQUEE_MIN_ITEMS) {
    strip.push(...vendors.value)
  }
  return strip
})

const abilities = computed(() =>
  appStore.cachedPublicSettings?.team_self_service_enabled
    ? ['failover', 'billing', 'quota', 'team']
    : ['failover', 'billing', 'quota'],
)

interface ClientTab {
  key: 'claude' | 'codex' | 'curl' // Tab identity.
  label: string // Client name.
  snippet: string // Copyable setup text.
}

/** clientSnippet reuses the key export builder so the sample matches the console. */
function clientSnippet(client: ClientKind, protocol: ProtocolID, model: string): string {
  return buildClientConfig({
    client,
    protocol,
    model,
    baseUrl: baseUrl.value,
    apiKey: t('home.landing.connect.apiKey'),
    shell: 'unix',
  })
    .map((file) => `# ${file.path}\n${file.content}`)
    .join('\n\n')
}

function curlSnippet(model: string): string {
  const body = JSON.stringify({ model, messages: [{ role: 'user', content: 'Hello' }] })
  return [
    `curl ${unixQuote(`${baseUrl.value}/v1/chat/completions`)} \\`,
    `  -H "Authorization: Bearer ${t('home.landing.connect.apiKey')}" \\`,
    '  -H "Content-Type: application/json" \\',
    `  -d ${unixQuote(body)}`,
  ].join('\n')
}

// clientTabs offers only the clients whose protocol the catalog can serve.
const clientTabs = computed<ClientTab[]>(() => {
  const tabs: ClientTab[] = []
  const modelFor = (protocol: ProtocolID) =>
    modelForProtocol(props.groups, featuredIds.value, protocol)
  const claude = modelFor('anthropic_messages')
  if (claude) {
    const snippet = clientSnippet('claude', 'anthropic_messages', claude)
    tabs.push({ key: 'claude', label: 'Claude Code', snippet })
  }
  const codex = modelFor('openai_responses')
  if (codex) {
    const snippet = clientSnippet('codex', 'openai_responses', codex)
    tabs.push({ key: 'codex', label: 'Codex CLI', snippet })
  }
  const chat = modelFor('openai_chat_completions')
  if (chat) tabs.push({ key: 'curl', label: 'curl', snippet: curlSnippet(chat) })
  return tabs
})

const selectedClient = ref<ClientTab['key']>('claude')
const activeClient = computed(
  () =>
    clientTabs.value.find((client) => client.key === selectedClient.value) ?? clientTabs.value[0],
)

const terrain = ref<HTMLCanvasElement | null>(null)
let observer: ResizeObserver | undefined
let cancelPaint: (() => void) | undefined

// A newer size or theme supersedes a painting that is still in progress.
function repaintTerrain() {
  cancelPaint?.()
  if (terrain.value) cancelPaint = paintTerrain(terrain.value, isDark.value ? 'dark' : 'light')
}

// The observer reports the initial size too, so no separate first paint is needed.
onMounted(() => {
  observer = new ResizeObserver(repaintTerrain)
  if (terrain.value) observer.observe(terrain.value)
})
watch(isDark, repaintTerrain)
onUnmounted(() => {
  observer?.disconnect()
  cancelPaint?.()
})
</script>

<style scoped>
.hero-grid {
  min-height: 560px;
}

.terrain {
  position: absolute;
  right: 0;
  bottom: 0;
  width: 100%;
  height: 55%;
  pointer-events: none;
}

@screen lg {
  .terrain {
    width: 66%;
    height: 100%;
  }
}

.landing-heading {
  @apply text-3xl font-bold text-gray-950 dark:text-white;
}

.landing-lead {
  @apply mt-2 max-w-xl text-gray-500 dark:text-dark-400;
}

.marquee {
  display: flex;
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, black 12%, black 88%, transparent);
}

.marquee-strip {
  display: flex;
  flex-shrink: 0;
  animation: marquee-scroll 36s linear infinite;
}

.marquee:hover .marquee-strip {
  animation-play-state: paused;
}

@keyframes marquee-scroll {
  to {
    transform: translateX(-100%);
  }
}

@media (prefers-reduced-motion: reduce) {
  .marquee {
    justify-content: center;
    mask-image: none;
  }

  .marquee-strip {
    flex-wrap: wrap;
    flex-shrink: 1;
    justify-content: center;
    row-gap: 12px;
    animation: none;
  }

  .marquee-strip[aria-hidden='true'],
  .marquee-strip li[aria-hidden='true'] {
    display: none;
  }
}
</style>

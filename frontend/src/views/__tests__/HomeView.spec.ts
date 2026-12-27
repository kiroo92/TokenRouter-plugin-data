// HomeView.spec.ts checks which home page the public settings select and which
// marketplace reads each built-in page performs.
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PublicSettings } from '@/api/settings.types'
import { useAppStore } from '@/stores/app'
import HomeView from '../HomeView.vue'

const { getMarketplaceModels, getMarketplaceStats } = vi.hoisted(() => ({
  getMarketplaceModels: vi.fn(),
  getMarketplaceStats: vi.fn(),
}))

vi.mock('@/api/marketplace', () => ({ getMarketplaceModels, getMarketplaceStats }))

// The badge's static asset URL cannot be resolved by the test transform on Windows.
vi.mock('../home/PoweredByBadge.vue', () => ({ default: { template: '<span />' } }))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }),
}))

vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRoute: () => ({ path: '/home' }),
}))

async function mountHome(settings: Partial<PublicSettings>) {
  const appStore = useAppStore()
  appStore.cachedPublicSettings = settings as PublicSettings
  appStore.publicSettingsLoaded = true
  const wrapper = mount(HomeView, {
    global: {
      stubs: {
        AppHeader: true,
        GoogleOneTap: true,
        HomeLanding: true,
        RouterLink: true,
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('HomeView page selection', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    getMarketplaceModels.mockReset().mockResolvedValue([])
    getMarketplaceStats.mockReset().mockResolvedValue({})
  })

  it('shows the default page unless the custom page is enabled', async () => {
    const wrapper = await mountHome({})

    expect(wrapper.find('home-landing-stub').exists()).toBe(false)
    expect(getMarketplaceStats).toHaveBeenCalledOnce()
  })

  it('shows the custom page without reading usage totals', async () => {
    const wrapper = await mountHome({ home_custom_page_enabled: true })

    expect(wrapper.find('home-landing-stub').exists()).toBe(true)
    expect(getMarketplaceModels).toHaveBeenCalledOnce()
    expect(getMarketplaceStats).not.toHaveBeenCalled()
  })

  it('keeps administrator home content ahead of the custom page', async () => {
    const wrapper = await mountHome({
      home_custom_page_enabled: true,
      home_content: '<p id="own">own page</p>',
    })

    expect(wrapper.find('#own').exists()).toBe(true)
    expect(wrapper.find('home-landing-stub').exists()).toBe(false)
    expect(getMarketplaceModels).not.toHaveBeenCalled()
  })
})

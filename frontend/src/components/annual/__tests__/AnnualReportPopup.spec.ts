import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import zh from '@/i18n/locales/zh/dashboard'
import AnnualReportPopup from '../AnnualReportPopup.vue'

// AnnualReportPopup.spec.ts checks who is invited to the year report, how often,
// and that the invitation yields to the other dialogs of the console.
const api = vi.hoisted(() => ({ stats: vi.fn(), push: vi.fn() }))
const identity = reactive({ user: { id: 7 } })
const notices = reactive({ currentPopup: null as object | null })
vi.mock('vue-router', () => ({ useRouter: () => ({ push: api.push }) }))
vi.mock('@/api/usage', () => ({ getStats: api.stats }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: { server_timezone: 'Asia/Shanghai' } }),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => identity }))
vi.mock('@/stores/announcements', () => ({ useAnnouncementStore: () => notices }))

const open = () =>
  mount(AnnualReportPopup, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zh } })],
      stubs: { teleport: true },
    },
  })
async function wait(ms = 3500) {
  await flushPromises()
  await vi.advanceTimersByTimeAsync(ms)
}

describe('annual report invitation', () => {
  beforeEach(() => {
    vi.useFakeTimers({ now: new Date('2026-12-27T04:00:00Z') })
    localStorage.clear()
    identity.user.id = 7
    notices.currentPopup = null
    api.stats.mockReset().mockResolvedValue({ total_requests: 12 })
    api.push.mockReset()
  })
  afterEach(() => {
    vi.useRealTimers()
    document.body.classList.remove('driver-active')
  })

  it('invites an account with usage once and links to that year', async () => {
    const first = open()
    await wait()
    expect(api.stats).toHaveBeenCalledWith({
      start_date: '2026-01-01',
      end_date: '2026-12-27',
      timezone: 'Asia/Shanghai',
    })
    await first.get('[data-test="open"]').trigger('click')
    expect(api.push).toHaveBeenCalledWith({ path: '/annual-report', query: { year: '2026' } })
    expect(first.find('[role="dialog"]').exists()).toBe(false)
    first.unmount()

    const again = open()
    await wait()
    expect(again.find('[role="dialog"]').exists()).toBe(false)
    again.unmount()
  })

  it.each(['close', 'later'])('treats %s as seen', async (action) => {
    const wrapper = open()
    await wait()
    await wrapper.get(`[data-test="${action}"]`).trigger('click')
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(localStorage.getItem('annual_report_popup_seen:7:2026')).toBe('1')
    expect(api.push).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('stays quiet without usage', async () => {
    api.stats.mockResolvedValue({ total_requests: 0 })
    const wrapper = open()
    await wait()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('waits for the guided tour and steps aside for announcements', async () => {
    document.body.classList.add('driver-active')
    const wrapper = open()
    await wait(6000)
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    document.body.classList.remove('driver-active')
    await wait(1000)
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)

    notices.currentPopup = {}
    await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    notices.currentPopup = null
    await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    wrapper.unmount()
  })
})

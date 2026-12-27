import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import type { TrendDataPoint, UsageStatsResponse } from '@/api/usage.types'
import type { SubscriptionResetCard } from '@/api/subscriptions'
import zh from '@/i18n/locales/zh/dashboard'
import AnnualReportView from '../AnnualReportView.vue'
import { reportPeriod } from '@/utils/annualPeriod'
import { summarize, type ReportSource } from '../annual/report'
import { earnedTitles } from '../annual/titles'

// AnnualReportView.spec.ts drives the year report with dashboard-style records.
// The real calendar arithmetic and Vue rendering exercise partial history,
// optional request failures, account switches and the closing share page.
const api = vi.hoisted(() => ({
  stats: vi.fn(),
  models: vi.fn(),
  trend: vi.fn(),
  cards: vi.fn(),
  affiliate: vi.fn(),
  card: vi.fn(async (_content: { link: string }) => 'data:image/png;base64,card'),
  copy: vi.fn(async () => true),
}))
const route = reactive({ query: { year: '2024' } })
const identity = reactive({ user: { id: 7 } })
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    siteName: 'Example',
    siteLogo: '',
    cachedPublicSettings: { server_timezone: 'Asia/Shanghai', affiliate_enabled: true },
  }),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => identity }))
vi.mock('@/api/usage', () => ({
  getStats: api.stats,
  getDashboardModels: api.models,
  getDashboardTrend: api.trend,
}))
vi.mock('@/api/subscriptions', () => ({ getResetCards: api.cards }))
vi.mock('@/api/user', () => ({ getAffiliateDetail: api.affiliate }))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: api.copy }),
}))
vi.mock('../annual/shareCard', () => ({ renderShareCard: api.card }))

function bucket(date: string, requests = 4): TrendDataPoint {
  return {
    date,
    requests,
    input_tokens: 10,
    cache_read_tokens: 70,
    cache_creation_tokens: 20,
    output_tokens: 5,
    total_tokens: 105,
    cost: 0,
    actual_cost: 0,
  }
}
function month(requests: number): UsageStatsResponse {
  return {
    total_requests: requests,
    total_input_tokens: requests,
    total_output_tokens: requests,
    total_cache_tokens: requests * 8,
    total_cache_creation_tokens: requests,
    total_cache_read_tokens: requests * 7,
    total_tokens: requests * 10,
    total_cost: 0,
    total_actual_cost: 0,
    average_duration_ms: 0,
  }
}
const year = reportPeriod('2024', 'Asia/Shanghai', new Date('2026-04-10T00:00Z'))!
const source = (overrides: Partial<ReportSource> = {}): ReportSource => ({
  months: year.months.map((_, i) => month(i < 3 ? 100 : 0)),
  models: [],
  daily: [],
  hourly: [],
  cards: [],
  ...overrides,
})
function open() {
  return mount(AnnualReportView, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zh } })],
      stubs: { transition: true },
    },
  })
}
function answer() {
  api.stats.mockReset().mockResolvedValue(month(50))
  api.models.mockReset().mockResolvedValue({ models: [{ model: 'GPT-5.5', requests: 600 }] })
  api.trend.mockReset().mockResolvedValue({ trend: [bucket('2024-04-12')] })
  api.cards.mockReset().mockResolvedValue([])
  api.affiliate.mockReset().mockResolvedValue({ aff_code: 'INVITE42' })
}

describe('annual report data', () => {
  it('follows the server calendar and rejects unusable years', () => {
    const now = new Date('2026-02-28T17:00:00Z')
    // Shanghai has reached March while UTC is still in February.
    expect(reportPeriod(undefined, 'Asia/Shanghai', now)).toMatchObject({
      year: 2026,
      end: '2026-03-01',
      months: [{ end: '2026-01-31' }, { end: '2026-02-28' }, { end: '2026-03-01' }],
    })
    // January and February still open last year's report.
    expect(reportPeriod(undefined, 'UTC', now)).toMatchObject({ year: 2025, end: '2025-12-31' })
    expect(year.months).toHaveLength(12)
    expect(year.months[1]).toEqual({ start: '2024-02-01', end: '2024-02-29' })
    for (const value of [null, '2027', '2024x', ['2024']])
      expect(reportPeriod(value, 'Asia/Shanghai', now)).toBeNull()
  })

  it('takes totals from monthly statistics and marks a partial calendar', () => {
    const report = summarize(
      year,
      source({
        daily: ['2024-03-01', '2024-03-02', '2024-03-03'].map((date) => bucket(date)),
        hourly: [bucket('2024-12-01 02:00', 9), bucket('2024-12-01 14:00', 1)],
        cards: [
          { used_at: '2023-12-31T16:01:00Z', credited_usd: 45 },
          { used_at: '2024-12-31T16:01:00Z', credited_usd: 25 },
        ] as SubscriptionResetCard[],
      }),
    )
    expect(report).toMatchObject({
      requests: 300,
      tokens: 3000,
      activeDays: 3,
      streak: 3,
      partialCalendar: true,
      peakHour: 2,
      nightShare: 0.9,
      resetCount: 1,
      restored: 45,
    })
    expect(report.days).toHaveLength(366)
    expect(report.cacheRate).toBeCloseTo(7 / 9)
  })

  it('unlocks several easy titles and always has one to show', () => {
    const report = summarize(
      year,
      source({
        models: ['a', 'b', 'c', 'd', 'e'].map((model) => ({ model, requests: 60 })),
        daily: Array.from({ length: 8 }, (_, i) => bucket(`2024-03-0${i + 1}`)),
      }),
    )
    expect(earnedTitles(report).map((title) => title.id)).toEqual(
      expect.arrayContaining(['voyager', 'explorer', 'hibernator']),
    )
    const quiet = summarize(year, source({ months: [month(0)] }))
    expect(earnedTitles(quiet)).toEqual([{ id: 'wanderer', params: {} }])
  })
})

describe('annual report page', () => {
  it('shows only supported scenes and ends with the invite card', async () => {
    answer()
    api.trend.mockRejectedValue(new Error('hours'))
    api.cards.mockRejectedValue(new Error('cards'))
    const wrapper = open()
    await flushPromises()
    const chapters = wrapper.findAll('.rail button').map((b) => b.attributes('aria-label'))
    expect(chapters).toEqual(['序章', '月度轨迹', '模型偏好', '缓存', '年度称号'])
    expect(api.stats).toHaveBeenCalledTimes(12)

    await wrapper.findAll('.rail button').at(-1)!.trigger('click')
    await flushPromises()
    expect(api.card.mock.lastCall?.[0].link).toBe(`${window.location.origin}/register?aff=INVITE42`)
    expect(wrapper.get('img.share-card').attributes('src')).toContain('data:image/png')
    await wrapper.get('[data-test="copy"]').trigger('click')
    expect(api.copy).toHaveBeenCalledWith(
      `${window.location.origin}/register?aff=INVITE42`,
      zh.annualReport.share.copied,
    )
    wrapper.unmount()
  })

  // One trackpad gesture arrives as a burst of wheel events.
  it('turns one page per gesture and returns by keyboard', async () => {
    answer()
    const wrapper = open()
    await flushPromises()
    const current = () => wrapper.get('.rail button.on').attributes('aria-label')
    const surface = wrapper.get('main').element
    surface.dispatchEvent(new WheelEvent('wheel', { deltaY: 90, ctrlKey: true, cancelable: true }))
    await flushPromises()
    expect(current()).toBe('序章')
    for (let tick = 0; tick < 8; tick++)
      surface.dispatchEvent(new WheelEvent('wheel', { deltaY: 8, cancelable: true }))
    await flushPromises()
    expect(current()).toBe('活跃日历')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp' }))
    await flushPromises()
    expect(current()).toBe('序章')
    wrapper.unmount()
  })

  it('ignores a stale account and separates empty, failed and invalid years', async () => {
    answer()
    let resolve!: (value: unknown) => void
    api.models.mockImplementationOnce(() => new Promise((done) => (resolve = done)))
    api.stats.mockResolvedValue(month(0))
    const wrapper = open()
    identity.user.id = 17
    await flushPromises()
    resolve({ models: [{ model: 'stale-model', requests: 1 }] })
    await flushPromises()
    expect(wrapper.text()).toContain(zh.annualReport.empty)
    expect(wrapper.text()).not.toContain('stale-model')

    api.stats.mockRejectedValueOnce(new Error('offline'))
    route.query.year = '2023'
    await flushPromises()
    expect(wrapper.text()).toContain(zh.annualReport.failed)

    route.query.year = 'x'
    await flushPromises()
    expect(wrapper.text()).toContain(zh.annualReport.invalid)
    wrapper.unmount()
    route.query.year = '2024'
    identity.user.id = 7
  })
})

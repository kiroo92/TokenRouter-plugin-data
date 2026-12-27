// report.ts turns the signed-in user's existing usage records into one dated
// retrospective. Monthly totals and model ranking come from the statistics
// endpoints, which read daily rollups and cover the whole year. The calendar and
// the clock come from the trend endpoint, which only reaches as far as raw and
// hourly retention, so they describe whatever history is still stored.

import type { ModelStat, TrendDataPoint, UsageStatsResponse } from '@/api/usage.types'
import type { SubscriptionResetCard } from '@/api/subscriptions'
import type { ReportPeriod } from '@/utils/annualPeriod'
import { instantToZonedLocalDateTime, shiftCalendarDate } from '@/utils/timezone'

export interface ReportSource {
  months: UsageStatsResponse[] // One entry per period month.
  models: Pick<ModelStat, 'model' | 'requests'>[] // Year totals; may be empty.
  daily: TrendDataPoint[]
  hourly: TrendDataPoint[]
  cards: SubscriptionResetCard[]
}

export interface CalendarDay {
  date: string
  amount: number
  future: boolean
}

const RANKED_MODELS = 5

// calendarDays lays the sparse daily buckets onto every day of the year. Date
// arithmetic runs in UTC only to step through day labels.
function calendarDays(period: ReportPeriod, daily: TrendDataPoint[]): CalendarDay[] {
  const observed = new Map<string, number>()
  for (const bucket of daily) {
    const date = bucket.date.slice(0, 10)
    if (date >= period.start && date <= period.end && bucket.requests > 0)
      observed.set(date, (observed.get(date) ?? 0) + bucket.requests)
  }
  const days: CalendarDay[] = []
  for (let date = period.start; date.startsWith(String(period.year));) {
    days.push({ date, amount: observed.get(date) ?? 0, future: date > period.end })
    date = shiftCalendarDate(date, 1)
  }
  return days
}

function hourProfile(period: ReportPeriod, hourly: TrendDataPoint[]) {
  const hours = Array<number>(24).fill(0)
  const perDay = new Map<string, Set<number>>()
  for (const bucket of hourly) {
    const date = bucket.date.slice(0, 10)
    const hour = Number(/[ T](\d{2}):/.exec(bucket.date)?.[1] ?? 24)
    if (date < period.hourStart || date > period.end || hour > 23 || bucket.requests <= 0) continue
    hours[hour] += bucket.requests
    perDay.set(date, (perDay.get(date) ?? new Set()).add(hour))
  }
  const total = hours.reduce((sum, value) => sum + value, 0)
  return {
    hours,
    hourTotal: total,
    peakHour: hours.indexOf(Math.max(...hours)),
    maxActiveHours: Math.max(0, ...Array.from(perDay.values(), (set) => set.size)),
    nightShare: total ? hours.slice(0, 6).reduce((a, b) => a + b, 0) / total : 0,
    morningShare: total ? hours.slice(5, 10).reduce((a, b) => a + b, 0) / total : 0,
  }
}

export function summarize(period: ReportPeriod, source: ReportSource) {
  const sum = (key: keyof UsageStatsResponse) =>
    source.months.reduce((total, month) => total + Number(month[key] ?? 0), 0)
  const months = Array.from({ length: 12 }, (_, i) => source.months[i]?.total_requests ?? 0)
  const requests = sum('total_requests')
  const tok = {
    read: sum('total_cache_read_tokens'),
    write: sum('total_cache_creation_tokens'),
    input: sum('total_input_tokens'),
    output: sum('total_output_tokens'),
  }
  const prompt = tok.read + tok.write + tok.input

  const days = calendarDays(period, source.daily)
  let streak = 0,
    run = 0,
    activeDays = 0,
    weekend = 0,
    calendarTotal = 0,
    firstDay = '',
    peak: CalendarDay | null = null
  for (const day of days) {
    run = day.amount ? run + 1 : 0
    streak = Math.max(streak, run)
    if (!day.amount) continue
    activeDays++
    firstDay ||= day.date
    calendarTotal += day.amount
    if (!peak || day.amount > peak.amount) peak = day
    if ([0, 6].includes(new Date(day.date).getUTCDay())) weekend += day.amount
  }

  const ranking = source.models
    .filter((item) => item.model && item.requests > 0)
    .sort((a, b) => b.requests - a.requests || a.model.localeCompare(b.model))
  const modelTotal = ranking.reduce((total, item) => total + item.requests, 0)
  const models = ranking.slice(0, RANKED_MODELS).map((item) => ({
    name: item.model,
    requests: item.requests,
    share: item.requests / modelTotal,
  }))

  const used = source.cards.filter((card) => {
    if (!card.used_at) return false
    const date = instantToZonedLocalDateTime(new Date(card.used_at), period.timezone).slice(0, 10)
    return date >= period.start && date <= period.end
  })

  // The calendar is partial when a month before its first record already had traffic.
  const firstMonth = months.findIndex((value) => value > 0)
  const partialCalendar =
    firstDay !== '' && firstMonth >= 0 && firstMonth + 1 < Number(firstDay.slice(5, 7))

  return {
    period,
    requests,
    tokens: sum('total_tokens'),
    tok,
    cacheRate: prompt ? tok.read / prompt : null,
    months,
    peakMonth: months.indexOf(Math.max(...months)),
    models,
    modelCount: ranking.length,
    topShare: models[0]?.share ?? 0,
    days,
    activeDays,
    firstDay,
    partialCalendar,
    streak,
    peak: peak as CalendarDay | null,
    weekendShare: calendarTotal ? weekend / calendarTotal : 0,
    burst: activeDays && peak ? peak.amount / (calendarTotal / activeDays) : 0,
    ...hourProfile(period, source.hourly),
    resetCount: used.length,
    restored: used.reduce((total, card) => total + card.credited_usd, 0),
  }
}

export type AnnualReport = ReturnType<typeof summarize>

// annualPeriod.ts decides which year the annual report covers and remembers who
// has already been told about it. The report page and the console popup share
// these rules so they always name the same year.

import { instantToZonedLocalDateTime, shiftCalendarDate } from '@/utils/timezone'
import { getBrowserTimezone, isValidIanaTimezone } from '@/utils/timezone'

/** Inclusive calendar-day range in the reporting timezone. */
export interface DateRange {
  start: string // First day, YYYY-MM-DD.
  end: string // Last day, YYYY-MM-DD.
}

export interface ReportPeriod extends DateRange {
  year: number
  timezone: string // IANA zone used for every query and date label.
  months: DateRange[] // Elapsed months of the year, January first.
  hourStart: string // First day requested at hour granularity.
}

// HOUR_WINDOW_DAYS matches the default hourly rollup retention.
const HOUR_WINDOW_DAYS = 180
// Until this month the report people want is still last year's.
const LOOKBACK_UNTIL_MONTH = 2

export function reportTimezone(serverZone: string | undefined): string {
  return serverZone && isValidIanaTimezone(serverZone) ? serverZone : getBrowserTimezone()
}

// reportPeriod resolves the ?year= query against the server's reporting calendar.
// An unusable or future year yields null.
export function reportPeriod(
  raw: unknown,
  timezone: string,
  now = new Date(),
): ReportPeriod | null {
  const today = instantToZonedLocalDateTime(now, timezone).slice(0, 10)
  const current = Number(today.slice(0, 4))
  const fallback = Number(today.slice(5, 7)) <= LOOKBACK_UNTIL_MONTH ? current - 1 : current
  const year =
    raw === undefined
      ? fallback
      : typeof raw === 'string' && /^20\d{2}$/.test(raw)
        ? Number(raw)
        : 0
  if (year < 2000 || year > current) return null

  const start = `${year}-01-01`
  const end = year === current ? today : `${year}-12-31`
  const months: DateRange[] = []
  for (let month = 1; month <= Number(end.slice(5, 7)); month++) {
    const first = `${year}-${String(month).padStart(2, '0')}-01`
    const last = shiftCalendarDate(shiftCalendarDate(first, 31).slice(0, 8) + '01', -1)
    months.push({ start: first, end: last < end ? last : end })
  }
  const window = shiftCalendarDate(end, 1 - HOUR_WINDOW_DAYS)
  return { year, start, end, timezone, months, hourStart: window < start ? start : window }
}

const seenKey = (userId: number, year: number) => `annual_report_popup_seen:${userId}:${year}`

// Storage can be unavailable in private windows; treat that as already seen so
// the popup never reappears on every page load.
export function popupSeen(userId: number, year: number): boolean {
  try {
    return localStorage.getItem(seenKey(userId, year)) !== null
  } catch {
    return true
  }
}

export function markPopupSeen(userId: number, year: number): void {
  try {
    localStorage.setItem(seenKey(userId, year), '1')
  } catch {
    // Without storage there is nothing to remember; popupSeen already answers true.
  }
}

// titles.ts decides which year-end titles a report has earned. Thresholds are
// deliberately easy to reach: the page is for fun, and a reader may switch the
// share card between every title they unlocked.

import type { AnnualReport } from './report'

export type TitleId =
  | 'icebreaker'
  | 'daylight'
  | 'nightwatch'
  | 'earlybird'
  | 'loyal'
  | 'sprinter'
  | 'weekender'
  | 'glutton'
  | 'voyager'
  | 'explorer'
  | 'endurance'
  | 'hibernator'
  | 'wanderer'

interface TitleRule {
  id: TitleId
  earned: (report: AnnualReport) => boolean
  params: (report: AnnualReport) => Record<string, number> // Values quoted by the title's line.
}

const percent = (value: number) => Math.round(value * 100)

// Ordered from the rarest habit to the most common; the first match headlines.
const RULES: TitleRule[] = [
  {
    id: 'icebreaker',
    earned: (r) => r.activeDays > 0 && r.activeDays < 3,
    params: () => ({}),
  },
  {
    id: 'daylight',
    earned: (r) => r.maxActiveHours >= 16,
    params: (r) => ({ count: r.maxActiveHours }),
  },
  {
    id: 'nightwatch',
    earned: (r) => r.nightShare >= 0.12,
    params: (r) => ({ pct: percent(r.nightShare) }),
  },
  {
    id: 'earlybird',
    earned: (r) => r.morningShare >= 0.18,
    params: (r) => ({ pct: percent(r.morningShare) }),
  },
  { id: 'loyal', earned: (r) => r.topShare >= 0.6, params: (r) => ({ pct: percent(r.topShare) }) },
  { id: 'sprinter', earned: (r) => r.burst >= 3, params: (r) => ({ count: Math.floor(r.burst) }) },
  {
    id: 'weekender',
    earned: (r) => r.weekendShare >= 0.25,
    params: (r) => ({ pct: percent(r.weekendShare) }),
  },
  { id: 'glutton', earned: (r) => r.tokens >= 1e8, params: () => ({}) },
  { id: 'voyager', earned: (r) => r.streak >= 7, params: (r) => ({ count: r.streak }) },
  { id: 'explorer', earned: (r) => r.modelCount >= 5, params: (r) => ({ count: r.modelCount }) },
  { id: 'endurance', earned: (r) => r.resetCount >= 1, params: (r) => ({ count: r.resetCount }) },
  {
    id: 'hibernator',
    earned: (r) => (r.cacheRate ?? 0) >= 0.4,
    params: (r) => ({ pct: percent(r.cacheRate ?? 0) }),
  },
]

export interface EarnedTitle {
  id: TitleId
  params: Record<string, number>
}

export function earnedTitles(report: AnnualReport): EarnedTitle[] {
  const earned = RULES.filter((rule) => rule.earned(report)).map((rule) => ({
    id: rule.id,
    params: rule.params(report),
  }))
  return earned.length ? earned : [{ id: 'wanderer', params: {} }]
}

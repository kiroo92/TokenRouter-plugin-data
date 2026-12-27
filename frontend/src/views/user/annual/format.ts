// format.ts renders report figures and calendar dates in the active locale.
// Dates are day labels already resolved in the reporting timezone, so they are
// formatted in UTC to keep the label unchanged.

import { useI18n } from 'vue-i18n'

export function useReportFormat() {
  const { locale } = useI18n()
  const date = (value: string, options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(locale.value, { ...options, timeZone: 'UTC' }).format(new Date(value))
  return {
    count: (value: number) => Math.round(value).toLocaleString(locale.value),
    compact: (value: number) =>
      new Intl.NumberFormat(locale.value, {
        notation: 'compact',
        maximumFractionDigits: 1,
      }).format(value),
    money: (value: number) => `$${value.toFixed(2)}`,
    percent: (value: number) => `${(value * 100).toFixed(1)}%`,
    day: (value: string) => date(value, { month: 'short', day: 'numeric' }),
    month: (index: number) =>
      date(`2026-${String(index + 1).padStart(2, '0')}-01`, { month: 'short' }),
  }
}

import type {
  UsageHeatmapDay,
  UsageHeatmapHour,
  UsageHeatmapResponse
} from '@/types/usageHeatmap'

export interface UsageHeatmapPeak {
  date: string
  hour: number
  requests: number
  actual_cost: number
}

export interface UsageHeatmapSummary {
  activeDays: number
  peakHour: UsageHeatmapPeak | null
}

/** Fill any missing API hours so every rendered day has exactly 24 columns. */
export function fillUsageHeatmapHours(day: UsageHeatmapDay): UsageHeatmapHour[] {
  const byHour = new Map<number, UsageHeatmapHour>()
  for (const item of day.hours ?? []) {
    if (Number.isInteger(item.hour) && item.hour >= 0 && item.hour <= 23) {
      byHour.set(item.hour, item)
    }
  }
  return Array.from({ length: 24 }, (_, hour) => {
    const item = byHour.get(hour)
    return {
      hour,
      requests: Number.isFinite(item?.requests) ? Number(item?.requests) : 0,
      actual_cost: Number.isFinite(item?.actual_cost) ? Number(item?.actual_cost) : 0
    }
  })
}

export function summarizeUsageHeatmap(
  data: UsageHeatmapResponse | null | undefined
): UsageHeatmapSummary {
  let activeDays = 0
  let peakHour: UsageHeatmapPeak | null = null
  for (const day of data?.days ?? []) {
    if ((day.requests ?? 0) > 0 || (day.actual_cost ?? 0) > 0) activeDays++
    for (const hour of day.hours ?? []) {
      if (peakHour === null || hour.actual_cost > peakHour.actual_cost) {
        peakHour = {
          date: day.date,
          hour: hour.hour,
          requests: hour.requests ?? 0,
          actual_cost: hour.actual_cost ?? 0
        }
      }
    }
  }
  return { activeDays, peakHour }
}

/** Returns a bounded visual intensity in [0, 1]. */
export function usageHeatmapIntensity(value: number, maximum: number): number {
  if (!Number.isFinite(value) || value <= 0 || !Number.isFinite(maximum) || maximum <= 0) {
    return 0
  }
  return Math.min(1, Math.pow(value / maximum, 0.72))
}

export function usageHeatmapCellStyle(value: number, maximum: number): Record<string, string> {
  const intensity = usageHeatmapIntensity(value, maximum)
  if (intensity <= 0) return {}
  const alpha = 0.12 + intensity * 0.86
  return { backgroundColor: `rgba(37, 99, 235, ${alpha.toFixed(3)})` }
}

export function usageHeatmapCellTextClass(value: number, maximum: number): string {
  return usageHeatmapIntensity(value, maximum) >= 0.56
    ? 'text-white'
    : 'text-gray-700 dark:text-gray-100'
}

/** Compact USD formatter for heatmap cells and summary labels. */
export function formatHeatmapUSD(value: number, maximumFractionDigits = 4): string {
  const safe = Number.isFinite(value) ? Math.max(0, value) : 0
  return `$${safe.toLocaleString('en-US', {
    minimumFractionDigits: Math.min(2, maximumFractionDigits),
    maximumFractionDigits
  })}`
}

/** Very compact value shown inside narrow heatmap cells (USD is in the title). */
export function formatHeatmapCellValue(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return ''
  if (value >= 100) return value.toFixed(0)
  if (value >= 0.01) return value.toFixed(2)
  return value.toFixed(3)
}

export function formatHeatmapRequests(value: number): string {
  return Number.isFinite(value) ? Math.max(0, value).toLocaleString() : '0'
}

export function formatHeatmapWeekday(date: string, locale: string): string {
  const parsed = new Date(`${date}T00:00:00`)
  if (Number.isNaN(parsed.getTime())) return ''
  return parsed.toLocaleDateString(locale === 'zh' ? 'zh-CN' : 'en-US', { weekday: 'short' })
}

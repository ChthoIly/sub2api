import { describe, expect, it } from 'vitest'
import type { UsageHeatmapResponse } from '@/types/usageHeatmap'
import {
  fillUsageHeatmapHours,
  formatHeatmapCellValue,
  formatHeatmapUSD,
  summarizeUsageHeatmap,
  usageHeatmapCellStyle,
  usageHeatmapIntensity
} from '../usageHeatmap'

const response: UsageHeatmapResponse = {
  timezone: 'Asia/Shanghai',
  start_date: '2026-11-29',
  end_date: '2026-12-01',
  total_requests: 580,
  total_actual_cost: 101.438483,
  days: [
    {
      date: '2026-11-29',
      requests: 127,
      actual_cost: 29.2174154,
      hours: [
        { hour: 12, requests: 24, actual_cost: 7.3512198 },
        { hour: 19, requests: 54, actual_cost: 10.1614832 }
      ]
    },
    {
      date: '2026-11-30',
      requests: 238,
      actual_cost: 35.3396956,
      hours: [{ hour: 1, requests: 83, actual_cost: 7.9964964 }]
    },
    {
      date: '2026-12-01',
      requests: 0,
      actual_cost: 0,
      hours: []
    }
  ]
}

describe('usage heatmap helpers', () => {
  it('fills every missing hour with a zero bucket', () => {
    const hours = fillUsageHeatmapHours(response.days[0])

    expect(hours).toHaveLength(24)
    expect(hours[12]).toEqual({ hour: 12, requests: 24, actual_cost: 7.3512198 })
    expect(hours[0]).toEqual({ hour: 0, requests: 0, actual_cost: 0 })
    expect(hours[23]).toEqual({ hour: 23, requests: 0, actual_cost: 0 })
  })

  it('finds the active-day count and the highest-cost local hour', () => {
    const summary = summarizeUsageHeatmap(response)

    expect(summary.activeDays).toBe(2)
    expect(summary.peakHour).toEqual({
      date: '2026-11-29',
      hour: 19,
      requests: 54,
      actual_cost: 10.1614832
    })
  })

  it('computes a bounded visual intensity and empty style for zero cost', () => {
    expect(usageHeatmapIntensity(0, 10)).toBe(0)
    expect(usageHeatmapIntensity(10, 10)).toBe(1)
    expect(usageHeatmapIntensity(20, 10)).toBe(1)
    expect(usageHeatmapCellStyle(0, 10)).toEqual({})
    expect(usageHeatmapCellStyle(5, 10).backgroundColor).toMatch(/^rgba\(37, 99, 235, /)
  })

  it('formats USD values without converting away from actual cost', () => {
    expect(formatHeatmapUSD(101.438483)).toBe('$101.4385')
    expect(formatHeatmapUSD(0)).toBe('$0.00')
    expect(formatHeatmapCellValue(10.1614832)).toBe('10.16')
    expect(formatHeatmapCellValue(0)).toBe('')
  })
})

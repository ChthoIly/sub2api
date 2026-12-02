import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import UsageHeatmapChart from '../UsageHeatmapChart.vue'
import zhDashboard from '@/i18n/locales/zh/dashboard'
import type { UsageHeatmapResponse } from '@/types/usageHeatmap'

const data: UsageHeatmapResponse = {
  timezone: 'Asia/Shanghai',
  start_date: '2026-11-29',
  end_date: '2026-12-01',
  total_requests: 365,
  total_actual_cost: 64.557111,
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

const i18n = createI18n({
  legacy: false,
  locale: 'zh',
  missingWarn: false,
  fallbackWarn: false,
  messages: { zh: { usage: zhDashboard.usage } }
})

function mountChart() {
  return mount(UsageHeatmapChart, {
    props: { data, loading: false, error: '' },
    global: { plugins: [i18n], stubs: { Icon: true } }
  })
}

describe('UsageHeatmapChart', () => {
  it('renders four KPI cards and exactly 24 hour cells per day', () => {
    const wrapper = mountChart()

    expect(wrapper.text()).toContain('$64.5571')
    expect(wrapper.text()).toContain('Asia/Shanghai')
    expect(wrapper.text()).toContain('11/29 19:00')
    expect(wrapper.findAll('[role="img"]')).toHaveLength(72)
  })

  it('renders loading, error, and empty states without leaking stale data', async () => {
    const wrapper = mountChart()

    await wrapper.setProps({ loading: true })
    expect(wrapper.find('[aria-busy="true"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('$64.5571')

    await wrapper.setProps({ loading: false, data: null, error: 'request failed' })
    expect(wrapper.get('[role="alert"]').text()).toContain('request failed')

    await wrapper.setProps({ error: '' })
    expect(wrapper.text()).toContain('所选范围内没有用量数据')
  })
})

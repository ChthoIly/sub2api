import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import SubscriptionsView from '../SubscriptionsView.vue'

const {
  getMySubscriptions,
  getUpstreamUsage,
  showError,
} = vi.hoisted(() => ({
  getMySubscriptions: vi.fn(),
  getUpstreamUsage: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/subscriptions', () => ({
  default: {
    getMySubscriptions,
    getUpstreamUsage,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: null,
    showError,
  }),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

const baseSubscription = {
  id: 1,
  user_id: 7,
  group_id: 12,
  status: 'active',
  starts_at: '2026-11-01T00:00:00Z',
  five_hour_usage_usd: 0,
  daily_usage_usd: 0,
  weekly_usage_usd: 0,
  monthly_usage_usd: 0,
  five_hour_window_start: null,
  daily_window_start: null,
  weekly_window_start: null,
  monthly_window_start: null,
  created_at: '2026-11-01T00:00:00Z',
  updated_at: '2026-11-01T00:00:00Z',
  expires_at: '2026-12-31T00:00:00Z',
  group: {
    id: 12,
    name: 'Claude Max',
    description: '',
    platform: 'anthropic',
    rate_multiplier: 1,
    peak_rate_enabled: false,
  },
}

function mountView() {
  return mount(SubscriptionsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Icon: true,
        UsageProgressBar: {
          props: ['label', 'utilization', 'resetsAt', 'color'],
          template:
            '<div data-test="upstream-window" :data-label="label" :data-utilization="utilization" :data-color="color" />',
        },
      },
    },
  })
}

describe('user SubscriptionsView upstream usage', () => {
  beforeEach(() => {
    getMySubscriptions.mockReset()
    getUpstreamUsage.mockReset()
    showError.mockReset()
    getMySubscriptions.mockResolvedValue([baseSubscription])
    getUpstreamUsage.mockResolvedValue([
      {
        group_id: 12,
        five_hour: { utilization_percent: 7, resets_at: '2026-12-01T00:00:00Z' },
        seven_day: { utilization_percent: 78, resets_at: '2026-12-05T00:00:00Z' },
      },
    ])
  })

  it('renders only the matching upstream source account 5h and 7d percentages', async () => {
    const wrapper = mountView()
    await flushPromises()

    const panel = wrapper.get('[data-test="upstream-usage"]')
    expect(panel.text()).toContain('userSubscriptions.upstreamUsage')

    const windows = wrapper.findAll('[data-test="upstream-window"]')
    expect(windows).toHaveLength(2)
    expect(windows[0].attributes('data-label')).toBe('5h')
    expect(windows[0].attributes('data-utilization')).toBe('7')
    expect(windows[0].attributes('data-color')).toBe('indigo')
    expect(windows[1].attributes('data-label')).toBe('7d')
    expect(windows[1].attributes('data-utilization')).toBe('78')
    expect(windows[1].attributes('data-color')).toBe('emerald')
  })

  it('keeps the subscription page usable when upstream usage is unavailable', async () => {
    getUpstreamUsage.mockRejectedValue(new Error('upstream usage unavailable'))

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('Claude Max')
    expect(wrapper.find('[data-test="upstream-usage"]').exists()).toBe(false)
    expect(showError).not.toHaveBeenCalled()
  })
})

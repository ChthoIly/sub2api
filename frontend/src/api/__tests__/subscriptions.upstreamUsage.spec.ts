import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get } = vi.hoisted(() => ({
  get: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get,
  },
}))

import { getUpstreamUsage } from '@/api/subscriptions'

describe('subscriptions upstream usage api', () => {
  beforeEach(() => {
    get.mockReset()
    get.mockResolvedValue({ data: [] })
  })

  it('calls the user-scoped upstream usage endpoint', async () => {
    const payload = [
      {
        group_id: 12,
        five_hour: { utilization_percent: 7, resets_at: '2026-12-01T00:00:00Z' },
        seven_day: { utilization_percent: 78, resets_at: '2026-12-05T00:00:00Z' },
      },
    ]
    get.mockResolvedValue({ data: payload })

    await expect(getUpstreamUsage()).resolves.toEqual(payload)
    expect(get).toHaveBeenCalledWith('/subscriptions/upstream-usage')
  })
})

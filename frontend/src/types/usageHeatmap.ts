import type { UsageRequestType } from '@/types'

/** Common timezone-aware heatmap request fields. */
export interface UsageHeatmapParams {
  start_date?: string
  end_date?: string
  timezone?: string
  api_key_id?: number
  model?: string
  group_id?: number
  request_type?: UsageRequestType
  stream?: boolean
  native_compaction_v2?: boolean | null
  billing_type?: number | null
  billing_mode?: string | null
  upstream_model_mismatch?: boolean
}

/** Admin-only params. The admin API may select one user and/or one account. */
export interface AdminUsageHeatmapParams extends UsageHeatmapParams {
  user_id?: number
  account_id?: number
}

export interface UsageHeatmapHour {
  hour: number
  requests: number
  actual_cost: number
}

export interface UsageHeatmapDay {
  date: string
  requests: number
  actual_cost: number
  hours: UsageHeatmapHour[]
}

/**
 * All money values are USD actual_cost amounts. The user-facing endpoint never
 * returns account identity data or another user's aggregate.
 */
export interface UsageHeatmapResponse {
  timezone: string
  start_date: string
  end_date: string
  total_requests: number
  total_actual_cost: number
  days: UsageHeatmapDay[]
}

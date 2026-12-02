<template>
  <section class="card overflow-hidden">
    <div class="flex flex-col gap-3 border-b border-gray-100 px-4 py-4 dark:border-dark-700/60 sm:flex-row sm:items-start sm:justify-between md:px-6">
      <div class="min-w-0">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('usage.heatmap.title') }}
        </h3>
        <p class="mt-1 text-xs leading-relaxed text-gray-500 dark:text-gray-400">
          {{ t('usage.heatmap.description') }}
        </p>
      </div>
      <span
        v-if="timezoneLabel"
        class="inline-flex w-fit flex-shrink-0 items-center gap-1.5 rounded-lg bg-gray-50 px-2.5 py-1.5 text-xs font-medium text-gray-600 dark:bg-dark-900/60 dark:text-gray-300"
      >
        <Icon name="clock" size="xs" />
        {{ t('usage.heatmap.timezone') }}: {{ timezoneLabel }}
      </span>
    </div>

    <div v-if="loading" class="space-y-4 p-4 md:p-6" aria-busy="true">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div v-for="index in 4" :key="index" class="h-20 animate-pulse rounded-xl bg-gray-100 dark:bg-dark-800"></div>
      </div>
      <div class="h-52 animate-pulse rounded-2xl bg-gray-100 dark:bg-dark-800"></div>
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div v-for="index in 4" :key="index" class="h-24 animate-pulse rounded-xl bg-gray-100 dark:bg-dark-800"></div>
      </div>
    </div>

    <div v-else-if="error" class="px-6 py-12 text-center" role="alert">
      <span class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-red-50 text-red-500 dark:bg-red-950/30 dark:text-red-400">
        <Icon name="x" size="lg" />
      </span>
      <p class="mt-3 text-sm font-medium text-gray-900 dark:text-white">{{ t('usage.heatmap.loadFailed') }}</p>
      <p class="mx-auto mt-1 max-w-xl break-all text-xs text-gray-500 dark:text-gray-400">{{ error }}</p>
      <button type="button" class="btn btn-secondary mt-4" @click="$emit('retry')">
        {{ t('usage.heatmap.retry') }}
      </button>
    </div>

    <div v-else-if="!hasData" class="px-6 py-12 text-center">
      <span class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-gray-500">
        <Icon name="chart" size="lg" />
      </span>
      <p class="mt-3 text-sm font-medium text-gray-900 dark:text-white">{{ t('usage.heatmap.noData') }}</p>
      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('usage.heatmap.noDataHint') }}</p>
    </div>

    <div v-else class="space-y-5 p-4 md:p-6">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700/60 dark:bg-dark-900/35">
          <p class="text-[11px] font-medium text-gray-500 dark:text-gray-400">{{ t('usage.heatmap.totalCost') }}</p>
          <p class="mt-1.5 break-all text-lg font-bold tabular-nums text-gray-900 dark:text-white">
            {{ formatHeatmapUSD(totalCost) }}
          </p>
          <p class="mt-1 text-[10px] text-gray-400 dark:text-gray-500">{{ t('usage.heatmap.actualCostUsd') }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700/60 dark:bg-dark-900/35">
          <p class="text-[11px] font-medium text-gray-500 dark:text-gray-400">{{ t('usage.heatmap.totalRequests') }}</p>
          <p class="mt-1.5 text-lg font-bold tabular-nums text-gray-900 dark:text-white">
            {{ formatHeatmapRequests(totalRequests) }}
          </p>
          <p class="mt-1 text-[10px] text-gray-400 dark:text-gray-500">{{ dateRangeLabel }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700/60 dark:bg-dark-900/35">
          <p class="text-[11px] font-medium text-gray-500 dark:text-gray-400">{{ t('usage.heatmap.activeDays') }}</p>
          <p class="mt-1.5 text-lg font-bold tabular-nums text-gray-900 dark:text-white">{{ summary.activeDays }}</p>
          <p class="mt-1 text-[10px] text-gray-400 dark:text-gray-500">{{ t('usage.heatmap.daysUnit', { count: days.length }) }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700/60 dark:bg-dark-900/35">
          <p class="text-[11px] font-medium text-gray-500 dark:text-gray-400">{{ t('usage.heatmap.peakHour') }}</p>
          <p class="mt-1.5 truncate text-lg font-bold tabular-nums text-gray-900 dark:text-white">
            {{ peakHourLabel }}
          </p>
          <p class="mt-1 truncate text-[10px] text-gray-400 dark:text-gray-500">{{ peakHourCost }}</p>
        </div>
      </div>

      <div>
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <p class="text-xs font-semibold text-gray-800 dark:text-gray-200">{{ t('usage.heatmap.hourlyTitle') }}</p>
          <div class="flex items-center gap-2 text-[10px] text-gray-400 dark:text-gray-500">
            <span>{{ t('usage.heatmap.low') }}</span>
            <span class="h-2.5 w-24 rounded-full bg-gradient-to-r from-blue-100 via-blue-400 to-blue-700 dark:from-blue-950 dark:via-blue-600 dark:to-blue-300"></span>
            <span>{{ t('usage.heatmap.high') }}</span>
          </div>
        </div>

        <div class="overflow-x-auto pb-1">
          <div class="min-w-[900px]">
            <div
              class="mb-1 grid items-center gap-1"
              :style="{ gridTemplateColumns: '92px repeat(24, minmax(27px, 1fr))' }"
              aria-hidden="true"
            >
              <span></span>
              <span
                v-for="hour in 24"
                :key="`axis-${hour}`"
                class="text-center text-[10px] font-medium tabular-nums text-gray-400 dark:text-gray-500"
              >
                {{ String(hour - 1).padStart(2, '0') }}
              </span>
            </div>

            <div
              v-for="day in days"
              :key="day.date"
              class="mb-1 grid items-stretch gap-1"
              :style="{ gridTemplateColumns: '92px repeat(24, minmax(27px, 1fr))' }"
            >
              <div class="flex flex-col justify-center pr-2 text-right">
                <span class="text-[11px] font-semibold tabular-nums text-gray-700 dark:text-gray-200">
                  {{ formatDateLabel(day.date) }}
                </span>
                <span class="text-[10px] text-gray-400 dark:text-gray-500">
                  {{ formatHeatmapWeekday(day.date, locale) }}
                </span>
              </div>
              <div
                v-for="hour in fillUsageHeatmapHours(day)"
                :key="`${day.date}-${hour.hour}`"
                class="flex h-9 min-w-0 items-center justify-center rounded-md border border-white/60 text-[10px] font-semibold tabular-nums shadow-sm transition-transform hover:z-10 hover:scale-110 focus:z-10 focus:scale-110 focus:outline-none dark:border-dark-800/60"
                :class="[
                  usageHeatmapCellTextClass(hour.actual_cost, maxHourCost),
                  hour.actual_cost > 0 ? 'cursor-default' : 'bg-gray-50 dark:bg-dark-900/60'
                ]"
                :style="usageHeatmapCellStyle(hour.actual_cost, maxHourCost)"
                :title="cellTooltip(day.date, hour)"
                :aria-label="cellTooltip(day.date, hour)"
                role="img"
              >
                {{ formatHeatmapCellValue(hour.actual_cost) }}
              </div>
            </div>
          </div>
        </div>
        <p class="mt-2 text-right text-[10px] text-gray-400 dark:text-gray-500">
          {{ t('usage.heatmap.hourAxis', { timezone: timezoneLabel }) }}
        </p>
      </div>

      <div>
        <div class="mb-2 flex items-center justify-between gap-3">
          <p class="text-xs font-semibold text-gray-800 dark:text-gray-200">{{ t('usage.heatmap.dailyTotals') }}</p>
          <span class="text-[10px] text-gray-400 dark:text-gray-500">{{ t('usage.heatmap.actualCostUsd') }}</span>
        </div>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2 xl:grid-cols-4">
          <div
            v-for="day in days"
            :key="`total-${day.date}`"
            class="rounded-xl border border-gray-100 px-3 py-2.5 dark:border-dark-700/60"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="truncate text-[11px] font-medium text-gray-600 dark:text-gray-300">
                {{ formatDateLabel(day.date) }} {{ formatHeatmapWeekday(day.date, locale) }}
              </span>
              <span class="flex-shrink-0 text-xs font-bold tabular-nums text-gray-900 dark:text-white">
                {{ formatHeatmapUSD(day.actual_cost) }}
              </span>
            </div>
            <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-800">
              <div
                class="h-full rounded-full bg-gradient-to-r from-blue-400 to-blue-600"
                :style="{ width: dailyBarWidth(day.actual_cost) }"
              ></div>
            </div>
            <p class="mt-1.5 text-[10px] tabular-nums text-gray-400 dark:text-gray-500">
              {{ t('usage.heatmap.requestsUnit', { count: formatHeatmapRequests(day.requests) }) }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import {
  fillUsageHeatmapHours,
  formatHeatmapCellValue,
  formatHeatmapRequests,
  formatHeatmapUSD,
  formatHeatmapWeekday,
  summarizeUsageHeatmap,
  usageHeatmapCellStyle,
  usageHeatmapCellTextClass
} from './usageHeatmap'
import type { UsageHeatmapHour, UsageHeatmapResponse } from '@/types/usageHeatmap'

const props = defineProps<{
  data: UsageHeatmapResponse | null
  loading?: boolean
  error?: string
}>()

defineEmits<{
  retry: []
}>()

const { t, locale } = useI18n()

const summary = computed(() => summarizeUsageHeatmap(props.data))
const days = computed(() => props.data?.days ?? [])
const totalCost = computed(() => props.data?.total_actual_cost ?? 0)
const totalRequests = computed(() => props.data?.total_requests ?? 0)
const timezoneLabel = computed(() => props.data?.timezone ?? '')
const hasData = computed(() => {
  const value = props.data
  return !!value && (value.total_requests > 0 || value.total_actual_cost > 0)
})
const maxHourCost = computed(() => {
  let maximum = 0
  for (const day of props.data?.days ?? []) {
    for (const hour of day.hours ?? []) {
      if (Number.isFinite(hour.actual_cost)) maximum = Math.max(maximum, hour.actual_cost)
    }
  }
  return maximum
})
const maxDailyCost = computed(() => {
  let maximum = 0
  for (const day of props.data?.days ?? []) {
    if (Number.isFinite(day.actual_cost)) maximum = Math.max(maximum, day.actual_cost)
  }
  return maximum
})
const dateRangeLabel = computed(() => {
  if (!props.data) return ''
  return props.data.start_date === props.data.end_date
    ? props.data.start_date
    : `${props.data.start_date} – ${props.data.end_date}`
})
const peakHourLabel = computed(() => {
  const peak = summary.value.peakHour
  if (!peak || peak.actual_cost <= 0) return '—'
  return `${formatDateLabel(peak.date)} ${String(peak.hour).padStart(2, '0')}:00`
})
const peakHourCost = computed(() => {
  const peak = summary.value.peakHour
  if (!peak || peak.actual_cost <= 0) return t('usage.heatmap.noPeak')
  return `${formatHeatmapUSD(peak.actual_cost)} · ${t('usage.heatmap.requestsUnit', { count: formatHeatmapRequests(peak.requests) })}`
})

const formatDateLabel = (date: string): string => {
  const parsed = new Date(`${date}T00:00:00`)
  if (Number.isNaN(parsed.getTime())) return date
  return parsed.toLocaleDateString(locale.value === 'zh' ? 'zh-CN' : 'en-US', {
    month: '2-digit',
    day: '2-digit'
  })
}

const cellTooltip = (date: string, hour: UsageHeatmapHour): string =>
  t('usage.heatmap.cellTooltip', {
    date: formatDateLabel(date),
    hour: String(hour.hour).padStart(2, '0'),
    requests: formatHeatmapRequests(hour.requests),
    cost: formatHeatmapUSD(hour.actual_cost, 6)
  })

const dailyBarWidth = (cost: number): string => {
  if (!Number.isFinite(cost) || cost <= 0 || maxDailyCost.value <= 0) return '0%'
  return `${Math.max(2, Math.min(100, (cost / maxDailyCost.value) * 100))}%`
}
</script>

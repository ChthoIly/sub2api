package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// GetUsageHeatmap aggregates actual USD cost and request counts into local
// calendar-day/hour buckets. Identity and other usage filters are bound as SQL
// parameters; no caller input is interpolated into the query.
func (r *usageLogRepository) GetUsageHeatmap(ctx context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	if !query.EndTime.After(query.StartTime) {
		return nil, fmt.Errorf("usage heatmap end time must be after start time")
	}
	timezoneName := strings.TrimSpace(query.Timezone)
	location, err := time.LoadLocation(timezoneName)
	if err != nil {
		return nil, fmt.Errorf("invalid usage heatmap timezone %q: %w", timezoneName, err)
	}
	if query.Filters.UserID < 0 || query.Filters.AccountID < 0 {
		return nil, fmt.Errorf("usage heatmap identity filters must be non-negative")
	}

	conditions := []string{"created_at >= $1", "created_at < $2"}
	args := []any{query.StartTime, query.EndTime, timezoneName}

	filters := query.Filters
	if filters.UserID > 0 {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)+1))
		args = append(args, filters.UserID)
	}
	if filters.APIKeyID > 0 {
		conditions = append(conditions, fmt.Sprintf("api_key_id = $%d", len(args)+1))
		args = append(args, filters.APIKeyID)
	}
	if filters.AccountID > 0 {
		conditions = append(conditions, fmt.Sprintf("account_id = $%d", len(args)+1))
		args = append(args, filters.AccountID)
	}
	if filters.GroupID > 0 {
		conditions = append(conditions, fmt.Sprintf("group_id = $%d", len(args)+1))
		args = append(args, filters.GroupID)
	}
	conditions, args = appendUsageLogModelWhereCondition(conditions, args, filters.Model, filters.ModelFilterSource)
	conditions, args = appendRequestTypeOrStreamWhereCondition(conditions, args, filters.RequestType, filters.Stream)
	conditions, args = appendNativeCompactionV2WhereCondition(conditions, args, filters.NativeCompactionV2, "")
	if filters.BillingType != nil {
		conditions = append(conditions, fmt.Sprintf("billing_type = $%d", len(args)+1))
		args = append(args, int16(*filters.BillingType))
	}
	conditions, args = appendUsageLogBillingModeWhereCondition(conditions, args, filters.BillingMode)
	if filters.UpstreamModelMismatch != nil {
		conditions = append(conditions, upstreamModelMismatchCondition("upstream_model_mismatch", *filters.UpstreamModelMismatch))
	}

	sqlQuery := `
WITH hourly AS (
    SELECT
        TO_CHAR((created_at AT TIME ZONE $3::text)::date, 'YYYY-MM-DD') AS local_day,
        EXTRACT(HOUR FROM created_at AT TIME ZONE $3::text)::int AS local_hour,
        COUNT(*)::bigint AS requests,
        COALESCE(SUM(actual_cost), 0)::double precision AS actual_cost
    FROM usage_logs
    WHERE ` + strings.Join(conditions, " AND ") + `
    GROUP BY local_day, local_hour
)
SELECT local_day, local_hour, requests, actual_cost
FROM hourly
ORDER BY local_day ASC, local_hour ASC`

	rows, err := r.sql.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	startDate := query.StartTime.In(location)
	endDate := query.EndTime.Add(-time.Nanosecond).In(location)
	response := &usagestats.UsageHeatmapResponse{
		Timezone:  timezoneName,
		StartDate: startDate.Format("2006-01-02"),
		EndDate:   endDate.Format("2006-01-02"),
		Days:      make([]usagestats.UsageHeatmapDay, 0),
	}

	dayIndexes := make(map[string]int)
	for day := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location); !day.After(endDate); day = day.AddDate(0, 0, 1) {
		date := day.Format("2006-01-02")
		dayIndexes[date] = len(response.Days)
		hours := make([]usagestats.UsageHeatmapHour, 24)
		for hour := range hours {
			hours[hour].Hour = hour
		}
		response.Days = append(response.Days, usagestats.UsageHeatmapDay{
			Date:  date,
			Hours: hours,
		})
	}

	for rows.Next() {
		var (
			date       string
			hour       int
			requests   int64
			actualCost float64
		)
		if err := rows.Scan(&date, &hour, &requests, &actualCost); err != nil {
			return nil, err
		}
		dayIndex, ok := dayIndexes[date]
		if !ok || hour < 0 || hour > 23 {
			continue
		}
		day := &response.Days[dayIndex]
		day.Requests += requests
		day.ActualCost += actualCost
		day.Hours[hour].Requests += requests
		day.Hours[hour].ActualCost += actualCost
		response.TotalRequests += requests
		response.TotalActualCost += actualCost
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return response, nil
}

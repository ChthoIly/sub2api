package usagestats

import "time"

// UsageHeatmapQuery defines the source data for a day/hour usage heatmap.
// Filters.UserID and Filters.AccountID are the only identity selectors; the
// service layer is responsible for forcing Filters.UserID on user-scoped
// requests before this query reaches the repository.
type UsageHeatmapQuery struct {
	StartTime time.Time
	EndTime   time.Time
	Timezone  string
	Filters   UsageLogFilters
}

// UsageHeatmapResponse is the timezone-aware usage amount heatmap payload.
// All money values are USD actual_cost amounts.
type UsageHeatmapResponse struct {
	Timezone        string            `json:"timezone"`
	StartDate       string            `json:"start_date"`
	EndDate         string            `json:"end_date"`
	TotalRequests   int64             `json:"total_requests"`
	TotalActualCost float64           `json:"total_actual_cost"`
	Days            []UsageHeatmapDay `json:"days"`
}

// UsageHeatmapDay contains every local hour bucket for one calendar day.
type UsageHeatmapDay struct {
	Date       string             `json:"date"`
	Requests   int64              `json:"requests"`
	ActualCost float64            `json:"actual_cost"`
	Hours      []UsageHeatmapHour `json:"hours"`
}

// UsageHeatmapHour is one local clock-hour bucket within a day.
type UsageHeatmapHour struct {
	Hour       int     `json:"hour"`
	Requests   int64   `json:"requests"`
	ActualCost float64 `json:"actual_cost"`
}

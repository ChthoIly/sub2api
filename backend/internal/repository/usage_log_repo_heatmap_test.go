package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestGetUsageHeatmapAggregatesLocalDayAndHourBuckets(t *testing.T) {
	var capturedSQL string
	matcher := sqlmock.QueryMatcherFunc(func(_, actual string) error {
		capturedSQL = actual
		return nil
	})
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(matcher))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := &usageLogRepository{sql: db}
	location, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, location)
	end := time.Date(2026, 12, 2, 0, 0, 0, 0, location)

	mock.ExpectQuery("WITH hourly AS").
		WithArgs(start, end, "Asia/Shanghai", int64(6)).
		WillReturnRows(sqlmock.NewRows([]string{"local_day", "local_hour", "requests", "actual_cost"}).
			AddRow("2026-11-29", 12, int64(24), 7.3512198).
			AddRow("2026-11-29", 19, int64(54), 10.1614832).
			AddRow("2026-11-30", 1, int64(83), 7.9964964))

	result, err := repo.GetUsageHeatmap(context.Background(), usagestats.UsageHeatmapQuery{
		StartTime: start,
		EndTime:   end,
		Timezone:  "Asia/Shanghai",
		Filters:   usagestats.UsageLogFilters{UserID: 6},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, capturedSQL, "user_id = $4")
	require.NotContains(t, capturedSQL, "account_id = $")
	require.Equal(t, "Asia/Shanghai", result.Timezone)
	require.Equal(t, "2026-11-29", result.StartDate)
	require.Equal(t, "2026-12-01", result.EndDate)
	require.Len(t, result.Days, 3)
	require.Equal(t, int64(161), result.TotalRequests)
	require.InDelta(t, 25.5091994, result.TotalActualCost, 1e-9)

	firstDay := result.Days[0]
	require.Equal(t, "2026-11-29", firstDay.Date)
	require.Len(t, firstDay.Hours, 24)
	require.Equal(t, 12, firstDay.Hours[12].Hour)
	require.Equal(t, int64(24), firstDay.Hours[12].Requests)
	require.InDelta(t, 7.3512198, firstDay.Hours[12].ActualCost, 1e-9)
	require.InDelta(t, 10.1614832, firstDay.Hours[19].ActualCost, 1e-9)
	require.Equal(t, 19, firstDay.Hours[19].Hour)

	secondDay := result.Days[1]
	require.Equal(t, int64(83), secondDay.Requests)
	require.InDelta(t, 7.9964964, secondDay.ActualCost, 1e-9)
	require.Equal(t, 24, len(secondDay.Hours))

	thirdDay := result.Days[2]
	require.Zero(t, thirdDay.Requests)
	require.Zero(t, thirdDay.ActualCost)
	require.Len(t, thirdDay.Hours, 24)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUsageHeatmapRejectsInvalidRange(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := &usageLogRepository{sql: db}
	now := time.Now()
	_, err = repo.GetUsageHeatmap(context.Background(), usagestats.UsageHeatmapQuery{
		StartTime: now,
		EndTime:   now,
		Timezone:  "UTC",
	})
	require.Error(t, err)
}

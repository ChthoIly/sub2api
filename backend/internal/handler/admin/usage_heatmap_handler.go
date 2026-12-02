package admin

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GetHeatmap returns a timezone-aware daily/hourly actual-cost heatmap for the
// admin-selected user/account and usage filters.
// GET /api/v1/admin/usage/heatmap
func (h *UsageHandler) GetHeatmap(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)
	timezoneName, _ := resolveActivityTimelineTimezone(c.Query("timezone"))

	filters := usagestats.UsageLogFilters{
		ModelFilterSource: usagestats.ModelSourceRequested,
		Model:             strings.TrimSpace(c.Query("model")),
		BillingMode:       strings.TrimSpace(c.Query("billing_mode")),
	}

	var ok bool
	if filters.UserID, ok = parseNonNegativeIDQuery(c, "user_id"); !ok {
		return
	}
	if filters.APIKeyID, ok = parseNonNegativeIDQuery(c, "api_key_id"); !ok {
		return
	}
	if filters.AccountID, ok = parseNonNegativeIDQuery(c, "account_id"); !ok {
		return
	}
	if filters.GroupID, ok = parseNonNegativeIDQuery(c, "group_id"); !ok {
		return
	}

	if requestTypeRaw := strings.TrimSpace(c.Query("request_type")); requestTypeRaw != "" {
		parsed, err := service.ParseUsageRequestType(requestTypeRaw)
		if err != nil {
			response.BadRequest(c, err.Error())
			return
		}
		value := int16(parsed)
		filters.RequestType = &value
	} else if streamRaw := strings.TrimSpace(c.Query("stream")); streamRaw != "" {
		value, err := strconv.ParseBool(streamRaw)
		if err != nil {
			response.BadRequest(c, "Invalid stream value, use true or false")
			return
		}
		filters.Stream = &value
	}

	var err error
	filters.NativeCompactionV2, err = parseOptionalBoolDashboardFilter(c, "native_compaction_v2")
	if err != nil {
		response.BadRequest(c, "Invalid native_compaction_v2 value, use true or false")
		return
	}
	filters.UpstreamModelMismatch, err = parseOptionalBoolDashboardFilter(c, "upstream_model_mismatch")
	if err != nil {
		response.BadRequest(c, "Invalid upstream_model_mismatch value, use true or false")
		return
	}

	if billingTypeRaw := strings.TrimSpace(c.Query("billing_type")); billingTypeRaw != "" {
		value, parseErr := strconv.ParseInt(billingTypeRaw, 10, 8)
		if parseErr != nil {
			response.BadRequest(c, "Invalid billing_type")
			return
		}
		billingType := int8(value)
		filters.BillingType = &billingType
	}

	result, err := h.usageService.GetUsageHeatmap(c.Request.Context(), usagestats.UsageHeatmapQuery{
		StartTime: startTime,
		EndTime:   endTime,
		Timezone:  timezoneName,
		Filters:   filters,
	})
	if err != nil {
		if errors.Is(err, service.ErrUsageHeatmapRange) {
			response.BadRequest(c, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to get usage heatmap")
		return
	}

	response.Success(c, result)
}

func parseNonNegativeIDQuery(c *gin.Context, key string) (int64, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		response.BadRequest(c, "Invalid "+key)
		return 0, false
	}
	return value, true
}

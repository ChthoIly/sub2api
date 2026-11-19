package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClaudeSubscriptionCapPercent150Migration(t *testing.T) {
	content, err := FS.ReadFile("254_claude_subscription_cap_percent_150.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "ADD CONSTRAINT chk_claude_subscription_limit_configs_five_hour_cap CHECK (five_hour_cap_percent >= 0 AND five_hour_cap_percent <= 150)")
	require.Contains(t, sql, "ADD CONSTRAINT chk_claude_subscription_limit_configs_seven_day_cap CHECK (seven_day_cap_percent >= 0 AND seven_day_cap_percent <= 150)")
}

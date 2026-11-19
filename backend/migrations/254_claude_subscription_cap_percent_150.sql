-- Expand the Claude dynamic subscription-limit cap percentage range from 0-100 to 0-150.
ALTER TABLE claude_subscription_limit_configs
    DROP CONSTRAINT IF EXISTS chk_claude_subscription_limit_configs_five_hour_cap;
ALTER TABLE claude_subscription_limit_configs
    ADD CONSTRAINT chk_claude_subscription_limit_configs_five_hour_cap
    CHECK (five_hour_cap_percent >= 0 AND five_hour_cap_percent <= 150);

ALTER TABLE claude_subscription_limit_configs
    DROP CONSTRAINT IF EXISTS chk_claude_subscription_limit_configs_seven_day_cap;
ALTER TABLE claude_subscription_limit_configs
    ADD CONSTRAINT chk_claude_subscription_limit_configs_seven_day_cap
    CHECK (seven_day_cap_percent >= 0 AND seven_day_cap_percent <= 150);

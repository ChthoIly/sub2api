package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestCachesSecurityAuditCompletionSkipsWebSocketStages(t *testing.T) {
	require.True(t, cachesSecurityAuditCompletion("http"))
	require.True(t, cachesSecurityAuditCompletion(""))
	require.False(t, cachesSecurityAuditCompletion("first_turn"))
	require.False(t, cachesSecurityAuditCompletion("subsequent_turn"))
	require.True(t, isSecurityAuditWebSocketStage("first_turn"))
	require.True(t, isSecurityAuditWebSocketStage("subsequent_turn"))
	require.False(t, isSecurityAuditWebSocketStage("http"))
}

func TestRunSecurityAuditDoesNotSkipSubsequentWebSocketTurns(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := &turnCountingEngine{mode: securityaudit.ModeAsync}
	coordinator := securityaudit.NewCoordinator(nil, engine)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)

	subject := middleware2.AuthSubject{UserID: 7, Concurrency: 1}
	first := runSecurityAudit(c, nil, coordinator, nil, nil, subject, "openai_responses", "gpt-test",
		[]byte(`{"type":"response.create","response":{"input":"benign"}}`), "first_turn")
	require.NotNil(t, first)
	require.True(t, first.AllowNextStage)
	require.Equal(t, int64(1), engine.enqueues.Load())
	_, cached := c.Get(securityAuditCompletedContextKey)
	require.False(t, cached, "WebSocket stages must not set the HTTP completion cache")

	// Even if an HTTP path previously cached completion on this Context, WS turns
	// must still audit every response.create payload.
	c.Set(securityAuditCompletedContextKey, true)

	second := runSecurityAudit(c, nil, coordinator, nil, nil, subject, "openai_responses", "gpt-test",
		[]byte(`{"type":"response.create","response":{"input":"malicious follow-up"}}`), "subsequent_turn")
	require.NotNil(t, second)
	require.Equal(t, int64(2), engine.enqueues.Load(), "subsequent WebSocket turns must be audited again")
}

func TestRunSecurityAuditDeduplicatesRepeatedPayloadWithinWebSocketTurn(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := &turnCountingEngine{mode: securityaudit.ModeBlocking}
	coordinator := securityaudit.NewCoordinator(nil, engine)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	payload := []byte(`{"type":"response.create","response":{"input":"same turn"}}`)
	c.Set(securityAuditWSTurnContextKey, 2)
	first := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	second := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	require.NotNil(t, first)
	require.NotNil(t, second)
	require.True(t, first.AllowNextStage)
	require.True(t, second.AllowNextStage)
	require.Equal(t, int64(1), engine.evaluates.Load())

	// The cache holds only one successful same-turn result.
	entry, exists := c.Get(securityAuditWSDedupeContextKey)
	require.True(t, exists)
	require.IsType(t, securityAuditWSDedupeEntry{}, entry)

	c.Set(securityAuditWSTurnContextKey, 3)
	runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	require.Equal(t, int64(2), engine.evaluates.Load())
}

func TestRunSecurityAuditDoesNotCacheFailedWebSocketDecision(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := &turnCountingEngine{
		mode: securityaudit.ModeBlocking,
		decisions: []*securityaudit.PromptDecision{
			{Kind: securityaudit.DecisionUnavailable, AllowNextStage: false},
			{Kind: securityaudit.DecisionAllow, AllowNextStage: true},
		},
	}
	coordinator := securityaudit.NewCoordinator(nil, engine)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	c.Set(securityAuditWSTurnContextKey, 2)
	payload := []byte(`{"type":"response.create","response":{"input":"retry me"}}`)

	first := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	_, cachedAfterFailure := c.Get(securityAuditWSDedupeContextKey)
	second := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")

	require.False(t, first.AllowNextStage)
	require.False(t, cachedAfterFailure)
	require.True(t, second.AllowNextStage)
	require.Equal(t, int64(2), engine.evaluates.Load())
}

func TestRunSecurityAuditDoesNotCacheFlaggedWebSocketDecision(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := &turnCountingEngine{
		mode: securityaudit.ModeBlocking,
		decisions: []*securityaudit.PromptDecision{
			{Kind: securityaudit.DecisionFlag, AllowNextStage: true},
			{Kind: securityaudit.DecisionAllow, AllowNextStage: true},
		},
	}
	coordinator := securityaudit.NewCoordinator(nil, engine)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	c.Set(securityAuditWSTurnContextKey, 2)
	payload := []byte(`{"type":"response.create","response":{"input":"retry flagged"}}`)

	first := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	_, cachedAfterFlag := c.Get(securityAuditWSDedupeContextKey)
	second := runSecurityAudit(c, nil, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")

	require.Equal(t, securityaudit.DecisionFlag, first.Kind)
	require.True(t, first.AllowNextStage)
	require.False(t, cachedAfterFlag)
	require.Equal(t, securityaudit.DecisionAllow, second.Kind)
	require.Equal(t, int64(2), engine.evaluates.Load())
}

func TestRunSecurityAuditLogsWebSocketChecksAndCacheHits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := &turnCountingEngine{mode: securityaudit.ModeBlocking}
	coordinator := securityaudit.NewCoordinator(nil, engine)
	core, logs := observer.New(zap.InfoLevel)
	reqLog := zap.New(core)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	c.Set(securityAuditWSTurnContextKey, 2)
	payload := []byte(`{"type":"response.create","response":{"input":"same turn"}}`)

	runSecurityAudit(c, reqLog, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")
	runSecurityAudit(c, reqLog, coordinator, nil, nil, middleware2.AuthSubject{UserID: 7}, "openai_responses", "gpt-test", payload, "subsequent_turn")

	startLogs := logs.FilterMessage("security_audit.gateway_check_start").All()
	require.Len(t, startLogs, 1)
	require.Equal(t, false, startLogs[0].ContextMap()["cached"])

	doneLogs := logs.FilterMessage("security_audit.gateway_check_done").All()
	require.Len(t, doneLogs, 2)
	require.Equal(t, false, doneLogs[0].ContextMap()["cached"])
	require.Equal(t, true, doneLogs[1].ContextMap()["cached"])
	require.Equal(t, "allow", doneLogs[1].ContextMap()["decision"])
	require.Equal(t, "subsequent_turn", doneLogs[1].ContextMap()["stage"])
	require.Equal(t, int64(1), engine.evaluates.Load())
}

type turnCountingEngine struct {
	mode      securityaudit.Mode
	enqueues  atomic.Int64
	evaluates atomic.Int64
	decisions []*securityaudit.PromptDecision
}

func (e *turnCountingEngine) EffectiveMode() securityaudit.Mode { return e.mode }
func (e *turnCountingEngine) Enqueue(context.Context, securityaudit.Request) error {
	e.enqueues.Add(1)
	return nil
}
func (e *turnCountingEngine) Evaluate(context.Context, securityaudit.Request) (*securityaudit.PromptDecision, error) {
	call := e.evaluates.Add(1)
	if int(call) <= len(e.decisions) {
		return e.decisions[call-1], nil
	}
	return &securityaudit.PromptDecision{Kind: securityaudit.DecisionAllow, AllowNextStage: true}, nil
}

func TestIsOfficialClaudeCodeAuditRequestRequiresStrictClientValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{
"model":"claude-sonnet-4-5",
"system":[{"type":"text","text":"You are Claude Code, Anthropic's official CLI for Claude."}],
"metadata":{"user_id":"user_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa_account__session_12345678-1234-1234-1234-123456789abc"},
"messages":[{"role":"user","content":"hello"}]
}`)

	t.Run("valid official request", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		c.Request.Header.Set("User-Agent", "claude-cli/2.1.260 (external, cli)")
		c.Request.Header.Set("X-App", "cli")
		c.Request.Header.Set("anthropic-beta", "beta")
		c.Request.Header.Set("anthropic-version", "2023-06-01")
		require.True(t, isOfficialClaudeCodeAuditRequest(c, body))
	})

	t.Run("same body without official UA is not trusted", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		c.Request.Header.Set("User-Agent", "curl/8.6.0")
		require.False(t, isOfficialClaudeCodeAuditRequest(c, body))
	})

	t.Run("claude cli UA without required request proof is not trusted", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		c.Request.Header.Set("User-Agent", "claude-cli/2.1.260 (external, cli)")
		require.False(t, isOfficialClaudeCodeAuditRequest(c, body))
	})

	t.Run("official subagent or advisor request without metadata.user_id is trusted for audit stripping only", func(t *testing.T) {
		subReqBody := []byte(`{
"model":"claude-opus-5-5",
"system":[{"type":"text","text":"x-anthropic-billing-header: cc_version=2.1.314.858; cc_entrypoint=codexhost-sdk; cc_is_subagent=true;"},{"type":"text","text":"You are a Claude agent, built on Anthropic's Claude Agent SDK."}],
"messages":[{"role":"user","content":"hello"}]
}`)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		c.Request.Header.Set("User-Agent", "claude-cli/2.1.314 (external, sdk-cli)")
		c.Request.Header.Set("X-App", "cli")
		c.Request.Header.Set("anthropic-beta", "beta")
		c.Request.Header.Set("anthropic-version", "2023-06-01")
		require.True(t, isOfficialClaudeCodeAuditRequest(c, subReqBody))
		require.False(t, service.IsClaudeCodeClient(c.Request.Context()), "gateway ClaudeCodeOnly access flag must remain strict")
	})
}

func TestBuildSecurityAuditRequestCarriesOfficialClaudeCodeFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{
"model":"claude-sonnet-4-5",
"system":[{"type":"text","text":"You are Claude Code, Anthropic's official CLI for Claude."}],
"metadata":{"user_id":"user_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa_account__session_12345678-1234-1234-1234-123456789abc"},
"messages":[{"role":"user","content":"hello"}]
}`)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("User-Agent", "claude-cli/2.1.260 (external, cli)")
	c.Request.Header.Set("X-App", "cli")
	c.Request.Header.Set("anthropic-beta", "beta")
	c.Request.Header.Set("anthropic-version", "2023-06-01")

	legacy := buildContentModerationInput(c, nil, middleware2.AuthSubject{UserID: 7}, "anthropic_messages", "claude-sonnet-4-5", body)
	request := buildSecurityAuditRequest(c, nil, legacy, body, "http")
	require.True(t, request.OfficialClaudeCodeClient)

	nonCLIRecorder := httptest.NewRecorder()
	nonCLI, _ := gin.CreateTestContext(nonCLIRecorder)
	nonCLI.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	nonCLI.Request.Header.Set("User-Agent", "curl/8.6.0")
	legacy = buildContentModerationInput(nonCLI, nil, middleware2.AuthSubject{UserID: 7}, "anthropic_messages", "claude-sonnet-4-5", body)
	request = buildSecurityAuditRequest(nonCLI, nil, legacy, body, "http")
	require.False(t, request.OfficialClaudeCodeClient)
}

func TestBuildSecurityAuditRequestRecognizesSeveritySecurityMonitorWithoutBillingBlock(t *testing.T) {
	gin.SetMode(gin.TestMode)
	severityMonitor := "You are a security monitor for autonomous AI coding agents.\n\n" +
		"## Threat Model\n- `<transcript>`: context\n" +
		"## Environment\n- **Source control**: Only F:\\魔镜\\魔镜Server\n" +
		"## Definitions\n" + strings.Repeat("Security policy specification line.\n", 350) +
		"\n## HARD BLOCK\n## SOFT BLOCK\n## Output Format\nRespond with <severity>N</severity> ONLY.\n"
	body, err := json.Marshal(map[string]any{
		"model":  "claude-opus-5-5",
		"system": []map[string]any{{"type": "text", "text": severityMonitor}},
		"metadata": map[string]any{
			"user_id": `{"device_id":"2572dd5b8b7295263edb82ea2c1bab407dd8d8405243e3aa19fc0dc5002bf1fc","account_uuid":"","session_id":"03ffdc5a-33a1-4e85-bc66-551523eea7a8"}`,
		},
		"messages": []map[string]any{
			{"role": "user", "content": "Stage 1 does NOT apply user intent or ALLOW exceptions — stage 2 will handle those.\n<transcript>user: check status</transcript>"},
		},
	})
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("User-Agent", "claude-cli/2.1.325 (external, cli)")
	c.Request.Header.Set("X-App", "cli")
	c.Request.Header.Set("anthropic-beta", "claude-code-20250219")
	c.Request.Header.Set("anthropic-version", "2023-06-01")

	legacy := buildContentModerationInput(c, nil, middleware2.AuthSubject{UserID: 8}, "anthropic_messages", "claude-opus-5-5", body)
	request := buildSecurityAuditRequest(c, nil, legacy, body, "http")
	require.True(t, request.OfficialClaudeCodeClient)

	snapshot, err := securityaudit.ExtractPromptSnapshot(request)
	require.NoError(t, err)
	require.NotContains(t, snapshot.ScanText, "You are a security monitor for autonomous AI coding agents.")
	require.NotContains(t, snapshot.ScanText, "## Definitions")
	require.Contains(t, snapshot.ScanText, "F:\\魔镜\\魔镜Server")
	require.Contains(t, snapshot.ScanText, "user: check status")
}

package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/embercore-labs/embercore/packages/engine/agents/apollo"
	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hephaestus"
	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/internal/store"
)

// --- mock provider ---

type mockProvider struct {
	response string
	err      error
}

func (m *mockProvider) Complete(_ context.Context, _ []provider.Message, _ provider.Options) (*provider.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &provider.Response{Content: m.response}, nil
}

func (m *mockProvider) Name() string { return "mock" }

// --- helpers ---

func newTestHestia(t *testing.T) *hestia.Hestia {
	t.Helper()
	h, err := hestia.New(":memory:")
	require.NoError(t, err)
	return h
}

func callTool(args map[string]any) mcp.CallToolRequest {
	return mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: args,
		},
	}
}

// --- registration tests ---

func TestToolRegistration(t *testing.T) {
	s, err := New()
	require.NoError(t, err)
	require.NotNil(t, s)
	require.NotNil(t, s.mcpServer)

	// Verify all 6 tools are registered by calling ListTools.
	resp := s.mcpServer.HandleMessage(context.Background(), json.RawMessage(`{
		"jsonrpc": "2.0",
		"id": 1,
		"method": "tools/list"
	}`))

	data, err := json.Marshal(resp)
	require.NoError(t, err)

	toolNames := []string{
		"embercore_plan", "embercore_run", "embercore_copy",
		"embercore_build", "embercore_status", "embercore_refine",
	}

	for _, name := range toolNames {
		assert.Contains(t, string(data), name, "tool %q should be registered", name)
	}
}

// --- handler tests ---

func TestHandlePlan_MissingBrief(t *testing.T) {
	s, _ := New()
	result, err := s.handlePlan(context.Background(), callTool(map[string]any{}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandlePlan_NoAthena(t *testing.T) {
	s, _ := New()
	result, err := s.handlePlan(context.Background(), callTool(map[string]any{"brief": "test"}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "athena agent is not configured")
}

func TestHandlePlan_Success(t *testing.T) {
	mp := &mockProvider{response: "```yaml\nname: test-plan\nversion: \"1\"\ndescription: A test\nagents_used: [Apollo]\ncheckpoints:\n  - id: s1\n    agent: Apollo\n    action: generate\n```"}
	h := newTestHestia(t)
	a := athena.New(mp, h)

	s, _ := New(WithAthena(a), WithHestia(h))
	result, err := s.handlePlan(context.Background(), callTool(map[string]any{"brief": "Launch a SaaS product"}))
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

func TestHandleRun_MissingPlanYAML(t *testing.T) {
	s, _ := New()
	result, err := s.handleRun(context.Background(), callTool(map[string]any{}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleRun_NoHermes(t *testing.T) {
	s, _ := New()
	result, err := s.handleRun(context.Background(), callTool(map[string]any{"plan_yaml": "name: x"}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "hermes agent is not configured")
}

func TestHandleRun_InvalidYAML(t *testing.T) {
	mp := &mockProvider{}
	h := newTestHestia(t)

	s, _ := New(
		WithHermes(hermes.New(mp, h, nil)),
		WithHestia(h),
	)
	result, err := s.handleRun(context.Background(), callTool(map[string]any{
		"plan_yaml": "not: valid: plan",
	}))
	require.NoError(t, err)
	// Should fail during validation (no checkpoints)
	assert.True(t, result.IsError)
}

func TestHandleCopy_MissingType(t *testing.T) {
	s, _ := New()
	result, err := s.handleCopy(context.Background(), callTool(map[string]any{
		"brief": "Write something",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleCopy_InvalidType(t *testing.T) {
	mp := &mockProvider{response: "Hello world"}
	s, _ := New(WithApollo(apollo.New(apollo.WithProvider(mp))))
	result, err := s.handleCopy(context.Background(), callTool(map[string]any{
		"type":  "invalid-type",
		"brief": "Write something",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "invalid type")
}

func TestHandleCopy_MissingBrief(t *testing.T) {
	mp := &mockProvider{response: "Hello world"}
	s, _ := New(WithApollo(apollo.New(apollo.WithProvider(mp))))
	result, err := s.handleCopy(context.Background(), callTool(map[string]any{
		"type": "blog",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleCopy_Success(t *testing.T) {
	mp := &mockProvider{response: "This is a great blog post about our amazing product launch."}
	s, _ := New(WithApollo(apollo.New(apollo.WithProvider(mp))))
	result, err := s.handleCopy(context.Background(), callTool(map[string]any{
		"type":      "blog",
		"brief":     "Write about our product launch",
		"tone":      "professional",
		"audience":  "developers",
		"max_words": 500,
		"keywords":  []any{"product", "launch"},
	}))
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

func TestHandleBuild_MissingType(t *testing.T) {
	s, _ := New()
	result, err := s.handleBuild(context.Background(), callTool(map[string]any{
		"content": map[string]any{"body": "hello"},
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleBuild_InvalidType(t *testing.T) {
	mp := &mockProvider{response: "<html>built</html>"}
	s, _ := New(WithHephaestus(hephaestus.New(hephaestus.WithProvider(mp))))
	result, err := s.handleBuild(context.Background(), callTool(map[string]any{
		"type":    "invalid-type",
		"content": map[string]any{"body": "hello"},
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "invalid type")
}

func TestHandleBuild_MissingContent(t *testing.T) {
	mp := &mockProvider{response: "<html>built</html>"}
	s, _ := New(WithHephaestus(hephaestus.New(hephaestus.WithProvider(mp))))
	result, err := s.handleBuild(context.Background(), callTool(map[string]any{
		"type": "email-html",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "content")
}

func TestHandleBuild_InvalidFormat(t *testing.T) {
	mp := &mockProvider{response: "<html>built</html>"}
	s, _ := New(WithHephaestus(hephaestus.New(hephaestus.WithProvider(mp))))
	result, err := s.handleBuild(context.Background(), callTool(map[string]any{
		"type":    "email-html",
		"content": map[string]any{"body": "hello"},
		"format":  "pdf",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "invalid format")
}

func TestHandleStatus_NoHestia(t *testing.T) {
	s, _ := New()
	result, err := s.handleStatus(context.Background(), callTool(map[string]any{}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "hestia agent is not configured")
}

func TestHandleStatus_ListPlans(t *testing.T) {
	h := newTestHestia(t)
	s, _ := New(WithHestia(h))

	result, err := s.handleStatus(context.Background(), callTool(map[string]any{}))
	require.NoError(t, err)
	assert.False(t, result.IsError)
	assertContains(t, result, "plans")
}

func TestHandleStatus_SpecificPlan(t *testing.T) {
	h := newTestHestia(t)
	planID, err := h.SavePlan(context.Background(), "test-plan", "name: test", "a brief")
	require.NoError(t, err)

	s, _ := New(WithHestia(h))
	result, err := s.handleStatus(context.Background(), callTool(map[string]any{
		"plan_id": planID,
	}))
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

func TestHandleRefine_MissingContent(t *testing.T) {
	s, _ := New()
	result, err := s.handleRefine(context.Background(), callTool(map[string]any{
		"feedback": "make it shorter",
		"type":     "blog",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleRefine_MissingFeedback(t *testing.T) {
	s, _ := New()
	result, err := s.handleRefine(context.Background(), callTool(map[string]any{
		"content": "some text",
		"type":    "blog",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestHandleRefine_InvalidType(t *testing.T) {
	mp := &mockProvider{response: "refined content"}
	s, _ := New(WithApollo(apollo.New(apollo.WithProvider(mp))))
	result, err := s.handleRefine(context.Background(), callTool(map[string]any{
		"content":  "some text",
		"feedback": "make it better",
		"type":     "invalid",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "invalid type")
}

func TestHandleRefine_NoApollo(t *testing.T) {
	s, _ := New()
	result, err := s.handleRefine(context.Background(), callTool(map[string]any{
		"content":  "some text",
		"feedback": "make it better",
		"type":     "blog",
	}))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assertContains(t, result, "apollo agent is not configured")
}

func TestHandleRefine_Success(t *testing.T) {
	mp := &mockProvider{response: "This is a refined and improved blog post."}
	s, _ := New(WithApollo(apollo.New(apollo.WithProvider(mp))))
	result, err := s.handleRefine(context.Background(), callTool(map[string]any{
		"content":  "Original blog post text here.",
		"feedback": "Make it more concise and professional.",
		"type":     "blog",
	}))
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

// --- validation helpers ---

func TestValidContentType(t *testing.T) {
	for _, ct := range []string{"blog", "email", "social", "headline", "ad", "landing-page", "newsletter"} {
		assert.True(t, validContentType(ct), ct)
	}
	assert.False(t, validContentType("invalid"))
}

func TestValidOutputType(t *testing.T) {
	for _, ot := range []string{"email-html", "blog-post", "social-pack", "campaign-kit", "landing-page", "newsletter-html"} {
		assert.True(t, validOutputType(ot), ot)
	}
	assert.False(t, validOutputType("invalid"))
}

func TestValidOutputFormat(t *testing.T) {
	for _, f := range []string{"html", "markdown", "plaintext", "json"} {
		assert.True(t, validOutputFormat(f), f)
	}
	assert.False(t, validOutputFormat("pdf"))
}

// assertContains checks that a CallToolResult's text content contains the substring.
func assertContains(t *testing.T, result *mcp.CallToolResult, substr string) {
	t.Helper()
	for _, c := range result.Content {
		tc, ok := mcp.AsTextContent(c)
		if ok && tc != nil {
			if assert.Contains(t, tc.Text, substr) {
				return
			}
		}
	}
	t.Errorf("result content does not contain %q", substr)
}

// Ensure unused imports are consumed.
var (
	_ store.ListOpts
)

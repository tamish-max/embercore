package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Factory tests
// ---------------------------------------------------------------------------

func TestNewFromEnv_DefaultsToAnthropic(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test-key")

	p, err := NewFromEnv()
	require.NoError(t, err)
	assert.Equal(t, "anthropic", p.Name())
}

func TestNewFromEnv_Anthropic_MissingKey(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "anthropic")
	t.Setenv("ANTHROPIC_API_KEY", "")

	_, err := NewFromEnv()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ANTHROPIC_API_KEY")
}

func TestNewFromEnv_OpenAI(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "sk-openai-test-key")

	p, err := NewFromEnv()
	require.NoError(t, err)
	assert.Equal(t, "openai", p.Name())
}

func TestNewFromEnv_OpenAI_MissingKey(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "")

	_, err := NewFromEnv()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "OPENAI_API_KEY")
}

func TestNewFromEnv_UnknownProvider(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "gemini")

	_, err := NewFromEnv()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown EMBERCORE_PROVIDER")
}

func TestNewFromEnv_ModelOverride(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "anthropic")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test-key")
	t.Setenv("EMBERCORE_MODEL", "claude-haiku-3")

	p, err := NewFromEnv()
	require.NoError(t, err)
	ap, ok := p.(*AnthropicProvider)
	require.True(t, ok)
	assert.Equal(t, "claude-haiku-3", ap.model)
}

func TestNewFromEnv_OpenAI_ModelOverride(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "sk-openai-test-key")
	t.Setenv("EMBERCORE_MODEL", "gpt-4o-mini")

	p, err := NewFromEnv()
	require.NoError(t, err)
	op, ok := p.(*OpenAIProvider)
	require.True(t, ok)
	assert.Equal(t, "gpt-4o-mini", op.model)
}

func TestNewFromEnv_OpenAI_BaseURL(t *testing.T) {
	t.Setenv("EMBERCORE_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "sk-openai-test-key")
	t.Setenv("OPENAI_BASE_URL", "http://localhost:11434/v1")

	p, err := NewFromEnv()
	require.NoError(t, err)
	op, ok := p.(*OpenAIProvider)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:11434/v1", op.baseURL)
}

// ---------------------------------------------------------------------------
// Provider creation tests
// ---------------------------------------------------------------------------

func TestNewAnthropic_EmptyKey(t *testing.T) {
	_, err := NewAnthropic("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ANTHROPIC_API_KEY is required")
}

func TestNewAnthropic_ValidKey(t *testing.T) {
	p, err := NewAnthropic("sk-ant-test-key")
	require.NoError(t, err)
	assert.Equal(t, "anthropic", p.Name())
	assert.Equal(t, defaultAnthropicModel, p.model)
}

func TestNewOpenAI_EmptyKey(t *testing.T) {
	_, err := NewOpenAI("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "OPENAI_API_KEY is required")
}

func TestNewOpenAI_ValidKey(t *testing.T) {
	p, err := NewOpenAI("sk-openai-test-key")
	require.NoError(t, err)
	assert.Equal(t, "openai", p.Name())
	assert.Equal(t, defaultOpenAIModel, p.model)
}

func TestNewOpenAI_WithBaseURL(t *testing.T) {
	p, err := NewOpenAI("sk-openai-test-key", WithBaseURL("http://localhost:11434/v1"))
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:11434/v1", p.baseURL)
}

// ---------------------------------------------------------------------------
// Mock HTTP server helpers
// ---------------------------------------------------------------------------

// anthropicResponse builds a canned Anthropic Messages API JSON response.
func anthropicResponse(content, model, stopReason string, inputTok, outputTok int) []byte {
	resp := map[string]any{
		"id":    "msg_test_123",
		"type":  "message",
		"role":  "assistant",
		"model": model,
		"content": []map[string]any{
			{"type": "text", "text": content},
		},
		"stop_reason": stopReason,
		"usage": map[string]any{
			"input_tokens":  inputTok,
			"output_tokens": outputTok,
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

// openaiResponse builds a canned OpenAI Chat Completion JSON response.
func openaiResponse(content, model, finishReason string, promptTok, completionTok int) []byte {
	resp := map[string]any{
		"id":      "chatcmpl-test123",
		"object":  "chat.completion",
		"created": 1700000000,
		"model":   model,
		"choices": []map[string]any{
			{
				"index": 0,
				"message": map[string]any{
					"role":    "assistant",
					"content": content,
				},
				"finish_reason": finishReason,
			},
		},
		"usage": map[string]any{
			"prompt_tokens":     promptTok,
			"completion_tokens": completionTok,
			"total_tokens":      promptTok + completionTok,
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

// ---------------------------------------------------------------------------
// Mock HTTP integration tests — OpenAI provider
// ---------------------------------------------------------------------------

func TestOpenAI_Complete_MockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request basics.
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/chat/completions")

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "gpt-4o", body["model"])

		msgs, ok := body["messages"].([]any)
		require.True(t, ok)
		assert.GreaterOrEqual(t, len(msgs), 1)

		w.Header().Set("Content-Type", "application/json")
		w.Write(openaiResponse("Hello from mock!", "gpt-4o", "stop", 10, 5))
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	resp, err := p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.NoError(t, err)

	assert.Equal(t, "Hello from mock!", resp.Content)
	assert.Equal(t, "gpt-4o", resp.Model)
	assert.Equal(t, 10, resp.Usage.InputTokens)
	assert.Equal(t, 5, resp.Usage.OutputTokens)
	assert.Equal(t, "stop", resp.StopReason)
}

func TestOpenAI_Complete_WithSystemMessage(t *testing.T) {
	var receivedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedBody)
		w.Header().Set("Content-Type", "application/json")
		w.Write(openaiResponse("OK", "gpt-4o", "stop", 5, 3))
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hello"},
	}, Options{System: "You are helpful"})
	require.NoError(t, err)

	msgs := receivedBody["messages"].([]any)
	// System from Options + user message
	require.GreaterOrEqual(t, len(msgs), 2)
	first := msgs[0].(map[string]any)
	assert.Equal(t, "system", first["role"])
	assert.Equal(t, "You are helpful", first["content"])
}

func TestOpenAI_Complete_ModelOverride(t *testing.T) {
	var receivedModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		receivedModel = body["model"].(string)
		w.Header().Set("Content-Type", "application/json")
		w.Write(openaiResponse("OK", "gpt-4o-mini", "stop", 5, 3))
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{Model: "gpt-4o-mini"})
	require.NoError(t, err)
	assert.Equal(t, "gpt-4o-mini", receivedModel)
}

func TestOpenAI_Complete_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": {"message": "internal error", "type": "server_error"}}`))
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider/openai")
}

func TestOpenAI_Complete_UnsupportedRole(t *testing.T) {
	p, err := NewOpenAI("sk-test-key")
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "invalid_role", Content: "Hi"},
	}, Options{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported role")
}

// ---------------------------------------------------------------------------
// Mock HTTP integration tests — Anthropic provider
// ---------------------------------------------------------------------------

func TestAnthropic_Complete_MockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/messages")

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		w.Header().Set("Content-Type", "application/json")
		w.Write(anthropicResponse("Hello from Anthropic mock!", "claude-sonnet-4-20250514", "end_turn", 15, 8))
	}))
	defer srv.Close()

	p, err := newAnthropicWithBaseURL("sk-ant-test-key", srv.URL)
	require.NoError(t, err)

	resp, err := p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.NoError(t, err)

	assert.Equal(t, "Hello from Anthropic mock!", resp.Content)
	assert.Equal(t, "claude-sonnet-4-20250514", resp.Model)
	assert.Equal(t, 15, resp.Usage.InputTokens)
	assert.Equal(t, 8, resp.Usage.OutputTokens)
	assert.Equal(t, "end_turn", resp.StopReason)
}

func TestAnthropic_Complete_SystemFromMessages(t *testing.T) {
	var receivedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedBody)
		w.Header().Set("Content-Type", "application/json")
		w.Write(anthropicResponse("OK", "claude-sonnet-4-20250514", "end_turn", 5, 3))
	}))
	defer srv.Close()

	p, err := newAnthropicWithBaseURL("sk-ant-test-key", srv.URL)
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "system", Content: "Be concise"},
		{Role: "user", Content: "Hello"},
	}, Options{})
	require.NoError(t, err)

	// System messages should be in the top-level "system" param, not in messages.
	if system, ok := receivedBody["system"]; ok {
		sysArr, ok := system.([]any)
		require.True(t, ok)
		require.GreaterOrEqual(t, len(sysArr), 1)
		sysBlock := sysArr[0].(map[string]any)
		assert.Equal(t, "Be concise", sysBlock["text"])
	}

	// Messages should only contain user messages.
	msgs := receivedBody["messages"].([]any)
	for _, m := range msgs {
		msg := m.(map[string]any)
		assert.NotEqual(t, "system", msg["role"])
	}
}

func TestAnthropic_Complete_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"internal error"}}`))
	}))
	defer srv.Close()

	p, err := newAnthropicWithBaseURL("sk-ant-test-key", srv.URL)
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider/anthropic")
}

func TestAnthropic_Complete_UnsupportedRole(t *testing.T) {
	p, err := NewAnthropic("sk-ant-test-key")
	require.NoError(t, err)

	_, err = p.Complete(context.Background(), []Message{
		{Role: "function", Content: "bad role"},
	}, Options{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported role")
}

func TestOpenAI_Complete_EmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"id":      "chatcmpl-empty",
			"object":  "chat.completion",
			"created": 1700000000,
			"model":   "gpt-4o",
			"choices": []any{},
			"usage":   map[string]any{"prompt_tokens": 5, "completion_tokens": 0, "total_tokens": 5},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	resp, err := p.Complete(context.Background(), []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.NoError(t, err)
	assert.Equal(t, "", resp.Content)
}

func TestOpenAI_Complete_ContextCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Never respond — the context should cancel first.
		<-r.Context().Done()
	}))
	defer srv.Close()

	p, err := NewOpenAI("sk-test-key", WithBaseURL(srv.URL))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err = p.Complete(ctx, []Message{
		{Role: "user", Content: "Hi"},
	}, Options{})
	require.Error(t, err)
}

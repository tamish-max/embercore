package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/embercore-labs/embercore/packages/engine/agents/apollo"
	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hephaestus"
	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/internal/store"
	"github.com/embercore-labs/embercore/packages/engine/plan"
)

// handlePlan generates a marketing plan via Athena.
func (s *Server) handlePlan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.athena == nil {
		return mcp.NewToolResultError("embercore_plan: athena agent is not configured"), nil
	}

	brief, err := req.RequireString("brief")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_plan: %v", err)), nil
	}

	opts := athena.PlanOpts{
		Persist: s.hestia != nil,
	}

	spec, err := s.athena.GeneratePlan(ctx, brief, opts)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_plan: %v", err)), nil
	}

	yamlBytes, err := athena.ToYAML(spec)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_plan: failed to marshal plan: %v", err)), nil
	}

	return mcp.NewToolResultText(string(yamlBytes)), nil
}

// handleRun executes a plan via Hermes.
func (s *Server) handleRun(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.hermes == nil {
		return mcp.NewToolResultError("embercore_run: hermes agent is not configured"), nil
	}

	planYAML, err := req.RequireString("plan_yaml")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_run: %v", err)), nil
	}

	autoApprove := req.GetBool("auto_approve", false)

	spec, err := plan.Parse([]byte(planYAML))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_run: invalid plan YAML: %v", err)), nil
	}

	result, err := s.hermes.ExecutePlan(ctx, spec, hermes.ExecOpts{AutoApprove: autoApprove})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_run: %v", err)), nil
	}

	return toJSONResult(result)
}

// handleCopy generates marketing copy via Apollo.
func (s *Server) handleCopy(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.apollo == nil {
		return mcp.NewToolResultError("embercore_copy: apollo agent is not configured"), nil
	}

	contentType, err := req.RequireString("type")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_copy: %v", err)), nil
	}
	if !validContentType(contentType) {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_copy: invalid type %q", contentType)), nil
	}

	brief, err := req.RequireString("brief")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_copy: %v", err)), nil
	}

	copyReq := apollo.CopyRequest{
		Type:     apollo.ContentType(contentType),
		Brief:    brief,
		Tone:     req.GetString("tone", ""),
		Audience: req.GetString("audience", ""),
		Constraints: apollo.Constraints{
			MaxWords: req.GetInt("max_words", 0),
			Platform: req.GetString("platform", ""),
			Keywords: req.GetStringSlice("keywords", nil),
		},
	}

	result, err := s.apollo.GenerateCopy(ctx, copyReq)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_copy: %v", err)), nil
	}

	return toJSONResult(result)
}

// handleBuild assembles content via Hephaestus.
func (s *Server) handleBuild(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.hephaestus == nil {
		return mcp.NewToolResultError("embercore_build: hephaestus agent is not configured"), nil
	}

	outputType, err := req.RequireString("type")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_build: %v", err)), nil
	}
	if !validOutputType(outputType) {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_build: invalid type %q", outputType)), nil
	}

	args := req.GetArguments()
	contentRaw, ok := args["content"]
	if !ok {
		return mcp.NewToolResultError("embercore_build: missing required argument \"content\""), nil
	}

	contentMap, err := toStringMap(contentRaw)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_build: content: %v", err)), nil
	}

	format := req.GetString("format", "html")
	if !validOutputFormat(format) {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_build: invalid format %q", format)), nil
	}

	buildReq := hephaestus.BuildRequest{
		Type:     hephaestus.OutputType(outputType),
		Content:  contentMap,
		Format:   hephaestus.OutputFormat(format),
		Template: req.GetString("template", ""),
	}

	result, err := s.hephaestus.Build(ctx, buildReq)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_build: %v", err)), nil
	}

	return toJSONResult(result)
}

// handleStatus checks plan/run status via Hestia.
func (s *Server) handleStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.hestia == nil {
		return mcp.NewToolResultError("embercore_status: hestia agent is not configured"), nil
	}

	planID := req.GetString("plan_id", "")

	if planID != "" {
		// Get specific plan and its latest run.
		p, err := s.hestia.GetPlan(ctx, planID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("embercore_status: %v", err)), nil
		}

		run, err := s.hestia.GetLatestRun(ctx, planID)
		if err != nil {
			// No run yet — just return plan info.
			return toJSONResult(map[string]any{
				"plan":   p,
				"run":    nil,
				"status": p.Status,
			})
		}

		state, err := s.hestia.GetRunState(ctx, run.ID)
		if err != nil {
			return toJSONResult(map[string]any{
				"plan": p,
				"run":  run,
			})
		}

		return toJSONResult(state)
	}

	// No plan_id — list recent plans.
	plans, err := s.hestia.ListPlans(ctx, store.ListOpts{Limit: 10})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_status: %v", err)), nil
	}

	return toJSONResult(map[string]any{
		"plans": plans,
		"count": len(plans),
	})
}

// handleRefine refines existing copy via Apollo.
func (s *Server) handleRefine(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if s.apollo == nil {
		return mcp.NewToolResultError("embercore_refine: apollo agent is not configured"), nil
	}

	content, err := req.RequireString("content")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_refine: %v", err)), nil
	}

	feedback, err := req.RequireString("feedback")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_refine: %v", err)), nil
	}

	contentType, err := req.RequireString("type")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_refine: %v", err)), nil
	}
	if !validContentType(contentType) {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_refine: invalid type %q", contentType)), nil
	}

	original := &apollo.CopyResult{
		Content: content,
		Type:    apollo.ContentType(contentType),
	}

	result, err := s.apollo.Refine(ctx, original, feedback)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("embercore_refine: %v", err)), nil
	}

	return toJSONResult(result)
}

// --- helpers ---

func toJSONResult(v any) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}

func toStringMap(v any) (map[string]string, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected object, got %T", v)
	}
	result := make(map[string]string, len(m))
	for k, val := range m {
		s, ok := val.(string)
		if !ok {
			result[k] = fmt.Sprintf("%v", val)
		} else {
			result[k] = s
		}
	}
	return result, nil
}

var validContentTypes = map[string]bool{
	"blog": true, "email": true, "social": true, "headline": true,
	"ad": true, "landing-page": true, "newsletter": true,
}

func validContentType(t string) bool {
	return validContentTypes[t]
}

var validOutputTypes = map[string]bool{
	"email-html": true, "blog-post": true, "social-pack": true,
	"campaign-kit": true, "landing-page": true, "newsletter-html": true,
}

func validOutputType(t string) bool {
	return validOutputTypes[t]
}

var validOutputFormats = map[string]bool{
	"html": true, "markdown": true, "plaintext": true, "json": true,
}

func validOutputFormat(f string) bool {
	return validOutputFormats[f]
}

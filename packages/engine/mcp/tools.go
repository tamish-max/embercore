package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
)

// registerTools adds all six Embercore tools to the MCP server.
func registerTools(s *Server) {
	s.mcpServer.AddTool(planTool(), s.handlePlan)
	s.mcpServer.AddTool(runTool(), s.handleRun)
	s.mcpServer.AddTool(copyTool(), s.handleCopy)
	s.mcpServer.AddTool(buildTool(), s.handleBuild)
	s.mcpServer.AddTool(statusTool(), s.handleStatus)
	s.mcpServer.AddTool(refineTool(), s.handleRefine)
}

func planTool() mcp.Tool {
	return mcp.NewTool("embercore_plan",
		mcp.WithDescription("Generate a marketing plan from a product brief using the Athena planner agent."),
		mcp.WithString("brief",
			mcp.Required(),
			mcp.Description("Product brief or goal description"),
		),
		mcp.WithString("model",
			mcp.Description("LLM model override (optional)"),
		),
	)
}

func runTool() mcp.Tool {
	return mcp.NewTool("embercore_run",
		mcp.WithDescription("Execute a marketing plan using the Hermes orchestration agent."),
		mcp.WithString("plan_yaml",
			mcp.Required(),
			mcp.Description("YAML plan content to execute"),
		),
		mcp.WithBoolean("auto_approve",
			mcp.Description("Skip checkpoint approval gates (default: false)"),
		),
	)
}

func copyTool() mcp.Tool {
	return mcp.NewTool("embercore_copy",
		mcp.WithDescription("Generate marketing copy using the Apollo creative writing agent."),
		mcp.WithString("type",
			mcp.Required(),
			mcp.Description("Content type to generate"),
			mcp.Enum("blog", "email", "social", "headline", "ad", "landing-page", "newsletter"),
		),
		mcp.WithString("brief",
			mcp.Required(),
			mcp.Description("What to write about"),
		),
		mcp.WithString("tone",
			mcp.Description("Writing tone: professional, casual, playful, urgent, inspirational"),
		),
		mcp.WithString("audience",
			mcp.Description("Target audience description"),
		),
		mcp.WithInteger("max_words",
			mcp.Description("Maximum word count"),
		),
		mcp.WithString("platform",
			mcp.Description("Target platform: twitter, linkedin, instagram, facebook"),
		),
		mcp.WithArray("keywords",
			mcp.Description("SEO keywords to include"),
			mcp.Items(map[string]any{"type": "string"}),
		),
	)
}

func buildTool() mcp.Tool {
	return mcp.NewTool("embercore_build",
		mcp.WithDescription("Assemble content into deliverables using the Hephaestus builder agent."),
		mcp.WithString("type",
			mcp.Required(),
			mcp.Description("Output type"),
			mcp.Enum("email-html", "blog-post", "social-pack", "campaign-kit", "landing-page", "newsletter-html"),
		),
		mcp.WithObject("content",
			mcp.Required(),
			mcp.Description("Keyed content pieces, e.g. {\"headline\": \"...\", \"body\": \"...\"}"),
		),
		mcp.WithString("format",
			mcp.Description("Output format"),
			mcp.Enum("html", "markdown", "plaintext", "json"),
		),
		mcp.WithString("template",
			mcp.Description("Optional template name or inline template"),
		),
	)
}

func statusTool() mcp.Tool {
	return mcp.NewTool("embercore_status",
		mcp.WithDescription("Check plan or run status using the Hestia memory agent."),
		mcp.WithString("plan_id",
			mcp.Description("Plan ID to check. If omitted, lists recent plans."),
		),
	)
}

func refineTool() mcp.Tool {
	return mcp.NewTool("embercore_refine",
		mcp.WithDescription("Refine existing marketing copy using the Apollo creative writing agent."),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Original content to refine"),
		),
		mcp.WithString("feedback",
			mcp.Required(),
			mcp.Description("Feedback describing desired changes"),
		),
		mcp.WithString("type",
			mcp.Required(),
			mcp.Description("Content type of the original"),
			mcp.Enum("blog", "email", "social", "headline", "ad", "landing-page", "newsletter"),
		),
	)
}

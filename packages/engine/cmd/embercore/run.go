package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/plan"
	"github.com/spf13/cobra"
)

func newRunCmd() *cobra.Command {
	var (
		flagAutoApprove bool
		flagModel       string
		flagProvider    string
	)

	cmd := &cobra.Command{
		Use:   "run <plan-id or plan.yaml>",
		Short: "Execute a marketing plan",
		Long:  "Accepts a plan ID (from storage) or path to a YAML plan file and executes it with Hermes.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			log := initLogger(flagVerbose)
			target := args[0]

			if flagProvider != "" {
				if err := os.Setenv("EMBERCORE_PROVIDER", flagProvider); err != nil {
					return fmt.Errorf("setting EMBERCORE_PROVIDER: %w", err)
				}
			}
			if flagModel != "" {
				if err := os.Setenv("EMBERCORE_MODEL", flagModel); err != nil {
					return fmt.Errorf("setting EMBERCORE_MODEL: %w", err)
				}
			}

			p, err := provider.NewFromEnv()
			if err != nil {
				return fmt.Errorf("initializing provider: %w", err)
			}

			h, err := hestia.New(getDBPath())
			if err != nil {
				return fmt.Errorf("initializing storage: %w", err)
			}

			// Resolve the plan spec
			var spec *plan.Spec
			var planID string

			if isFilePath(target) {
				data, err := os.ReadFile(target)
				if err != nil {
					return fmt.Errorf("reading plan file: %w", err)
				}
				spec, err = plan.Parse(data)
				if err != nil {
					return fmt.Errorf("parsing plan file: %w", err)
				}
				if err := plan.Validate(spec); err != nil {
					return fmt.Errorf("validating plan: %w", err)
				}
			} else {
				planID = target
				storedPlan, err := h.GetPlan(ctx, planID)
				if err != nil {
					return fmt.Errorf("loading plan %s: %w", planID, err)
				}
				spec, err = plan.Parse([]byte(storedPlan.YAMLContent))
				if err != nil {
					return fmt.Errorf("parsing stored plan: %w", err)
				}
			}

			herm := hermes.New(p, h, log)

			// Set up checkpoint handler unless auto-approve
			if !flagAutoApprove {
				herm = herm.WithCheckpointHandler(interactiveApproval)
			}

			log.Debug("executing plan", "target", target, "auto_approve", flagAutoApprove)
			fmt.Fprintf(os.Stderr, "%s▶ Running plan:%s %s\n", colorBold, colorReset, spec.Name)

			start := time.Now()
			result, err := herm.ExecutePlan(ctx, spec, hermes.ExecOpts{
				AutoApprove: flagAutoApprove,
				PlanID:      planID,
			})
			elapsed := time.Since(start)

			if err != nil {
				if ctx.Err() != nil {
					fmt.Fprintf(os.Stderr, "\n%sCancelled by user%s\n", colorYellow, colorReset)
					os.Exit(2)
				}
				return fmt.Errorf("executing plan: %w", err)
			}

			printResult(result, elapsed)
			return nil
		},
	}

	cmd.Flags().BoolVar(&flagAutoApprove, "auto-approve", false, "skip checkpoint approval prompts")
	cmd.Flags().StringVar(&flagModel, "model", "", "LLM model to use")
	cmd.Flags().StringVar(&flagProvider, "provider", "", "AI provider (anthropic|openai)")

	return cmd
}

// isFilePath checks if the target looks like a file path (has extension or path separator).
func isFilePath(s string) bool {
	if strings.HasSuffix(s, ".yaml") || strings.HasSuffix(s, ".yml") {
		return true
	}
	if strings.ContainsAny(s, `/\`) {
		return true
	}
	if _, err := os.Stat(s); err == nil {
		return true
	}
	return false
}

// interactiveApproval prompts the user at each checkpoint.
func interactiveApproval(step plan.Step, output string) (bool, string, error) {
	fmt.Fprintf(os.Stderr, "\n%s── Checkpoint: %s%s\n", colorCyan, step.ID, colorReset)
	fmt.Fprintf(os.Stderr, "   Agent:  %s\n", step.Agent)
	fmt.Fprintf(os.Stderr, "   Action: %s\n", step.Action)
	if output != "" {
		fmt.Fprintf(os.Stderr, "   Output: %s\n", truncate(output, 200))
	}
	fmt.Fprintf(os.Stderr, "\n   Approve? [y/n/skip]: ")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, "", fmt.Errorf("reading input: %w", err)
	}

	answer := strings.TrimSpace(strings.ToLower(line))
	switch answer {
	case "y", "yes":
		return true, "", nil
	case "skip", "s":
		return true, "skipped", nil
	default:
		fmt.Fprintf(os.Stderr, "%s✗ Step rejected by user%s\n", colorRed, colorReset)
		return false, "rejected by user", nil
	}
}

func printResult(result *hermes.ExecResult, elapsed time.Duration) {
	fmt.Fprintf(os.Stderr, "\n%s── Run Complete ──%s\n", colorBold, colorReset)
	fmt.Fprintf(os.Stderr, "   Run ID:  %s\n", result.RunID)
	fmt.Fprintf(os.Stderr, "   Status:  %s\n", colorStatus(result.Status))
	fmt.Fprintf(os.Stderr, "   Elapsed: %s\n", elapsed.Round(time.Millisecond))

	for _, s := range result.Steps {
		fmt.Fprintf(os.Stderr, "   %s %-20s %s (%s)\n",
			statusIcon(s.Status), s.StepID, colorStatus(s.Status), s.Elapsed.Round(time.Millisecond))
	}
}

func statusIcon(status string) string {
	switch status {
	case "done", "completed":
		return colorGreen + "✓" + colorReset
	case "failed":
		return colorRed + "✗" + colorReset
	case "running", "in_progress":
		return colorYellow + "●" + colorReset
	case "skipped":
		return "○"
	default:
		return "·"
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

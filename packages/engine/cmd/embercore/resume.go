package main

import (
	"fmt"
	"os"
	"time"

	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/spf13/cobra"
)

func newResumeCmd() *cobra.Command {
	var (
		flagAutoApprove bool
		flagModel       string
		flagProvider    string
	)

	cmd := &cobra.Command{
		Use:   "resume <run-id>",
		Short: "Resume a paused run from its last checkpoint",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			log := initLogger(flagVerbose)
			runID := args[0]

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

			herm := hermes.New(p, h, log)

			if !flagAutoApprove {
				herm = herm.WithCheckpointHandler(interactiveApproval)
			}

			log.Debug("resuming run", "run_id", runID)
			fmt.Fprintf(os.Stderr, "%s▶ Resuming run:%s %s\n", colorBold, colorReset, runID)

			start := time.Now()
			result, err := herm.ResumePlan(ctx, runID)
			elapsed := time.Since(start)

			if err != nil {
				if ctx.Err() != nil {
					fmt.Fprintf(os.Stderr, "\n%sCancelled by user%s\n", colorYellow, colorReset)
					os.Exit(2)
				}
				return fmt.Errorf("resuming run: %w", err)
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

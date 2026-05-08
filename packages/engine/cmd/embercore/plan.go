package main

import (
	"fmt"
	"os"

	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/spf13/cobra"
)

func newPlanCmd() *cobra.Command {
	var (
		flagModel    string
		flagProvider string
		flagOutput   string
		flagNoSave   bool
	)

	cmd := &cobra.Command{
		Use:   `plan "<brief>"`,
		Short: "Generate a marketing plan from a brief",
		Long:  "Takes a product/campaign brief and uses Athena to generate a structured YAML plan.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			log := initLogger(flagVerbose)
			brief := args[0]

			// Override provider env if flag set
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

			var h *hestia.Hestia
			if !flagNoSave {
				h, err = hestia.New(getDBPath())
				if err != nil {
					return fmt.Errorf("initializing storage: %w", err)
				}
			}

			log.Debug("generating plan", "brief", brief, "provider", p.Name())

			a := athena.New(p, h)
			spec, err := a.GeneratePlan(ctx, brief, athena.PlanOpts{
				Persist: !flagNoSave,
			})
			if err != nil {
				return fmt.Errorf("generating plan: %w", err)
			}

			yamlBytes, err := athena.ToYAML(spec)
			if err != nil {
				return fmt.Errorf("serializing plan: %w", err)
			}

			// Save to hestia if persistence enabled
			if !flagNoSave && h != nil {
				planID, err := h.SavePlan(ctx, spec.Name, string(yamlBytes), brief)
				if err != nil {
					return fmt.Errorf("saving plan: %w", err)
				}
				fmt.Fprintf(os.Stderr, "%sPlan saved:%s %s\n", colorGreen, colorReset, planID)
			}

			// Output
			if flagOutput != "" {
				if err := os.WriteFile(flagOutput, yamlBytes, 0o644); err != nil {
					return fmt.Errorf("writing output file: %w", err)
				}
				fmt.Fprintf(os.Stderr, "Plan written to %s\n", flagOutput)
			} else {
				fmt.Print(string(yamlBytes))
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&flagModel, "model", "", "LLM model to use")
	cmd.Flags().StringVar(&flagProvider, "provider", "", "AI provider (anthropic|openai)")
	cmd.Flags().StringVarP(&flagOutput, "output", "o", "", "write YAML plan to file instead of stdout")
	cmd.Flags().BoolVar(&flagNoSave, "no-save", false, "skip persisting the plan to the database")

	return cmd
}

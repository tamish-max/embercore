package main

import (
	"context"
	"fmt"
	"os"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/store"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [plan-id]",
		Short: "Show plan status and details",
		Long:  "Without arguments, lists all plans. With a plan ID, shows detailed plan info and progress.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			h, err := hestia.New(getDBPath())
			if err != nil {
				return fmt.Errorf("initializing storage: %w", err)
			}

			if len(args) == 0 {
				return listAllPlans(ctx, h)
			}

			return showPlanDetail(ctx, h, args[0])
		},
	}

	return cmd
}

func listAllPlans(ctx context.Context, h *hestia.Hestia) error {
	plans, err := h.ListPlans(ctx, store.ListOpts{Limit: 50})
	if err != nil {
		return fmt.Errorf("listing plans: %w", err)
	}

	if len(plans) == 0 {
		fmt.Println("No plans found. Create one with: embercore plan \"<brief>\"")
		return nil
	}

	fmt.Fprintf(os.Stderr, "%s%-38s %-30s %-12s %s%s\n", colorBold, "ID", "NAME", "STATUS", "CREATED", colorReset)
	for _, p := range plans {
		fmt.Fprintf(os.Stdout, "%-38s %-30s %-12s %s\n",
			p.ID,
			truncate(p.Name, 28),
			colorStatus(p.Status),
			p.CreatedAt.Format("2006-01-02 15:04"),
		)
	}

	return nil
}

func showPlanDetail(ctx context.Context, h *hestia.Hestia, planID string) error {
	storedPlan, err := h.GetPlan(ctx, planID)
	if err != nil {
		return fmt.Errorf("loading plan: %w", err)
	}

	fmt.Fprintf(os.Stdout, "%sPlan: %s%s\n", colorBold, storedPlan.Name, colorReset)
	fmt.Fprintf(os.Stdout, "  ID:          %s\n", storedPlan.ID)
	fmt.Fprintf(os.Stdout, "  Status:      %s\n", colorStatus(storedPlan.Status))
	fmt.Fprintf(os.Stdout, "  Created:     %s\n", storedPlan.CreatedAt.Format("2006-01-02 15:04:05"))
	if storedPlan.Description != "" {
		fmt.Fprintf(os.Stdout, "  Description: %s\n", storedPlan.Description)
	}
	if storedPlan.SourceBrief != "" {
		fmt.Fprintf(os.Stdout, "  Brief:       %s\n", truncate(storedPlan.SourceBrief, 120))
	}

	// Show latest run if available
	run, err := h.GetLatestRun(ctx, storedPlan.ID)
	if err == nil && run != nil {
		fmt.Fprintf(os.Stdout, "\n%sLatest Run:%s\n", colorBold, colorReset)
		fmt.Fprintf(os.Stdout, "  Run ID:  %s\n", run.ID)
		fmt.Fprintf(os.Stdout, "  Status:  %s\n", colorStatus(run.Status))
		if run.CurrentStep != "" {
			fmt.Fprintf(os.Stdout, "  Step:    %s\n", run.CurrentStep)
		}
	}

	// Show checkpoints
	checkpoints, err := h.ListCheckpointsByPlan(ctx, storedPlan.ID)
	if err == nil && len(checkpoints) > 0 {
		fmt.Fprintf(os.Stdout, "\n%sCheckpoints:%s\n", colorBold, colorReset)
		for _, cp := range checkpoints {
			fmt.Fprintf(os.Stdout, "  %s %-20s %-10s %s\n",
				statusIcon(cp.Status), cp.StepID, colorStatus(cp.Status), cp.Agent)
		}
	}

	return nil
}

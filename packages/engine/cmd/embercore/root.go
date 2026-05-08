package main

import (
	"github.com/spf13/cobra"
)

// persistent flags shared across commands
var (
	flagDBPath  string
	flagVerbose bool
)

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "embercore",
		Short: "Embercore — AI marketing agent toolkit",
		Long:  "Embercore is an open-source AI marketing agent toolkit.\nGenerate, execute, and manage marketing plans with AI agents.",
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&flagDBPath, "db", "", "path to SQLite database (default: ~/.embercore/data.db)")
	root.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "enable debug logging")
	root.Version = Version

	root.AddCommand(
		newPlanCmd(),
		newRunCmd(),
		newResumeCmd(),
		newStatusCmd(),
	)

	return root
}

func getDBPath() string {
	if flagDBPath != "" {
		return flagDBPath
	}
	return defaultDBPath()
}

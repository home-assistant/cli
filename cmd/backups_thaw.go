package cmd

import (
	"log/slog"

	helper "github.com/home-assistant/cli/client"
	"github.com/spf13/cobra"
)

var backupsThawCmd = &cobra.Command{
	Use:     "thaw",
	Aliases: []string{"th"},
	Short:   "Thaw supervisor after an external backup",
	Long: `
End a freeze initiated by the freeze command after an external backup or snapshot
has completed.`,
	Example: `
  ha backups thaw`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("backups thaw", "args", args)

		section := "backups"
		command := "thaw"

		// Thawing waits for apps stopped for the backup to start again,
		// which can take a while.
		ProgressSpinner.Start()
		resp, err := helper.GenericJSONPostTimeout(section, command, nil, helper.ContainerOperationTimeout)
		ProgressSpinner.Stop()
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	backupsCmd.AddCommand(backupsThawCmd)
}

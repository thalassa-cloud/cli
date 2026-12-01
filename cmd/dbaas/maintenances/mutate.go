package maintenances

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/client-go/dbaas"
)

func newMaintenanceMutateCmd(
	use, short, long, confirmFmt, failureMsg, extraHeader string,
	extraValue func(*dbaas.DbClusterScheduledMaintenance) string,
	action maintenanceActionFunc,
) (*cobra.Command, *bool, *bool) {
	force := false
	noHeader := false
	cmd := &cobra.Command{
		Use:               use,
		Short:             short,
		Long:              long,
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completion.CompleteDbClusterID,
		RunE: func(cmd *cobra.Command, args []string) error {
			maintenanceIdentity := args[1]
			return runMaintenanceAction(
				cmd.Context(),
				args[0],
				maintenanceIdentity,
				fmt.Sprintf(confirmFmt, maintenanceIdentity),
				failureMsg,
				force,
				noHeader,
				extraHeader,
				extraValue,
				action,
			)
		},
	}
	return cmd, &force, &noHeader
}

func init() {
	postponeCmd, postponeForce, postponeNoHeader := newMaintenanceMutateCmd(
		"postpone <cluster> <maintenance>",
		"Postpone a scheduled maintenance",
		"Postpone a scheduled maintenance to the next maintenance window",
		"Are you sure you want to postpone maintenance %s to the next window?\n",
		"failed to postpone maintenance",
		"Postponed",
		func(m *dbaas.DbClusterScheduledMaintenance) string {
			return formatOptionalTime(m.PostponedAt)
		},
		func(ctx context.Context, client *dbaas.Client, clusterIdentity, maintenanceIdentity string) (*dbaas.DbClusterScheduledMaintenance, error) {
			return client.PostponeScheduledMaintenance(ctx, clusterIdentity, maintenanceIdentity)
		},
	)
	MaintenancesCmd.AddCommand(postponeCmd)
	postponeCmd.Flags().BoolVar(postponeForce, "force", false, "Skip the confirmation prompt")
	postponeCmd.Flags().BoolVar(postponeNoHeader, NoHeaderKey, false, "Do not print the header")

	startCmd, startForce, startNoHeader := newMaintenanceMutateCmd(
		"start <cluster> <maintenance>",
		"Start a scheduled maintenance immediately",
		"Start a scheduled maintenance for a DBaaS cluster immediately",
		"Are you sure you want to start maintenance %s immediately?\n",
		"failed to start maintenance",
		"Started",
		func(m *dbaas.DbClusterScheduledMaintenance) string {
			return formatOptionalTime(m.StartedAt)
		},
		func(ctx context.Context, client *dbaas.Client, clusterIdentity, maintenanceIdentity string) (*dbaas.DbClusterScheduledMaintenance, error) {
			return client.StartScheduledMaintenance(ctx, clusterIdentity, maintenanceIdentity)
		},
	)
	MaintenancesCmd.AddCommand(startCmd)
	startCmd.Flags().BoolVar(startForce, "force", false, "Skip the confirmation prompt")
	startCmd.Flags().BoolVar(startNoHeader, NoHeaderKey, false, "Do not print the header")
}

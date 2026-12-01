package maintenances

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	listNoHeader      bool
	listShowExactTime bool
)

var listCmd = &cobra.Command{
	Use:               "list <cluster>",
	Short:             "List scheduled maintenances for a cluster",
	Long:              "List scheduled maintenances for a DBaaS cluster",
	Aliases:           []string{"ls"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		maintenances, err := client.DBaaS().ListScheduledMaintenances(cmd.Context(), clusterIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to list maintenances: %w", err)
		}

		if len(maintenances) == 0 {
			fmt.Println("No scheduled maintenances found")
			return nil
		}

		body := make([][]string, 0, len(maintenances))
		for _, maintenance := range maintenances {
			currentVersion := "-"
			if maintenance.CurrentVersion != nil {
				currentVersion = maintenance.CurrentVersion.EngineVersion
				if currentVersion == "" {
					currentVersion = maintenance.CurrentVersion.Identity
				}
			}
			targetVersion := "-"
			if maintenance.TargetVersion != nil {
				targetVersion = maintenance.TargetVersion.EngineVersion
				if targetVersion == "" {
					targetVersion = maintenance.TargetVersion.Identity
				}
			}

			body = append(body, []string{
				maintenance.Identity,
				string(maintenance.Type),
				string(maintenance.Status),
				currentVersion,
				targetVersion,
				formattime.FormatTime(maintenance.ScheduledAt.Local(), listShowExactTime),
				formattime.FormatTime(maintenance.CreatedAt.Local(), listShowExactTime),
			})
		}

		if listNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Type", "Status", "Current Version", "Target Version", "Scheduled", "Created"}, body)
		}

		return nil
	},
}

func init() {
	MaintenancesCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&listNoHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&listShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

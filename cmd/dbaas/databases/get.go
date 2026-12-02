package databases

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	dbaasutil "github.com/thalassa-cloud/cli/internal/dbaas"
	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	getNoHeader      bool
	getShowExactTime bool
)

var getCmd = &cobra.Command{
	Use:               "get <cluster> <database>",
	Short:             "Get a PostgreSQL database",
	Long:              "Show details for a PostgreSQL database in a DBaaS cluster",
	Aliases:           []string{"view", "show"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		databaseIdentity := args[1]

		database, err := client.DBaaS().GetPgDatabase(cmd.Context(), clusterIdentity, databaseIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database not found: %s", databaseIdentity)
			}
			return fmt.Errorf("failed to get database: %w", err)
		}

		body := [][]string{
			{"ID", database.Identity},
			{"Name", database.Name},
			{"Owner", database.Owner},
			{"Connection Limit", fmt.Sprintf("%d", database.ConnectionLimit)},
			{"Auto Update Extensions", string(database.AutoUpdateExtensions)},
			{"Status", dbaasutil.FormatStatus(database.Status)},
		}

		if database.Extensions != nil && len(database.Extensions.Extensions) > 0 {
			exts := make([]string, 0, len(database.Extensions.Extensions))
			for _, ext := range database.Extensions.Extensions {
				if ext.Version != "" {
					exts = append(exts, fmt.Sprintf("%s:%s", ext.Name, ext.Version))
				} else {
					exts = append(exts, ext.Name)
				}
			}
			body = append(body, []string{"Extensions", strings.Join(exts, ", ")})
		}

		if len(database.ExtensionStatus) > 0 {
			statuses := make([]string, 0, len(database.ExtensionStatus))
			for _, status := range database.ExtensionStatus {
				entry := status.Name
				if status.InstalledVersion != "" {
					entry = fmt.Sprintf("%s=%s", status.Name, status.InstalledVersion)
				}
				if status.UpgradeAvailable {
					entry += " (upgrade available)"
				}
				statuses = append(statuses, entry)
			}
			body = append(body, []string{"Extension Status", strings.Join(statuses, ", ")})
		}

		if database.DeleteScheduledAt != nil {
			body = append(body, []string{"Delete Scheduled At", formattime.FormatTime(database.DeleteScheduledAt.Local(), getShowExactTime)})
		}

		if getNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"Field", "Value"}, body)
		}

		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(getCmd)

	getCmd.Flags().BoolVar(&getNoHeader, NoHeaderKey, false, "Do not print the header")
	getCmd.Flags().BoolVar(&getShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

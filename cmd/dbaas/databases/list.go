package databases

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var listNoHeader bool

var listCmd = &cobra.Command{
	Use:               "list <cluster>",
	Short:             "List PostgreSQL databases in a cluster",
	Long:              "List PostgreSQL databases for a DBaaS cluster",
	Aliases:           []string{"ls"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		databases, err := client.DBaaS().ListPgDatabases(cmd.Context(), clusterIdentity, &dbaas.ListPgDatabasesRequest{})
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to list databases: %w", err)
		}

		if len(databases) == 0 {
			fmt.Println("No databases found")
			return nil
		}

		body := make([][]string, 0, len(databases))
		for _, database := range databases {
			status := database.Status
			if database.DeleteScheduledAt != nil {
				status = fmt.Sprintf("%s (deletion scheduled)", status)
			}

			body = append(body, []string{
				database.Identity,
				database.Name,
				database.Owner,
				fmt.Sprintf("%d", database.ConnectionLimit),
				string(database.AutoUpdateExtensions),
				formatExtensionList(database.Extensions),
				status,
			})
		}

		if listNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Owner", "Connection Limit", "Auto Update Extensions", "Extensions", "Status"}, body)
		}

		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVar(&listNoHeader, NoHeaderKey, false, "Do not print the header")
}

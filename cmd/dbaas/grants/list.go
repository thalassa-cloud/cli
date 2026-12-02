package grants

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	dbaasutil "github.com/thalassa-cloud/cli/internal/dbaas"
	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	listNoHeader      bool
	listShowExactTime bool
)

var listCmd = &cobra.Command{
	Use:               "list <cluster>",
	Short:             "List PostgreSQL grants in a cluster",
	Long:              "List PostgreSQL grants for a DBaaS cluster",
	Aliases:           []string{"ls"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		grants, err := client.DBaaS().ListDbGrants(cmd.Context(), clusterIdentity, &dbaas.ListDbGrantsRequest{})
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to list grants: %w", err)
		}

		if len(grants) == 0 {
			fmt.Println("No grants found")
			return nil
		}

		body := make([][]string, 0, len(grants))
		for _, grant := range grants {
			databaseName := "-"
			if grant.Database != nil {
				databaseName = grant.Database.Name
			}
			roleName := "-"
			if grant.Role != nil {
				roleName = grant.Role.Name
			}

			body = append(body, []string{
				grant.Identity,
				grant.Name,
				roleName,
				databaseName,
				dbaasutil.FormatBoolYesNo(grant.Read),
				dbaasutil.FormatBoolYesNo(grant.Write),
				string(grant.Status),
				formattime.FormatTime(grant.CreatedAt.Local(), listShowExactTime),
			})
		}

		if listNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Role", "Database", "Read", "Write", "Status", "Created"}, body)
		}

		return nil
	},
}

func init() {
	GrantsCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&listNoHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&listShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

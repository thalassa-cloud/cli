package roles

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
	Short:             "List PostgreSQL roles in a cluster",
	Long:              "List PostgreSQL roles for a DBaaS cluster",
	Aliases:           []string{"ls"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		roles, err := client.DBaaS().ListPgRoles(cmd.Context(), clusterIdentity, &dbaas.ListPgRolesRequest{})
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to list roles: %w", err)
		}

		if len(roles) == 0 {
			fmt.Println("No roles found")
			return nil
		}

		body := make([][]string, 0, len(roles))
		for _, role := range roles {
			status := string(role.Status)
			if role.DeleteScheduledAt != nil {
				status = fmt.Sprintf("%s (deletion scheduled)", status)
			}

			validUntil := "-"
			if role.ValidUntil != nil {
				validUntil = formattime.FormatTime(role.ValidUntil.Local(), listShowExactTime)
			}

			body = append(body, []string{
				role.Identity,
				role.Name,
				dbaasutil.FormatBoolYesNo(role.Login),
				dbaasutil.FormatBoolYesNo(role.CreateDb),
				dbaasutil.FormatBoolYesNo(role.CreateRole),
				fmt.Sprintf("%d", role.ConnectionLimit),
				validUntil,
				status,
			})
		}

		if listNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Login", "Create DB", "Create Role", "Connection Limit", "Valid Until", "Status"}, body)
		}

		return nil
	},
}

func init() {
	RolesCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&listNoHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&listShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

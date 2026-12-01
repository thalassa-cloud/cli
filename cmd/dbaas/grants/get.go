package grants

import (
	"fmt"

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
	Use:               "get <cluster> <grant>",
	Short:             "Get a PostgreSQL grant",
	Long:              "Show details for a PostgreSQL grant in a DBaaS cluster",
	Aliases:           []string{"view", "show"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		grantIdentity := args[1]

		grant, err := client.DBaaS().GetPgGrant(cmd.Context(), clusterIdentity, grantIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("grant not found: %s", grantIdentity)
			}
			return fmt.Errorf("failed to get grant: %w", err)
		}

		databaseName := "-"
		if grant.Database != nil {
			databaseName = grant.Database.Name
		}
		roleName := "-"
		if grant.Role != nil {
			roleName = grant.Role.Name
		}

		body := [][]string{
			{"ID", grant.Identity},
			{"Name", grant.Name},
			{"Role", roleName},
			{"Database", databaseName},
			{"Read", dbaasutil.FormatBoolYesNo(grant.Read)},
			{"Write", dbaasutil.FormatBoolYesNo(grant.Write)},
			{"Status", dbaasutil.FormatStatus(string(grant.Status))},
			{"Created", formattime.FormatTime(grant.CreatedAt.Local(), getShowExactTime)},
		}
		if grant.StatusMessage != "" {
			body = append(body, []string{"Status Message", grant.StatusMessage})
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
	GrantsCmd.AddCommand(getCmd)

	getCmd.Flags().BoolVar(&getNoHeader, NoHeaderKey, false, "Do not print the header")
	getCmd.Flags().BoolVar(&getShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

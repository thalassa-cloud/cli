package roles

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
	Use:               "get <cluster> <role>",
	Short:             "Get a PostgreSQL role",
	Long:              "Show details for a PostgreSQL role in a DBaaS cluster",
	Aliases:           []string{"view", "show"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		roleIdentity := args[1]

		role, err := client.DBaaS().GetPgRole(cmd.Context(), clusterIdentity, roleIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("role not found: %s", roleIdentity)
			}
			return fmt.Errorf("failed to get role: %w", err)
		}

		body := [][]string{
			{"ID", role.Identity},
			{"Name", role.Name},
			{"Login", dbaasutil.FormatBoolYesNo(role.Login)},
			{"Create DB", dbaasutil.FormatBoolYesNo(role.CreateDb)},
			{"Create Role", dbaasutil.FormatBoolYesNo(role.CreateRole)},
			{"Connection Limit", fmt.Sprintf("%d", role.ConnectionLimit)},
			{"Status", dbaasutil.FormatStatus(string(role.Status))},
		}

		if role.StatusMessage != "" {
			body = append(body, []string{"Status Message", role.StatusMessage})
		}
		if role.ValidUntil != nil {
			body = append(body, []string{"Valid Until", formattime.FormatTime(role.ValidUntil.Local(), getShowExactTime)})
		}
		if role.DeleteScheduledAt != nil {
			body = append(body, []string{"Delete Scheduled At", formattime.FormatTime(role.DeleteScheduledAt.Local(), getShowExactTime)})
		}
		body = append(body, []string{"Created", formattime.FormatTime(role.CreatedAt.Local(), getShowExactTime)})

		if getNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"Field", "Value"}, body)
		}

		return nil
	},
}

func init() {
	RolesCmd.AddCommand(getCmd)

	getCmd.Flags().BoolVar(&getNoHeader, NoHeaderKey, false, "Do not print the header")
	getCmd.Flags().BoolVar(&getShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

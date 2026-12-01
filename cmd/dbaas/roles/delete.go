package roles

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var deleteForce bool

var deleteCmd = &cobra.Command{
	Use:               "delete <cluster> <role>",
	Short:             "Delete a PostgreSQL role",
	Long:              "Delete a PostgreSQL role from a DBaaS cluster",
	Aliases:           []string{"d", "rm", "del", "remove"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		roleIdentity := args[1]

		roleName := roleIdentity
		if !deleteForce {
			role, err := client.DBaaS().GetPgRole(cmd.Context(), clusterIdentity, roleIdentity)
			if err != nil {
				if tcclient.IsNotFound(err) {
					return fmt.Errorf("role not found: %s", roleIdentity)
				}
				return fmt.Errorf("failed to get role: %w", err)
			}
			roleName = role.Name
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Are you sure you want to delete role %s (%s)?\n", roleName, roleIdentity)
		proceed, err := shared.PromptDestructiveUnlessForce(deleteForce, summary.String())
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		err = client.DBaaS().DeletePgRole(cmd.Context(), clusterIdentity, roleIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("role not found: %s", roleIdentity)
			}
			return fmt.Errorf("failed to delete role: %w", err)
		}

		fmt.Printf("Role %s deleted successfully\n", roleIdentity)
		return nil
	},
}

func init() {
	RolesCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip the confirmation prompt")
}

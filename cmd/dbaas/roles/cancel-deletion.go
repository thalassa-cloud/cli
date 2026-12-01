package roles

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var cancelDeletionCmd = &cobra.Command{
	Use:               "cancel-deletion <cluster> <role>",
	Short:             "Cancel scheduled deletion of a PostgreSQL role",
	Long:              "Cancel the scheduled deletion of a PostgreSQL role in a DBaaS cluster",
	Aliases:           []string{"cancel-delete", "cancel", "undelete"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		roleIdentity := args[1]

		err = client.DBaaS().CancelDeletePgRole(cmd.Context(), clusterIdentity, roleIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("role not found: %s", roleIdentity)
			}
			return fmt.Errorf("failed to cancel role deletion: %w", err)
		}

		fmt.Printf("Role deletion cancelled for %s\n", roleIdentity)
		return nil
	},
}

func init() {
	RolesCmd.AddCommand(cancelDeletionCmd)
}

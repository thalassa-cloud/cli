package databases

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var cancelDeletionCmd = &cobra.Command{
	Use:               "cancel-deletion <cluster> <database>",
	Short:             "Cancel scheduled deletion of a PostgreSQL database",
	Long:              "Cancel the scheduled deletion of a PostgreSQL database in a DBaaS cluster",
	Aliases:           []string{"cancel-delete", "cancel", "undelete"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		databaseIdentity := args[1]

		err = client.DBaaS().CancelDeletePgDatabase(cmd.Context(), clusterIdentity, databaseIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database not found: %s", databaseIdentity)
			}
			return fmt.Errorf("failed to cancel database deletion: %w", err)
		}

		fmt.Printf("Database deletion cancelled for %s\n", databaseIdentity)
		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(cancelDeletionCmd)
}

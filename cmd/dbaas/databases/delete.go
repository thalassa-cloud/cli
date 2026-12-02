package databases

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	deleteForce     bool
	deleteImmediate bool
)

var deleteCmd = &cobra.Command{
	Use:               "delete <cluster> <database>",
	Short:             "Delete a PostgreSQL database",
	Long:              "Delete a PostgreSQL database from a DBaaS cluster",
	Aliases:           []string{"d", "rm", "del", "remove"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		databaseIdentity := args[1]

		databaseName := databaseIdentity
		if !deleteForce {
			database, err := client.DBaaS().GetPgDatabase(cmd.Context(), clusterIdentity, databaseIdentity)
			if err != nil {
				if tcclient.IsNotFound(err) {
					return fmt.Errorf("database not found: %s", databaseIdentity)
				}
				return fmt.Errorf("failed to get database: %w", err)
			}
			databaseName = database.Name
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Are you sure you want to delete database %s (%s)?\n", databaseName, databaseIdentity)
		if deleteImmediate {
			fmt.Fprintf(&summary, "The database will be deleted immediately.\n")
		}
		proceed, err := shared.PromptDestructiveUnlessForce(deleteForce, summary.String())
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		err = client.DBaaS().DeletePgDatabase(cmd.Context(), clusterIdentity, databaseIdentity, deleteImmediate)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database not found: %s", databaseIdentity)
			}
			return fmt.Errorf("failed to delete database: %w", err)
		}

		fmt.Printf("Database %s deleted successfully\n", databaseIdentity)
		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip the confirmation prompt")
	deleteCmd.Flags().BoolVar(&deleteImmediate, "immediate", false, "Delete the database immediately instead of after the soft-delete period")
}

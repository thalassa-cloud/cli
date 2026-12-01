package grants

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
	Use:               "delete <cluster> <grant>",
	Short:             "Delete a PostgreSQL grant",
	Long:              "Delete a PostgreSQL grant from a DBaaS cluster",
	Aliases:           []string{"d", "rm", "del", "remove"},
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		grantIdentity := args[1]

		grantName := grantIdentity
		if !deleteForce {
			grant, err := client.DBaaS().GetPgGrant(cmd.Context(), clusterIdentity, grantIdentity)
			if err != nil {
				if tcclient.IsNotFound(err) {
					return fmt.Errorf("grant not found: %s", grantIdentity)
				}
				return fmt.Errorf("failed to get grant: %w", err)
			}
			grantName = grant.Name
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Are you sure you want to delete grant %s (%s)?\n", grantName, grantIdentity)
		proceed, err := shared.PromptDestructiveUnlessForce(deleteForce, summary.String())
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		err = client.DBaaS().DeletePgGrant(cmd.Context(), clusterIdentity, grantIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("grant not found: %s", grantIdentity)
			}
			return fmt.Errorf("failed to delete grant: %w", err)
		}

		fmt.Printf("Grant %s deleted successfully\n", grantIdentity)
		return nil
	},
}

func init() {
	GrantsCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip the confirmation prompt")
}

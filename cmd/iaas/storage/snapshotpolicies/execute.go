package snapshotpolicies

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

var executeCmd = &cobra.Command{
	Use:               "execute POLICY",
	Short:             "Execute a snapshot policy now",
	Long:              "Trigger an immediate execution of a snapshot policy.",
	Example:           "tcloud storage snapshot-policies execute sp-123",
	Aliases:           []string{"run", "trigger"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteSnapshotPolicyID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		identity := args[0]
		if err := client.IaaS().ExecuteSnapshotPolicy(cmd.Context(), identity); err != nil {
			return fmt.Errorf("failed to execute snapshot policy: %w", err)
		}

		fmt.Printf("Snapshot policy %s execution requested\n", identity)
		return nil
	},
}

func init() {
	SnapshotPoliciesCmd.AddCommand(executeCmd)
}

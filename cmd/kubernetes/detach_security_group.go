package kubernetes

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/kuberesolve"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

var detachSecurityGroupCmd = &cobra.Command{
	Use:   "detach-security-group CLUSTER SECURITY_GROUP",
	Short: "Detach a security group from a Kubernetes cluster control plane",
	Long: `Detach a security group from the control plane VPC-internal endpoint of a Kubernetes cluster.

This operation is idempotent when the security group is not attached.

Examples:
  tcloud kubernetes detach-security-group my-cluster sg-123`,
	Args: cobra.ExactArgs(2),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return completion.CompleteKubernetesCluster(cmd, args, toComplete)
		}
		if len(args) == 1 {
			return completion.CompleteSecurityGroupID(cmd, args, toComplete)
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		cluster, err := kuberesolve.ResolveKubernetesClusterRef(cmd.Context(), client.Kubernetes(), args[0])
		if err != nil {
			return err
		}

		securityGroupIdentity := args[1]
		updated, err := client.Kubernetes().DetachSecurityGroupFromKubernetesCluster(cmd.Context(), cluster.Identity, securityGroupIdentity)
		if err != nil {
			return fmt.Errorf("failed to detach security group: %w", err)
		}

		fmt.Printf("Security group %s detached from cluster %s\n", securityGroupIdentity, updated.Name)
		return nil
	},
}

func init() {
	KubernetesCmd.AddCommand(detachSecurityGroupCmd)
}

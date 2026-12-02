package kubernetes

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/kuberesolve"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/kubernetes"
)

var attachSecurityGroupID string

var attachSecurityGroupCmd = &cobra.Command{
	Use:   "attach-security-group CLUSTER",
	Short: "Attach a security group to a Kubernetes cluster control plane",
	Long: `Attach a security group to the control plane VPC-internal endpoint of a Kubernetes cluster.

This operation is idempotent when the security group is already attached.

Examples:
  tcloud kubernetes attach-security-group my-cluster --security-group sg-123`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteKubernetesCluster,
	RunE: func(cmd *cobra.Command, args []string) error {
		if attachSecurityGroupID == "" {
			return fmt.Errorf("--security-group is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		cluster, err := kuberesolve.ResolveKubernetesClusterRef(cmd.Context(), client.Kubernetes(), args[0])
		if err != nil {
			return err
		}

		updated, err := client.Kubernetes().AttachSecurityGroupToKubernetesCluster(cmd.Context(), cluster.Identity, kubernetes.AttachSecurityGroupToKubernetesClusterRequest{
			SecurityGroupIdentity: attachSecurityGroupID,
		})
		if err != nil {
			return fmt.Errorf("failed to attach security group: %w", err)
		}

		fmt.Printf("Security group %s attached to cluster %s\n", attachSecurityGroupID, updated.Name)
		return nil
	},
}

func init() {
	KubernetesCmd.AddCommand(attachSecurityGroupCmd)

	attachSecurityGroupCmd.Flags().StringVar(&attachSecurityGroupID, "security-group", "", "Security group identity to attach")
	_ = attachSecurityGroupCmd.MarkFlagRequired("security-group")
	_ = attachSecurityGroupCmd.RegisterFlagCompletionFunc("security-group", completion.CompleteSecurityGroupID)
}

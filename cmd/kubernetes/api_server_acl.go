package kubernetes

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/kuberesolve"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/kubernetes"
)

var apiServerACLAllowedCIDRs []string

var apiServerACLCmd = &cobra.Command{
	Use:   "api-server-acl CLUSTER",
	Short: "Update the public API server ACL for a Kubernetes cluster",
	Long: `Update the CIDRs allowed to access the public API server endpoint.

Pass an empty --allowed-cidrs value to clear the ACL.

Examples:
  # Allow specific CIDRs
  tcloud kubernetes api-server-acl my-cluster --allowed-cidrs 203.0.113.0/24 --allowed-cidrs 198.51.100.10/32

  # Clear the ACL
  tcloud kubernetes api-server-acl my-cluster --allowed-cidrs=`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteKubernetesCluster,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("allowed-cidrs") {
			return fmt.Errorf("--allowed-cidrs is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		cluster, err := kuberesolve.ResolveKubernetesClusterRef(cmd.Context(), client.Kubernetes(), args[0])
		if err != nil {
			return err
		}

		updated, err := client.Kubernetes().UpdateKubernetesClusterApiServerACL(cmd.Context(), cluster.Identity, kubernetes.UpdateKubernetesClusterApiServerACLRequest{
			AllowedCIDRs: apiServerACLAllowedCIDRs,
		})
		if err != nil {
			return fmt.Errorf("failed to update API server ACL: %w", err)
		}

		if len(apiServerACLAllowedCIDRs) == 0 {
			fmt.Printf("API server ACL cleared for cluster %s\n", updated.Name)
			return nil
		}

		fmt.Printf("API server ACL updated for cluster %s\n", updated.Name)
		return nil
	},
}

func init() {
	KubernetesCmd.AddCommand(apiServerACLCmd)

	apiServerACLCmd.Flags().StringSliceVar(&apiServerACLAllowedCIDRs, "allowed-cidrs", []string{}, "CIDRs allowed to access the public API server endpoint (empty clears the ACL)")
}

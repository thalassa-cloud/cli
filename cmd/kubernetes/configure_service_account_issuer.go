package kubernetes

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/kuberesolve"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

var configureServiceAccountIssuerCmd = &cobra.Command{
	Use:   "configure-service-account-issuer CLUSTER",
	Short: "Configure the service account issuer for a Kubernetes cluster",
	Long: `Configure the OIDC/JWKS service account issuer for a Kubernetes cluster.

This operation is idempotent when the issuer is already configured.

Examples:
  tcloud kubernetes configure-service-account-issuer my-cluster`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteKubernetesCluster,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		cluster, err := kuberesolve.ResolveKubernetesClusterRef(cmd.Context(), client.Kubernetes(), args[0])
		if err != nil {
			return err
		}

		if err := client.Kubernetes().ConfigureServiceAccountIssuer(cmd.Context(), cluster.Identity); err != nil {
			return fmt.Errorf("failed to configure service account issuer: %w", err)
		}

		fmt.Printf("Service account issuer configured for cluster %s\n", cluster.Name)
		return nil
	},
}

func init() {
	KubernetesCmd.AddCommand(configureServiceAccountIssuerCmd)
}

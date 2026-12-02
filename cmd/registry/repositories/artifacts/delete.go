package artifacts

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var deleteForce bool

var deleteCmd = &cobra.Command{
	Use:     "delete DIGEST [DIGEST...]",
	Short:   "Delete repository artifact(s)",
	Long:    "Delete one or more artifacts from a repository by digest.",
	Example: "tcloud registry repositories artifacts delete --namespace crns-123 --repository repo-456 sha256:abc --force",
	Aliases: []string{"d", "del", "remove", "rm"},
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if namespace == "" {
			return fmt.Errorf("--namespace is required")
		}
		if repository == "" {
			return fmt.Errorf("--repository is required")
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Delete %d artifact(s) from repository %s in namespace %s?\n", len(args), repository, namespace)
		proceed, err := shared.PromptDestructiveUnlessForce(deleteForce, summary.String())
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		for _, digest := range args {
			fmt.Printf("Deleting artifact: %s\n", digest)
			if err := client.ContainerRegistry().DeleteContainerRegistryArtifact(cmd.Context(), namespace, repository, digest); err != nil {
				if tcclient.IsNotFound(err) {
					fmt.Printf("Artifact %s not found\n", digest)
					continue
				}
				return fmt.Errorf("failed to delete artifact: %w", err)
			}
			fmt.Printf("Artifact %s deleted successfully\n", digest)
		}
		return nil
	},
}

func init() {
	ArtifactsCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().StringVar(&namespace, NamespaceFlag, "", "Namespace identity")
	deleteCmd.Flags().StringVar(&repository, RepositoryFlag, "", "Repository identity")
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip confirmation")

	_ = deleteCmd.MarkFlagRequired(NamespaceFlag)
	_ = deleteCmd.MarkFlagRequired(RepositoryFlag)
	_ = deleteCmd.RegisterFlagCompletionFunc(NamespaceFlag, completeNamespaceID)
	_ = deleteCmd.RegisterFlagCompletionFunc(RepositoryFlag, completeRepositoryID)
}

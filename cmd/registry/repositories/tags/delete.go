package tags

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
	Use:     "delete TAG [TAG...]",
	Short:   "Delete repository tag(s)",
	Long:    "Delete one or more tags from a repository.",
	Example: "tcloud registry repositories tags delete --namespace crns-123 --repository repo-456 latest --force",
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
		fmt.Fprintf(&summary, "Delete %d tag(s) from repository %s in namespace %s?\n", len(args), repository, namespace)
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

		for _, tag := range args {
			fmt.Printf("Deleting tag: %s\n", tag)
			if err := client.ContainerRegistry().DeleteContainerRegistryTag(cmd.Context(), namespace, repository, tag); err != nil {
				if tcclient.IsNotFound(err) {
					fmt.Printf("Tag %s not found\n", tag)
					continue
				}
				return fmt.Errorf("failed to delete tag: %w", err)
			}
			fmt.Printf("Tag %s deleted successfully\n", tag)
		}
		return nil
	},
}

func init() {
	TagsCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().StringVar(&namespace, NamespaceFlag, "", "Namespace identity")
	deleteCmd.Flags().StringVar(&repository, RepositoryFlag, "", "Repository identity")
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip confirmation")

	_ = deleteCmd.MarkFlagRequired(NamespaceFlag)
	_ = deleteCmd.MarkFlagRequired(RepositoryFlag)
	_ = deleteCmd.RegisterFlagCompletionFunc(NamespaceFlag, completeNamespaceID)
	_ = deleteCmd.RegisterFlagCompletionFunc(RepositoryFlag, completeRepositoryID)
}

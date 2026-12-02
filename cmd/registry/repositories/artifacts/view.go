package artifacts

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

var outputFormat string

var viewCmd = &cobra.Command{
	Use:     "view DIGEST",
	Short:   "View artifact details",
	Long:    "View details for a repository artifact by digest.",
	Example: "tcloud registry repositories artifacts view --namespace crns-123 --repository repo-456 sha256:abc",
	Aliases: []string{"show", "get", "describe"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if namespace == "" {
			return fmt.Errorf("--namespace is required")
		}
		if repository == "" {
			return fmt.Errorf("--repository is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		artifact, err := client.ContainerRegistry().GetContainerRegistryArtifact(cmd.Context(), namespace, repository, args[0])
		if err != nil {
			return fmt.Errorf("failed to get artifact: %w", err)
		}

		if outputFormat == "yaml" {
			yamlData, err := yaml.Marshal(artifact)
			if err != nil {
				return fmt.Errorf("failed to marshal to YAML: %w", err)
			}
			fmt.Print(string(yamlData))
			return nil
		}

		fmt.Printf("Artifact Details:\n")
		fmt.Printf("  Digest: %s\n", artifact.Digest)
		fmt.Printf("  Media Type: %s\n", artifact.MediaType)
		fmt.Printf("  Size: %s\n", formatArtifactSize(artifact.Size))
		if len(artifact.Tags) > 0 {
			fmt.Printf("  Tags: %s\n", strings.Join(artifact.Tags, ", "))
		} else {
			fmt.Printf("  Tags: -\n")
		}
		fmt.Printf("  Created: %s\n", formattime.FormatTime(artifact.CreatedAt.Local(), false))
		if artifact.LastPulledAt != nil && !artifact.LastPulledAt.IsZero() {
			fmt.Printf("  Last Pulled: %s\n", formattime.FormatTime(artifact.LastPulledAt.Local(), false))
		}
		return nil
	},
}

func init() {
	ArtifactsCmd.AddCommand(viewCmd)

	viewCmd.Flags().StringVar(&namespace, NamespaceFlag, "", "Namespace identity")
	viewCmd.Flags().StringVar(&repository, RepositoryFlag, "", "Repository identity")
	viewCmd.Flags().StringVarP(&outputFormat, "output", "o", "", "Output format (yaml)")

	_ = viewCmd.MarkFlagRequired(NamespaceFlag)
	_ = viewCmd.MarkFlagRequired(RepositoryFlag)
	_ = viewCmd.RegisterFlagCompletionFunc(NamespaceFlag, completeNamespaceID)
	_ = viewCmd.RegisterFlagCompletionFunc(RepositoryFlag, completeRepositoryID)
	_ = viewCmd.RegisterFlagCompletionFunc("output", completeOutputFormat)
}

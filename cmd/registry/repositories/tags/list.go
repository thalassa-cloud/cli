package tags

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/containerregistry"
)

var (
	noHeader      bool
	showExactTime bool
	listPage      int
	listLimit     int
	listTag       string
	listDigest    string
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List repository tags",
	Long:    "List tags for a container registry repository.",
	Example: "tcloud registry repositories tags list --namespace crns-123 --repository repo-456",
	Aliases: []string{"g", "get", "ls"},
	Args:    cobra.NoArgs,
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

		result, err := client.ContainerRegistry().ListContainerRegistryTags(cmd.Context(), namespace, repository, &containerregistry.ListContainerRegistryTagsRequest{
			Page:   listPage,
			Limit:  listLimit,
			Tag:    listTag,
			Digest: listDigest,
		})
		if err != nil {
			return fmt.Errorf("failed to list tags: %w", err)
		}

		if result == nil || len(result.Items) == 0 {
			fmt.Println("No tags found")
			return nil
		}

		body := make([][]string, 0, len(result.Items))
		for _, tag := range result.Items {
			digest := tag.Digest
			if digest == "" {
				digest = tag.Sha256
			}
			body = append(body, []string{
				tag.Tag,
				digest,
				fmt.Sprintf("%.2f MB", tag.SizeMb),
				formattime.FormatTime(tag.CreatedAt.Local(), showExactTime),
				formattime.FormatTime(tag.UpdatedAt.Local(), showExactTime),
			})
		}

		if noHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"Tag", "Digest", "Size", "Created", "Updated"}, body)
		}
		return nil
	},
}

func init() {
	TagsCmd.AddCommand(listCmd)

	listCmd.Flags().StringVar(&namespace, NamespaceFlag, "", "Namespace identity")
	listCmd.Flags().StringVar(&repository, RepositoryFlag, "", "Repository identity")
	listCmd.Flags().BoolVar(&noHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&showExactTime, "exact-time", false, "Show exact time instead of relative time")
	listCmd.Flags().IntVar(&listPage, "page", 0, "Page number")
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Items per page")
	listCmd.Flags().StringVar(&listTag, "tag", "", "Filter by tag")
	listCmd.Flags().StringVar(&listDigest, "digest", "", "Filter by digest")

	_ = listCmd.MarkFlagRequired(NamespaceFlag)
	_ = listCmd.MarkFlagRequired(RepositoryFlag)
	_ = listCmd.RegisterFlagCompletionFunc(NamespaceFlag, completeNamespaceID)
	_ = listCmd.RegisterFlagCompletionFunc(RepositoryFlag, completeRepositoryID)
}

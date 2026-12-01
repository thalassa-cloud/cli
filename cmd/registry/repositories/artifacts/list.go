package artifacts

import (
	"fmt"
	"strings"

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
	listDigest    string
	listMediaType string
	listTag       string
	listUntagged  bool
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List repository artifacts",
	Long:    "List artifacts for a container registry repository.",
	Example: "tcloud registry repositories artifacts list --namespace crns-123 --repository repo-456",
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

		req := &containerregistry.ListContainerRegistryArtifactsRequest{
			Page:      listPage,
			Limit:     listLimit,
			Digest:    listDigest,
			MediaType: listMediaType,
			Tag:       listTag,
		}
		if cmd.Flags().Changed("untagged") {
			untagged := listUntagged
			req.Untagged = &untagged
		}

		result, err := client.ContainerRegistry().ListContainerRegistryArtifacts(cmd.Context(), namespace, repository, req)
		if err != nil {
			return fmt.Errorf("failed to list artifacts: %w", err)
		}

		if result == nil || len(result.Items) == 0 {
			fmt.Println("No artifacts found")
			return nil
		}

		body := make([][]string, 0, len(result.Items))
		for _, artifact := range result.Items {
			tags := "-"
			if len(artifact.Tags) > 0 {
				tags = strings.Join(artifact.Tags, ",")
			}
			lastPulled := "-"
			if artifact.LastPulledAt != nil && !artifact.LastPulledAt.IsZero() {
				lastPulled = formattime.FormatTime(artifact.LastPulledAt.Local(), showExactTime)
			}
			body = append(body, []string{
				artifact.Digest,
				artifact.MediaType,
				formatArtifactSize(artifact.Size),
				tags,
				formattime.FormatTime(artifact.CreatedAt.Local(), showExactTime),
				lastPulled,
			})
		}

		if noHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"Digest", "Media Type", "Size", "Tags", "Created", "Last Pulled"}, body)
		}
		return nil
	},
}

func formatArtifactSize(size float64) string {
	if size <= 0 {
		return "-"
	}
	const unit = 1024.0
	if size < unit {
		return fmt.Sprintf("%.0f B", size)
	}
	div, exp := unit, 0
	for n := size / unit; n >= unit && exp < len("KMGTPE")-1; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", size/div, "KMGTPE"[exp])
}

func init() {
	ArtifactsCmd.AddCommand(listCmd)

	listCmd.Flags().StringVar(&namespace, NamespaceFlag, "", "Namespace identity")
	listCmd.Flags().StringVar(&repository, RepositoryFlag, "", "Repository identity")
	listCmd.Flags().BoolVar(&noHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&showExactTime, "exact-time", false, "Show exact time instead of relative time")
	listCmd.Flags().IntVar(&listPage, "page", 0, "Page number")
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Items per page")
	listCmd.Flags().StringVar(&listDigest, "digest", "", "Filter by digest")
	listCmd.Flags().StringVar(&listMediaType, "media-type", "", "Filter by media type")
	listCmd.Flags().StringVar(&listTag, "tag", "", "Filter by tag")
	listCmd.Flags().BoolVar(&listUntagged, "untagged", false, "Show only untagged artifacts")

	_ = listCmd.MarkFlagRequired(NamespaceFlag)
	_ = listCmd.MarkFlagRequired(RepositoryFlag)
	_ = listCmd.RegisterFlagCompletionFunc(NamespaceFlag, completeNamespaceID)
	_ = listCmd.RegisterFlagCompletionFunc(RepositoryFlag, completeRepositoryID)
}

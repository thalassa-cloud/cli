package repositories

import (
	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/cmd/registry/repositories/artifacts"
	"github.com/thalassa-cloud/cli/cmd/registry/repositories/tags"
)

const (
	NoHeaderKey   = "no-header"
	NamespaceFlag = "namespace"
)

// RepositoriesCmd manages container registry repositories.
var RepositoriesCmd = &cobra.Command{
	Use:     "repositories",
	Aliases: []string{"repository", "repos", "repo"},
	Short:   "Manage container registry repositories",
	Long:    "List and manage repositories within a container registry namespace. Omit --namespace to list repositories in every namespace, or pass --id for a namespace identity. Other commands require --namespace.",
	Example: "tcloud registry repositories list\ntcloud registry repositories list --namespace my-app\ntcloud registry repositories list --id crns-123\ntcloud registry repositories delete --namespace crns-123 repo-456",
}

func init() {
	RepositoriesCmd.AddCommand(artifacts.ArtifactsCmd)
	RepositoriesCmd.AddCommand(tags.TagsCmd)
}

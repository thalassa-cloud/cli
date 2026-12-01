package tags

import "github.com/spf13/cobra"

const (
	NoHeaderKey    = "no-header"
	NamespaceFlag  = "namespace"
	RepositoryFlag = "repository"
)

// TagsCmd manages repository tags.
var TagsCmd = &cobra.Command{
	Use:     "tags",
	Aliases: []string{"tag"},
	Short:   "Manage repository tags",
	Long:    "List and manage tags in a container registry repository. All commands require --namespace and --repository.",
	Example: "tcloud registry repositories tags list --namespace crns-123 --repository repo-456\ntcloud registry repositories tags delete --namespace crns-123 --repository repo-456 latest --force",
}

var (
	namespace  string
	repository string
)

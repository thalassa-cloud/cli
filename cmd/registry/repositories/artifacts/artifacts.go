package artifacts

import "github.com/spf13/cobra"

const (
	NoHeaderKey    = "no-header"
	NamespaceFlag  = "namespace"
	RepositoryFlag = "repository"
)

// ArtifactsCmd manages repository artifacts.
var ArtifactsCmd = &cobra.Command{
	Use:     "artifacts",
	Aliases: []string{"artifact"},
	Short:   "Manage repository artifacts",
	Long:    "List and manage artifacts in a container registry repository. All commands require --namespace and --repository.",
	Example: "tcloud registry repositories artifacts list --namespace crns-123 --repository repo-456\ntcloud registry repositories artifacts view --namespace crns-123 --repository repo-456 sha256:abc",
}

var (
	namespace  string
	repository string
)

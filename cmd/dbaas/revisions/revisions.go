package revisions

import (
	"github.com/spf13/cobra"
)

const NoHeaderKey = "no-header"

// RevisionsCmd manages DBaaS cluster revisions.
var RevisionsCmd = &cobra.Command{
	Use:     "revisions",
	Aliases: []string{"revision"},
	Short:   "Manage database cluster revisions",
	Long:    "List configuration revisions for a DBaaS cluster",
}

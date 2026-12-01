package grants

import (
	"github.com/spf13/cobra"
)

const NoHeaderKey = "no-header"

// GrantsCmd manages PostgreSQL grants in a DBaaS cluster.
var GrantsCmd = &cobra.Command{
	Use:     "grants",
	Aliases: []string{"grant", "postgres-grants", "postgres-grant", "pg-grants", "pg-grant"},
	Short:   "Manage PostgreSQL grants in a cluster",
	Long:    "Manage PostgreSQL role grants on databases for a DBaaS cluster",
}

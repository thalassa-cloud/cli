package databases

import (
	"github.com/spf13/cobra"
)

const NoHeaderKey = "no-header"

// DatabasesCmd manages PostgreSQL databases in a DBaaS cluster.
var DatabasesCmd = &cobra.Command{
	Use:     "databases",
	Aliases: []string{"database", "postgres-databases", "postgres-database", "pg-databases", "pg-database"},
	Short:   "Manage PostgreSQL databases in a cluster",
	Long:    "Manage PostgreSQL databases for a DBaaS cluster",
}

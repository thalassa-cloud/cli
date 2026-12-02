package roles

import (
	"github.com/spf13/cobra"
)

const NoHeaderKey = "no-header"

// RolesCmd manages PostgreSQL roles in a DBaaS cluster.
var RolesCmd = &cobra.Command{
	Use:     "roles",
	Aliases: []string{"role", "postgres-roles", "postgres-role", "pg-roles", "pg-role"},
	Short:   "Manage PostgreSQL roles in a cluster",
	Long:    "Manage PostgreSQL roles for a DBaaS cluster",
}

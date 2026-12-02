package maintenances

import (
	"github.com/spf13/cobra"
)

const NoHeaderKey = "no-header"

// MaintenancesCmd manages scheduled maintenances for a DBaaS cluster.
var MaintenancesCmd = &cobra.Command{
	Use:     "maintenances",
	Aliases: []string{"maintenance", "scheduled-maintenances"},
	Short:   "Manage scheduled database cluster maintenances",
	Long:    "List and control scheduled maintenances for a DBaaS cluster",
}

package dbaas

import (
	"github.com/spf13/cobra"
	"github.com/thalassa-cloud/cli/cmd/dbaas/backup"
	backupschedules "github.com/thalassa-cloud/cli/cmd/dbaas/backup-schedules"
	backupstores "github.com/thalassa-cloud/cli/cmd/dbaas/backup-stores"
	"github.com/thalassa-cloud/cli/cmd/dbaas/databases"
	"github.com/thalassa-cloud/cli/cmd/dbaas/grants"
	"github.com/thalassa-cloud/cli/cmd/dbaas/maintenances"
	"github.com/thalassa-cloud/cli/cmd/dbaas/recovery"
	"github.com/thalassa-cloud/cli/cmd/dbaas/revisions"
	"github.com/thalassa-cloud/cli/cmd/dbaas/roles"
)

var DbaasCmd = &cobra.Command{
	Use:     "dbaas",
	Aliases: []string{"db", "database"},
	Short:   "Manage database clusters and related services",
	Long:    "DBaaS commands to manage your database clusters and related services within the Thalassa Cloud Platform",
	Example: "tcloud dbaas list\ntcloud dbaas instance-types\ntcloud dbaas versions --engine postgres",
}

func init() {
	DbaasCmd.AddCommand(backup.BackupCmd)
	DbaasCmd.AddCommand(backupschedules.BackupSchedulesCmd)
	DbaasCmd.AddCommand(backupstores.BackupStoresCmd)
	DbaasCmd.AddCommand(databases.DatabasesCmd)
	DbaasCmd.AddCommand(grants.GrantsCmd)
	DbaasCmd.AddCommand(maintenances.MaintenancesCmd)
	DbaasCmd.AddCommand(recovery.RecoveryCmd)
	DbaasCmd.AddCommand(revisions.RevisionsCmd)
	DbaasCmd.AddCommand(roles.RolesCmd)
}

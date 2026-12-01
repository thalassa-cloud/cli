package databases

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	updateAllowConnections     bool
	updateConnectionLimit      int
	updateExtensions           []string
	updateAutoUpdateExtensions string
	updateNoHeader             bool
)

var updateCmd = &cobra.Command{
	Use:               "update <cluster> <database>",
	Short:             "Update a PostgreSQL database",
	Long:              "Update properties of a PostgreSQL database in a DBaaS cluster",
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("allow-connections") &&
			!cmd.Flags().Changed("connection-limit") &&
			!cmd.Flags().Changed("extension") &&
			!cmd.Flags().Changed("auto-update-extensions") {
			return fmt.Errorf("at least one update flag is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		databaseIdentity := args[1]
		req := dbaas.UpdatePgDatabaseRequest{}

		if cmd.Flags().Changed("allow-connections") {
			allowConnections := updateAllowConnections
			req.AllowConnections = &allowConnections
		}
		if cmd.Flags().Changed("connection-limit") {
			connectionLimit := updateConnectionLimit
			req.ConnectionLimit = &connectionLimit
		}
		if cmd.Flags().Changed("auto-update-extensions") {
			autoUpdate, err := parseAutoUpdateExtensions(updateAutoUpdateExtensions)
			if err != nil {
				return err
			}
			req.AutoUpdateExtensions = &autoUpdate
		}
		if cmd.Flags().Changed("extension") {
			extensions, err := parseExtensions(updateExtensions)
			if err != nil {
				return err
			}
			req.Extensions = extensions
		}

		database, err := client.DBaaS().UpdatePgDatabase(cmd.Context(), clusterIdentity, databaseIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database not found: %s", databaseIdentity)
			}
			return fmt.Errorf("failed to update database: %w", err)
		}

		body := [][]string{{
			database.Identity,
			database.Name,
			database.Owner,
			fmt.Sprintf("%d", database.ConnectionLimit),
			string(database.AutoUpdateExtensions),
			formatExtensionList(database.Extensions),
			database.Status,
		}}
		if updateNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Owner", "Connection Limit", "Auto Update Extensions", "Extensions", "Status"}, body)
		}
		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(updateCmd)

	updateCmd.Flags().BoolVar(&updateNoHeader, NoHeaderKey, false, "Do not print the header")
	updateCmd.Flags().BoolVar(&updateAllowConnections, "allow-connections", true, "Allow connections to the database")
	updateCmd.Flags().IntVar(&updateConnectionLimit, "connection-limit", -1, "Maximum concurrent connections (-1 for no limit)")
	updateCmd.Flags().StringSliceVar(&updateExtensions, "extension", []string{}, "Extension to install as name or name:version (can be specified multiple times)")
	updateCmd.Flags().StringVar(&updateAutoUpdateExtensions, "auto-update-extensions", "", "Automatic extension upgrade mode: none, customerManaged, all")
}

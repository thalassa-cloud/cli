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
	createName                 string
	createOwner                string
	createAllowConnections     bool
	createConnectionLimit      int
	createExtensions           []string
	createAutoUpdateExtensions string
	createNoHeader             bool
)

var createCmd = &cobra.Command{
	Use:               "create <cluster>",
	Short:             "Create a PostgreSQL database",
	Long:              "Create a PostgreSQL database in a DBaaS cluster",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		if createName == "" {
			return fmt.Errorf("name is required")
		}
		if createOwner == "" {
			return fmt.Errorf("owner is required")
		}

		req := dbaas.CreatePgDatabaseRequest{
			Name:  createName,
			Owner: createOwner,
		}

		if cmd.Flags().Changed("allow-connections") {
			allowConnections := createAllowConnections
			req.AllowConnections = &allowConnections
		}
		if cmd.Flags().Changed("connection-limit") {
			connectionLimit := createConnectionLimit
			req.ConnectionLimit = &connectionLimit
		}
		if cmd.Flags().Changed("auto-update-extensions") {
			autoUpdate, err := parseAutoUpdateExtensions(createAutoUpdateExtensions)
			if err != nil {
				return err
			}
			req.AutoUpdateExtensions = autoUpdate
		}

		extensions, err := parseExtensions(createExtensions)
		if err != nil {
			return err
		}
		req.Extensions = extensions

		database, err := client.DBaaS().CreatePgDatabase(cmd.Context(), clusterIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to create database: %w", err)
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
		if createNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Owner", "Connection Limit", "Auto Update Extensions", "Extensions", "Status"}, body)
		}
		return nil
	},
}

func init() {
	DatabasesCmd.AddCommand(createCmd)

	createCmd.Flags().BoolVar(&createNoHeader, NoHeaderKey, false, "Do not print the header")
	createCmd.Flags().StringVar(&createName, "name", "", "Database name (required)")
	createCmd.Flags().StringVar(&createOwner, "owner", "", "Owner role name (required)")
	createCmd.Flags().BoolVar(&createAllowConnections, "allow-connections", true, "Allow connections to the database")
	createCmd.Flags().IntVar(&createConnectionLimit, "connection-limit", -1, "Maximum concurrent connections (-1 for no limit)")
	createCmd.Flags().StringSliceVar(&createExtensions, "extension", []string{}, "Extension to install as name or name:version (can be specified multiple times)")
	createCmd.Flags().StringVar(&createAutoUpdateExtensions, "auto-update-extensions", "", "Automatic extension upgrade mode: none, customerManaged, all")

	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagRequired("owner")
}

package grants

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	dbaasutil "github.com/thalassa-cloud/cli/internal/dbaas"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	createName         string
	createRoleName     string
	createDatabaseName string
	createRead         bool
	createWrite        bool
	createNoHeader     bool
)

var createCmd = &cobra.Command{
	Use:               "create <cluster>",
	Short:             "Create a PostgreSQL grant",
	Long:              "Create a PostgreSQL grant for a role on a database in a DBaaS cluster",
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
		if createRoleName == "" {
			return fmt.Errorf("role is required")
		}
		if createDatabaseName == "" {
			return fmt.Errorf("database is required")
		}

		req := dbaas.CreatePgGrantRequest{
			Name:         createName,
			RoleName:     createRoleName,
			DatabaseName: createDatabaseName,
			Read:         createRead,
			Write:        createWrite,
		}

		grant, err := client.DBaaS().CreatePgGrant(cmd.Context(), clusterIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to create grant: %w", err)
		}

		databaseName := "-"
		if grant.Database != nil {
			databaseName = grant.Database.Name
		}
		roleName := "-"
		if grant.Role != nil {
			roleName = grant.Role.Name
		}

		body := [][]string{{
			grant.Identity,
			grant.Name,
			roleName,
			databaseName,
			dbaasutil.FormatBoolYesNo(grant.Read),
			dbaasutil.FormatBoolYesNo(grant.Write),
			string(grant.Status),
		}}
		if createNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Role", "Database", "Read", "Write", "Status"}, body)
		}
		return nil
	},
}

func init() {
	GrantsCmd.AddCommand(createCmd)

	createCmd.Flags().BoolVar(&createNoHeader, NoHeaderKey, false, "Do not print the header")
	createCmd.Flags().StringVar(&createName, "name", "", "Grant name (required)")
	createCmd.Flags().StringVar(&createRoleName, "role", "", "Role name (required)")
	createCmd.Flags().StringVar(&createDatabaseName, "database", "", "Database name (required)")
	createCmd.Flags().BoolVar(&createRead, "read", false, "Grant read access")
	createCmd.Flags().BoolVar(&createWrite, "write", false, "Grant write access")

	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagRequired("role")
	_ = createCmd.MarkFlagRequired("database")
}

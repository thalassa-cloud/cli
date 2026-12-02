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
	updateRead     bool
	updateWrite    bool
	updateNoHeader bool
)

var updateCmd = &cobra.Command{
	Use:               "update <cluster> <grant>",
	Short:             "Update a PostgreSQL grant",
	Long:              "Update read and write permissions for a PostgreSQL grant",
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("read") && !cmd.Flags().Changed("write") {
			return fmt.Errorf("at least one of --read or --write is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		grantIdentity := args[1]
		req := dbaas.UpdatePgGrantRequest{}

		if cmd.Flags().Changed("read") {
			read := updateRead
			req.Read = &read
		}
		if cmd.Flags().Changed("write") {
			write := updateWrite
			req.Write = &write
		}

		grant, err := client.DBaaS().UpdatePgGrant(cmd.Context(), clusterIdentity, grantIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("grant not found: %s", grantIdentity)
			}
			return fmt.Errorf("failed to update grant: %w", err)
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
		if updateNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Role", "Database", "Read", "Write", "Status"}, body)
		}
		return nil
	},
}

func init() {
	GrantsCmd.AddCommand(updateCmd)

	updateCmd.Flags().BoolVar(&updateNoHeader, NoHeaderKey, false, "Do not print the header")
	updateCmd.Flags().BoolVar(&updateRead, "read", false, "Grant read access")
	updateCmd.Flags().BoolVar(&updateWrite, "write", false, "Grant write access")
}

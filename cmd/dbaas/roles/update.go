package roles

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	dbaasutil "github.com/thalassa-cloud/cli/internal/dbaas"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	updateConnectionLimit int64
	updateValidUntil      string
	updatePassword        string
	updateNoHeader        bool
)

var updateCmd = &cobra.Command{
	Use:               "update <cluster> <role>",
	Short:             "Update a PostgreSQL role",
	Long:              "Update properties of a PostgreSQL role in a DBaaS cluster",
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("connection-limit") &&
			!cmd.Flags().Changed("valid-until") &&
			!cmd.Flags().Changed("password") {
			return fmt.Errorf("at least one update flag is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		roleIdentity := args[1]
		req := dbaas.UpdatePgRoleRequest{}

		if cmd.Flags().Changed("connection-limit") {
			req.ConnectionLimit = updateConnectionLimit
		}
		if cmd.Flags().Changed("valid-until") {
			validUntil, err := time.Parse(time.RFC3339, updateValidUntil)
			if err != nil {
				return fmt.Errorf("invalid --valid-until value: use RFC3339 format: %w", err)
			}
			req.ValidUntil = &validUntil
		}
		if cmd.Flags().Changed("password") {
			password := updatePassword
			req.Password = &password
		}

		role, err := client.DBaaS().UpdatePgRole(cmd.Context(), clusterIdentity, roleIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("role not found: %s", roleIdentity)
			}
			return fmt.Errorf("failed to update role: %w", err)
		}

		validUntil := "-"
		if role.ValidUntil != nil {
			validUntil = role.ValidUntil.UTC().Format(time.RFC3339)
		}

		body := [][]string{{
			role.Identity,
			role.Name,
			dbaasutil.FormatBoolYesNo(role.Login),
			dbaasutil.FormatBoolYesNo(role.CreateDb),
			dbaasutil.FormatBoolYesNo(role.CreateRole),
			fmt.Sprintf("%d", role.ConnectionLimit),
			validUntil,
			string(role.Status),
		}}
		if updateNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Login", "Create DB", "Create Role", "Connection Limit", "Valid Until", "Status"}, body)
		}
		return nil
	},
}

func init() {
	RolesCmd.AddCommand(updateCmd)

	updateCmd.Flags().BoolVar(&updateNoHeader, NoHeaderKey, false, "Do not print the header")
	updateCmd.Flags().Int64Var(&updateConnectionLimit, "connection-limit", -1, "Maximum concurrent connections (-1 for no limit)")
	updateCmd.Flags().StringVar(&updateValidUntil, "valid-until", "", "Role expiry time in RFC3339 format")
	updateCmd.Flags().StringVar(&updatePassword, "password", "", "New password for the role")
}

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
	createName            string
	createLogin           bool
	createCreateDb        bool
	createCreateRole      bool
	createConnectionLimit int64
	createValidUntil      string
	createPassword        string
	createNoHeader        bool
)

var createCmd = &cobra.Command{
	Use:               "create <cluster>",
	Short:             "Create a PostgreSQL role",
	Long:              "Create a PostgreSQL role in a DBaaS cluster",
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

		req := dbaas.CreatePgRoleRequest{
			Name:            createName,
			Login:           createLogin,
			CreateDb:        createCreateDb,
			CreateRole:      createCreateRole,
			ConnectionLimit: createConnectionLimit,
			Password:        createPassword,
		}

		if createValidUntil != "" {
			validUntil, err := time.Parse(time.RFC3339, createValidUntil)
			if err != nil {
				return fmt.Errorf("invalid --valid-until value: use RFC3339 format: %w", err)
			}
			req.ValidUntil = &validUntil
		}

		role, err := client.DBaaS().CreatePgRole(cmd.Context(), clusterIdentity, req)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to create role: %w", err)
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
		if createNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Login", "Create DB", "Create Role", "Connection Limit", "Valid Until", "Status"}, body)
		}
		return nil
	},
}

func init() {
	RolesCmd.AddCommand(createCmd)

	createCmd.Flags().BoolVar(&createNoHeader, NoHeaderKey, false, "Do not print the header")
	createCmd.Flags().StringVar(&createName, "name", "", "Role name (required)")
	createCmd.Flags().BoolVar(&createLogin, "login", false, "Allow the role to log in")
	createCmd.Flags().BoolVar(&createCreateDb, "createdb", false, "Allow the role to create databases")
	createCmd.Flags().BoolVar(&createCreateRole, "createrole", false, "Allow the role to create roles")
	createCmd.Flags().Int64Var(&createConnectionLimit, "connection-limit", -1, "Maximum concurrent connections (-1 for no limit)")
	createCmd.Flags().StringVar(&createValidUntil, "valid-until", "", "Role expiry time in RFC3339 format")
	createCmd.Flags().StringVar(&createPassword, "password", "", "Password for the role")

	_ = createCmd.MarkFlagRequired("name")
}

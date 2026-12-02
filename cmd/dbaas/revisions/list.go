package revisions

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	dbaasutil "github.com/thalassa-cloud/cli/internal/dbaas"
	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	listNoHeader      bool
	listShowExactTime bool
)

var listCmd = &cobra.Command{
	Use:               "list <cluster>",
	Short:             "List revisions for a database cluster",
	Long:              "List configuration revisions for a DBaaS cluster",
	Aliases:           []string{"ls"},
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completion.CompleteDbClusterID,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		clusterIdentity := args[0]
		revisions, err := client.DBaaS().ListDbClusterRevisions(cmd.Context(), clusterIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("database cluster not found: %s", clusterIdentity)
			}
			return fmt.Errorf("failed to list revisions: %w", err)
		}

		if len(revisions) == 0 {
			fmt.Println("No revisions found")
			return nil
		}

		body := make([][]string, 0, len(revisions))
		for _, revision := range revisions {
			deployStarted := "-"
			if revision.DeployStartedAt != nil {
				deployStarted = formattime.FormatTime(revision.DeployStartedAt.Local(), listShowExactTime)
			}
			deployCompleted := "-"
			if revision.DeployCompletedAt != nil {
				deployCompleted = formattime.FormatTime(revision.DeployCompletedAt.Local(), listShowExactTime)
			}

			instanceType := "-"
			if revision.InstanceType.Name != "" {
				instanceType = revision.InstanceType.Name
			} else if revision.InstanceType.Identity != "" {
				instanceType = revision.InstanceType.Identity
			}

			body = append(body, []string{
				revision.Identity,
				fmt.Sprintf("%d", revision.ObjectVersion),
				instanceType,
				dbaasutil.FormatBoolYesNo(revision.IsDeployTarget),
				deployStarted,
				deployCompleted,
				formattime.FormatTime(revision.CreatedAt.Local(), listShowExactTime),
			})
		}

		if listNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Version", "Instance Type", "Deploy Target", "Deploy Started", "Deploy Completed", "Created"}, body)
		}

		return nil
	},
}

func init() {
	RevisionsCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&listNoHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().BoolVar(&listShowExactTime, "exact-time", false, "Show exact time instead of relative time")
}

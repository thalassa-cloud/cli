package vpcprivateconnectors

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/labels"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/filters"
	"github.com/thalassa-cloud/client-go/iaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	deleteForce         bool
	deleteLabelSelector string
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete VPC private connector(s)",
	Long:    "Delete VPC private connector(s) by identity or label selector",
	Example: "tcloud networking vpc-private-connectors delete vpcpc-123\ntcloud networking vpc-private-connectors delete vpcpc-123 vpcpc-456 --force\ntcloud networking vpc-private-connectors delete --selector environment=test --force",
	Aliases: []string{"d", "del", "remove", "rm"},
	Args:    cobra.MinimumNArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 && deleteLabelSelector == "" {
			return fmt.Errorf("either connector identity(ies) or --selector must be provided")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		connectorsToDelete := []iaas.VpcPrivateConnector{}

		if deleteLabelSelector != "" {
			allConnectors, err := client.IaaS().ListVpcPrivateConnectors(cmd.Context(), &iaas.ListVpcPrivateConnectorsRequest{
				Filters: []filters.Filter{
					&filters.LabelFilter{MatchLabels: labels.ParseLabelSelector(deleteLabelSelector)},
				},
			})
			if err != nil {
				return fmt.Errorf("failed to list VPC private connectors: %w", err)
			}
			if len(allConnectors) == 0 {
				fmt.Println("No VPC private connectors found matching the label selector")
				return nil
			}
			connectorsToDelete = append(connectorsToDelete, allConnectors...)
		} else {
			for _, connectorIdentity := range args {
				connector, err := client.IaaS().GetVpcPrivateConnector(cmd.Context(), connectorIdentity)
				if err != nil {
					if tcclient.IsNotFound(err) {
						fmt.Printf("VPC private connector %s not found\n", connectorIdentity)
						continue
					}
					return fmt.Errorf("failed to get VPC private connector: %w", err)
				}
				connectorsToDelete = append(connectorsToDelete, *connector)
			}
		}

		if len(connectorsToDelete) == 0 {
			fmt.Println("No VPC private connectors to delete")
			return nil
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Are you sure you want to delete the following VPC private connector(s)?\n")
		for _, connector := range connectorsToDelete {
			vpcName := "-"
			if connector.Vpc != nil {
				vpcName = connector.Vpc.Name
				if vpcName == "" {
					vpcName = connector.Vpc.Identity
				}
			}
			fmt.Fprintf(&summary, "  %s (%s, VPC: %s)\n", connector.Identity, connector.Type, vpcName)
		}
		proceed, err := shared.PromptDestructiveUnlessForce(deleteForce, summary.String())
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		for _, connector := range connectorsToDelete {
			fmt.Printf("Deleting VPC private connector: %s\n", connector.Identity)
			err := client.IaaS().DeleteVpcPrivateConnector(cmd.Context(), connector.Identity)
			if err != nil {
				return fmt.Errorf("failed to delete VPC private connector: %w", err)
			}
			fmt.Printf("VPC private connector %s deleted successfully\n", connector.Identity)
		}

		return nil
	},
}

func init() {
	VpcPrivateConnectorsCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Force the deletion and skip the confirmation")
	deleteCmd.Flags().StringVarP(&deleteLabelSelector, "selector", "l", "", "Label selector to filter connectors (format: key1=value1,key2=value2)")

	deleteCmd.ValidArgsFunction = completeVpcPrivateConnectorID
}

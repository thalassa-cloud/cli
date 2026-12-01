package vpcprivateconnectors

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var (
	outputFormat string
)

// viewCmd represents the view command
var viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "View VPC private connector details",
	Long:    "View detailed information about a specific VPC private connector",
	Example: "tcloud networking vpc-private-connectors view vpcpc-123\ntcloud networking vpc-private-connectors view vpcpc-123 --output yaml",
	Aliases: []string{"show", "get", "describe"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		connectorIdentity := args[0]

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		connector, err := client.IaaS().GetVpcPrivateConnector(cmd.Context(), connectorIdentity)
		if err != nil {
			return fmt.Errorf("failed to get VPC private connector: %w", err)
		}

		if outputFormat == "yaml" {
			return outputYAML(*connector)
		}

		fmt.Printf("VPC Private Connector Details:\n")
		fmt.Printf("  ID: %s\n", connector.Identity)
		fmt.Printf("  Type: %s\n", connector.Type)
		fmt.Printf("  Status: %s\n", connector.Status)
		if connector.StatusMessage != nil && *connector.StatusMessage != "" {
			fmt.Printf("  Status Message: %s\n", *connector.StatusMessage)
		}
		if connector.EndpointIPv4 != nil && *connector.EndpointIPv4 != "" {
			fmt.Printf("  Endpoint IPv4: %s\n", *connector.EndpointIPv4)
		}
		if connector.EndpointIPv6 != nil && *connector.EndpointIPv6 != "" {
			fmt.Printf("  Endpoint IPv6: %s\n", *connector.EndpointIPv6)
		}
		fmt.Printf("  Created: %s\n", formattime.FormatTime(connector.CreatedAt.Local(), false))
		if connector.UpdatedAt != nil {
			fmt.Printf("  Updated: %s\n", formattime.FormatTime(connector.UpdatedAt.Local(), false))
		}

		if connector.Vpc != nil {
			fmt.Printf("  VPC: %s (%s)\n", connector.Vpc.Name, connector.Vpc.Identity)
		}

		if len(connector.AttachedSecurityGroups) > 0 {
			fmt.Printf("  Attached Security Groups: %s\n", strings.Join(connector.AttachedSecurityGroups, ", "))
		}

		if len(connector.Labels) > 0 {
			fmt.Printf("  Labels:\n")
			for k, v := range connector.Labels {
				fmt.Printf("    %s=%s\n", k, v)
			}
		}

		return nil
	},
}

func outputYAML(connector iaas.VpcPrivateConnector) error {
	yamlData, err := yaml.Marshal(&connector)
	if err != nil {
		return fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	fmt.Print(string(yamlData))
	return nil
}

func init() {
	VpcPrivateConnectorsCmd.AddCommand(viewCmd)
	viewCmd.Flags().StringVarP(&outputFormat, "output", "o", "", "Output format (yaml)")

	_ = viewCmd.RegisterFlagCompletionFunc("output", completeOutputFormat)
	viewCmd.ValidArgsFunction = completeVpcPrivateConnectorID
}

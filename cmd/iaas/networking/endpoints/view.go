package endpoints

import (
	"fmt"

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
	Short:   "View endpoint details",
	Long:    "View detailed information about a specific network endpoint",
	Example: "tcloud networking endpoints view ep-123\ntcloud networking endpoints view ep-123 --output yaml",
	Aliases: []string{"show", "get", "describe"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		endpointIdentity := args[0]

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		endpoint, err := client.IaaS().GetEndpoint(cmd.Context(), endpointIdentity)
		if err != nil {
			return fmt.Errorf("failed to get endpoint: %w", err)
		}

		if outputFormat == "yaml" {
			return outputYAML(*endpoint)
		}

		fmt.Printf("Endpoint Details:\n")
		fmt.Printf("  ID: %s\n", endpoint.Identity)
		if endpoint.Name != "" {
			fmt.Printf("  Name: %s\n", endpoint.Name)
		}
		fmt.Printf("  Type: %s\n", endpoint.EndpointType)
		fmt.Printf("  Resource Type: %s\n", endpoint.ResourceType)
		fmt.Printf("  Resource Identity: %s\n", endpoint.ResourceIdentity)
		if endpoint.EndpointAddress != "" {
			fmt.Printf("  Address: %s\n", endpoint.EndpointAddress)
		}
		if endpoint.EndpointHostname != "" {
			fmt.Printf("  Hostname: %s\n", endpoint.EndpointHostname)
		}
		if endpoint.EndpointAddressType != "" {
			fmt.Printf("  Address Type: %s\n", endpoint.EndpointAddressType)
		}
		if endpoint.EndpointPort > 0 {
			fmt.Printf("  Port: %d\n", endpoint.EndpointPort)
		}
		if endpoint.EndpointProtocol != nil {
			fmt.Printf("  Protocol: %s\n", *endpoint.EndpointProtocol)
		}
		if endpoint.MacAddress != "" {
			fmt.Printf("  MAC Address: %s\n", endpoint.MacAddress)
		}
		if endpoint.Interface != "" {
			fmt.Printf("  Interface: %s\n", endpoint.Interface)
		}
		fmt.Printf("  Created: %s\n", formattime.FormatTime(endpoint.CreatedAt.Local(), false))

		if endpoint.Vpc != nil {
			fmt.Printf("  VPC: %s (%s)\n", endpoint.Vpc.Name, endpoint.Vpc.Identity)
		}
		if endpoint.Subnet != nil {
			fmt.Printf("  Subnet: %s (%s)\n", endpoint.Subnet.Name, endpoint.Subnet.Identity)
		}

		if len(endpoint.Labels) > 0 {
			fmt.Printf("  Labels:\n")
			for k, v := range endpoint.Labels {
				fmt.Printf("    %s=%s\n", k, v)
			}
		}

		return nil
	},
}

func outputYAML(endpoint iaas.Endpoint) error {
	endpoint.Organisation = nil

	yamlData, err := yaml.Marshal(&endpoint)
	if err != nil {
		return fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	fmt.Print(string(yamlData))
	return nil
}

func init() {
	EndpointsCmd.AddCommand(viewCmd)
	viewCmd.Flags().StringVarP(&outputFormat, "output", "o", "", "Output format (yaml)")

	_ = viewCmd.RegisterFlagCompletionFunc("output", completeOutputFormat)
	viewCmd.ValidArgsFunction = completeEndpointID
}

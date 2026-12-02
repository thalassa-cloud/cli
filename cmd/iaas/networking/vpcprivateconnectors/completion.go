package vpcprivateconnectors

import (
	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var (
	completeVPCID                   = completion.CompleteVPCID
	completeSecurityGroupID         = completion.CompleteSecurityGroupID
	completeOutputFormat            = completion.CompleteOutputFormat
	completeVpcPrivateConnectorID   = CompleteVpcPrivateConnectorID
	completeVpcPrivateConnectorType = CompleteVpcPrivateConnectorType
)

// CompleteVpcPrivateConnectorID provides completion for VPC private connector IDs.
func CompleteVpcPrivateConnectorID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	client, err := thalassaclient.GetThalassaClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	connectors, err := client.IaaS().ListVpcPrivateConnectors(cmd.Context(), &iaas.ListVpcPrivateConnectorsRequest{})
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	completions := make([]string, 0, len(connectors))
	for _, connector := range connectors {
		desc := string(connector.Type)
		if connector.Vpc != nil && connector.Vpc.Name != "" {
			desc = string(connector.Type) + " (" + connector.Vpc.Name + ")"
		}
		completions = append(completions, connector.Identity+"\t"+desc)
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

// CompleteVpcPrivateConnectorType provides completion for VPC private connector types.
func CompleteVpcPrivateConnectorType(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return []string{string(iaas.VpcPrivateConnectorTypeCloudServices)}, cobra.ShellCompDirectiveNoFileComp
}

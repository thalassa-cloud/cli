package endpoints

import (
	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var (
	completeVPCID        = completion.CompleteVPCID
	completeOutputFormat = completion.CompleteOutputFormat
	completeEndpointID   = CompleteEndpointID
)

// CompleteEndpointID provides completion for endpoint IDs.
func CompleteEndpointID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	client, err := thalassaclient.GetThalassaClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	endpoints, err := client.IaaS().ListEndpoints(cmd.Context(), &iaas.ListEndpointsRequest{})
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	completions := make([]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		desc := endpoint.Name
		if endpoint.ResourceType != "" {
			if desc != "" {
				desc = endpoint.ResourceType + ":" + desc
			} else {
				desc = endpoint.ResourceType
			}
		}
		if desc != "" {
			completions = append(completions, endpoint.Identity+"\t"+desc)
		} else {
			completions = append(completions, endpoint.Identity)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

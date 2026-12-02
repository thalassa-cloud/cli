package vpcprivateconnectors

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	updateSecurityGroups []string
	updateLabels         []string
	updateAnnotations    []string
)

var updateCmd = &cobra.Command{
	Use:     "update",
	Short:   "Update a VPC private connector",
	Long:    "Update properties of an existing VPC private connector. Unspecified fields are preserved.",
	Example: "tcloud networking vpc-private-connectors update vpcpc-123 --security-groups sg-1,sg-2\ntcloud networking vpc-private-connectors update vpcpc-123 --labels env=prod",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		current, err := client.IaaS().GetVpcPrivateConnector(cmd.Context(), args[0])
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("VPC private connector not found: %s", args[0])
			}
			return fmt.Errorf("failed to get VPC private connector: %w", err)
		}

		req := iaas.UpdateVpcPrivateConnectorRequest{
			AttachedSecurityGroups: current.AttachedSecurityGroups,
			Labels:                 current.Labels,
			Annotations:            current.Annotations,
		}

		if cmd.Flags().Changed("security-groups") {
			req.AttachedSecurityGroups = updateSecurityGroups
		}
		if cmd.Flags().Changed("labels") {
			req.Labels = parseKeyValueSlice(updateLabels)
		}
		if cmd.Flags().Changed("annotations") {
			req.Annotations = parseKeyValueSlice(updateAnnotations)
		}

		connector, err := client.IaaS().UpdateVpcPrivateConnector(cmd.Context(), current.Identity, req)
		if err != nil {
			return err
		}

		fmt.Printf("VPC private connector updated successfully\n")
		fmt.Printf("ID: %s\n", connector.Identity)
		fmt.Printf("Type: %s\n", connector.Type)
		fmt.Printf("Status: %s\n", connector.Status)
		return nil
	},
}

func init() {
	VpcPrivateConnectorsCmd.AddCommand(updateCmd)

	updateCmd.Flags().StringSliceVar(&updateSecurityGroups, "security-groups", []string{}, "Security group identities to attach")
	updateCmd.Flags().StringSliceVar(&updateLabels, "labels", []string{}, "Labels in key=value format")
	updateCmd.Flags().StringSliceVar(&updateAnnotations, "annotations", []string{}, "Annotations in key=value format")

	updateCmd.ValidArgsFunction = completeVpcPrivateConnectorID
	_ = updateCmd.RegisterFlagCompletionFunc("security-groups", completeSecurityGroupID)
}

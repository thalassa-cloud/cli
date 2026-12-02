package vpcprivateconnectors

import (
	"fmt"

	"github.com/spf13/cobra"

	iaasutil "github.com/thalassa-cloud/cli/internal/iaas"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var (
	createVpc            string
	createType           string
	createSecurityGroups []string
	createLabels         []string
	createAnnotations    []string
)

var createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a VPC private connector",
	Long:    "Create a new VPC private connector for private connectivity to platform cloud services.",
	Example: "tcloud networking vpc-private-connectors create --vpc vpc-123 --type cloud_services\ntcloud networking vpc-private-connectors create --vpc vpc-123 --type cloud_services --security-groups sg-1,sg-2 --labels env=prod",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if createVpc == "" {
			return fmt.Errorf("vpc is required")
		}
		if createType == "" {
			return fmt.Errorf("type is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		vpc, err := iaasutil.GetVPCByIdentitySlugOrName(cmd.Context(), client.IaaS(), createVpc)
		if err != nil {
			return fmt.Errorf("failed to get VPC: %w", err)
		}

		req := iaas.CreateVpcPrivateConnectorRequest{
			VpcIdentity:            vpc.Identity,
			Type:                   iaas.VpcPrivateConnectorType(createType),
			AttachedSecurityGroups: createSecurityGroups,
			Labels:                 parseKeyValueSlice(createLabels),
			Annotations:            parseKeyValueSlice(createAnnotations),
		}

		connector, err := client.IaaS().CreateVpcPrivateConnector(cmd.Context(), req)
		if err != nil {
			return err
		}

		fmt.Printf("VPC private connector created successfully\n")
		fmt.Printf("ID: %s\n", connector.Identity)
		fmt.Printf("Type: %s\n", connector.Type)
		fmt.Printf("Status: %s\n", connector.Status)
		if connector.EndpointIPv4 != nil && *connector.EndpointIPv4 != "" {
			fmt.Printf("Endpoint IPv4: %s\n", *connector.EndpointIPv4)
		}
		return nil
	},
}

func init() {
	VpcPrivateConnectorsCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createVpc, "vpc", "", "VPC identity, slug, or name")
	createCmd.Flags().StringVar(&createType, "type", "", "Type of the VPC private connector (cloud_services)")
	createCmd.Flags().StringSliceVar(&createSecurityGroups, "security-groups", []string{}, "Security group identities to attach")
	createCmd.Flags().StringSliceVar(&createLabels, "labels", []string{}, "Labels in key=value format")
	createCmd.Flags().StringSliceVar(&createAnnotations, "annotations", []string{}, "Annotations in key=value format")

	_ = createCmd.MarkFlagRequired("vpc")
	_ = createCmd.MarkFlagRequired("type")

	_ = createCmd.RegisterFlagCompletionFunc("vpc", completeVPCID)
	_ = createCmd.RegisterFlagCompletionFunc("type", completeVpcPrivateConnectorType)
	_ = createCmd.RegisterFlagCompletionFunc("security-groups", completeSecurityGroupID)
}

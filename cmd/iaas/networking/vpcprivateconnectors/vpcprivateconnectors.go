package vpcprivateconnectors

import (
	"github.com/spf13/cobra"
)

// VpcPrivateConnectorsCmd represents the VPC private connectors command
var VpcPrivateConnectorsCmd = &cobra.Command{
	Use:     "vpc-private-connectors",
	Aliases: []string{"vpcprivateconnectors", "vpc-private-connector", "vpcpc"},
	Short:   "Manage VPC private connectors",
	Long:    "Manage VPC private connectors in the Thalassa Cloud Platform. VPC private connectors provide private connectivity to platform cloud services.",
	Example: "tcloud networking vpc-private-connectors list\ntcloud networking vpc-private-connectors list --vpc vpc-123\ntcloud networking vpc-private-connectors view vpcpc-123",
}

func init() {
}

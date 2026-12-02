package endpoints

import (
	"github.com/spf13/cobra"
)

// EndpointsCmd represents the endpoints command
var EndpointsCmd = &cobra.Command{
	Use:     "endpoints",
	Aliases: []string{"endpoint", "ep"},
	Short:   "View network endpoints",
	Long:    "View network endpoints in the Thalassa Cloud Platform. Endpoints show the network attachment points of resources such as virtual machines, NAT gateways, and clusters.",
	Example: "tcloud networking endpoints list\ntcloud networking endpoints list --vpc vpc-123\ntcloud networking endpoints view ep-123",
}

func init() {
}

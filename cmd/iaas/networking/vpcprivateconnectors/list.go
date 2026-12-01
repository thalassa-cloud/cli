package vpcprivateconnectors

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/labels"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/filters"
	"github.com/thalassa-cloud/client-go/iaas"
)

const NoHeaderKey = "no-header"

var noHeader bool

var (
	showExactTime     bool
	showLabels        bool
	listLabelSelector string
	listVpc           string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List VPC private connectors",
	Long:    "List VPC private connectors in your organisation",
	Example: "tcloud networking vpc-private-connectors list\ntcloud networking vpc-private-connectors list --vpc vpc-123\ntcloud networking vpc-private-connectors list --selector environment=prod --no-header",
	Aliases: []string{"g", "get", "ls"},
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		f := filters.Filters{}
		if listVpc != "" {
			f = append(f, &filters.FilterKeyValue{
				Key:   "vpc",
				Value: listVpc,
			})
		}
		if listLabelSelector != "" {
			f = append(f, &filters.LabelFilter{
				MatchLabels: labels.ParseLabelSelector(listLabelSelector),
			})
		}

		connectors, err := client.IaaS().ListVpcPrivateConnectors(cmd.Context(), &iaas.ListVpcPrivateConnectorsRequest{
			Filters: f,
		})
		if err != nil {
			return err
		}

		body := make([][]string, 0, len(connectors))
		for _, connector := range connectors {
			vpcName := "-"
			if connector.Vpc != nil {
				vpcName = connector.Vpc.Name
				if vpcName == "" {
					vpcName = connector.Vpc.Identity
				}
			}

			row := []string{
				connector.Identity,
				string(connector.Type),
				string(connector.Status),
				vpcName,
				dashIfEmpty(stringValue(connector.EndpointIPv4)),
				dashIfEmpty(stringValue(connector.EndpointIPv6)),
				formattime.FormatTime(connector.CreatedAt.Local(), showExactTime),
			}

			if showLabels {
				labelStrs := []string{}
				for k, v := range connector.Labels {
					labelStrs = append(labelStrs, k+"="+v)
				}
				sort.Strings(labelStrs)
				if len(labelStrs) == 0 {
					labelStrs = []string{"-"}
				}
				row = append(row, strings.Join(labelStrs, ","))
			}

			body = append(body, row)
		}

		if noHeader {
			table.Print(nil, body)
		} else {
			headers := []string{"ID", "Type", "Status", "VPC", "IPv4", "IPv6", "Age"}
			if showLabels {
				headers = append(headers, "Labels")
			}
			table.Print(headers, body)
		}
		return nil
	},
}

func init() {
	VpcPrivateConnectorsCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&noHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().StringVar(&listVpc, "vpc", "", "VPC of the private connector")
	listCmd.Flags().BoolVar(&showExactTime, "exact-time", false, "Show exact time instead of relative time")
	listCmd.Flags().BoolVar(&showLabels, "show-labels", false, "Show labels")
	listCmd.Flags().StringVarP(&listLabelSelector, "selector", "l", "", "Label selector to filter connectors (format: key1=value1,key2=value2)")

	_ = listCmd.RegisterFlagCompletionFunc("vpc", completeVPCID)
}

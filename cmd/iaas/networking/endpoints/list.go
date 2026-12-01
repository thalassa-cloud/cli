package endpoints

import (
	"fmt"
	"sort"
	"strconv"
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
	Short:   "List network endpoints",
	Long:    "List network endpoints in your organisation",
	Example: "tcloud networking endpoints list\ntcloud networking endpoints list --vpc vpc-123\ntcloud networking endpoints list --selector environment=prod --no-header",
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

		endpoints, err := client.IaaS().ListEndpoints(cmd.Context(), &iaas.ListEndpointsRequest{
			Filters: f,
		})
		if err != nil {
			return err
		}

		body := make([][]string, 0, len(endpoints))
		for _, endpoint := range endpoints {
			vpcName := "-"
			if endpoint.Vpc != nil {
				vpcName = endpoint.Vpc.Name
				if vpcName == "" {
					vpcName = endpoint.Vpc.Identity
				}
			}

			address := endpoint.EndpointAddress
			if address == "" {
				address = "-"
			}

			port := "-"
			if endpoint.EndpointPort > 0 {
				port = strconv.Itoa(endpoint.EndpointPort)
			}

			row := []string{
				endpoint.Identity,
				dashIfEmpty(endpoint.Name),
				string(endpoint.EndpointType),
				dashIfEmpty(endpoint.ResourceType),
				vpcName,
				address,
				port,
				formattime.FormatTime(endpoint.CreatedAt.Local(), showExactTime),
			}

			if showLabels {
				labelStrs := []string{}
				for k, v := range endpoint.Labels {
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
			headers := []string{"ID", "Name", "Type", "Resource", "VPC", "Address", "Port", "Age"}
			if showLabels {
				headers = append(headers, "Labels")
			}
			table.Print(headers, body)
		}
		return nil
	},
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func init() {
	EndpointsCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&noHeader, NoHeaderKey, false, "Do not print the header")
	listCmd.Flags().StringVar(&listVpc, "vpc", "", "VPC of the endpoint")
	listCmd.Flags().BoolVar(&showExactTime, "exact-time", false, "Show exact time instead of relative time")
	listCmd.Flags().BoolVar(&showLabels, "show-labels", false, "Show labels")
	listCmd.Flags().StringVarP(&listLabelSelector, "selector", "l", "", "Label selector to filter endpoints (format: key1=value1,key2=value2)")

	_ = listCmd.RegisterFlagCompletionFunc("vpc", completeVPCID)
}

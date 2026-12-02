package machines

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var (
	createName             string
	createDescription      string
	createSubnet           string
	createMachineImage     string
	createMachineType      string
	createRootVolumeSize   int
	createRootVolumeType   string
	createCloudInit        string
	createCloudInitRef     string
	createDeleteProtection bool
	createState            string
	createAvailabilityZone string
	createSecurityGroups   []string
	createLabels           []string
	createAnnotations      []string
	createWait             bool
	createWaitTimeout      time.Duration
	createNoHeader         bool
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a machine",
	Long:  "Create a virtual machine instance.",
	Example: `tcloud compute machines create --name web-1 --subnet subnet-123 --machine-image ubuntu-24.04 --machine-type t4.small --root-volume-size 40 --root-volume-type block
tcloud compute machines create --name web-1 --subnet subnet-123 --machine-image img-123 --machine-type t4.small --root-volume-size 40 --root-volume-type block --wait`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if createName == "" {
			return fmt.Errorf("name is required")
		}
		if createSubnet == "" {
			return fmt.Errorf("subnet is required")
		}
		if createMachineImage == "" {
			return fmt.Errorf("machine-image is required")
		}
		if createMachineType == "" {
			return fmt.Errorf("machine-type is required")
		}
		if createRootVolumeSize <= 0 {
			return fmt.Errorf("root-volume-size must be greater than 0")
		}
		if createRootVolumeType == "" {
			return fmt.Errorf("root-volume-type is required")
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		machineImage, err := resolveMachineImage(cmd, client.IaaS(), createMachineImage)
		if err != nil {
			return err
		}

		volumeType, err := resolveVolumeType(cmd, client.IaaS(), createRootVolumeType)
		if err != nil {
			return err
		}

		req := iaas.CreateMachine{
			Name:                     createName,
			Description:              createDescription,
			Labels:                   shared.KeyValuePairsToMap(createLabels),
			Annotations:              shared.KeyValuePairsToMap(createAnnotations),
			Subnet:                   createSubnet,
			CloudInit:                createCloudInit,
			CloudInitRef:             createCloudInitRef,
			DeleteProtection:         createDeleteProtection,
			MachineImage:             machineImage,
			MachineType:              createMachineType,
			SecurityGroupAttachments: createSecurityGroups,
			RootVolume: iaas.CreateMachineVolume{
				VolumeTypeIdentity: volumeType,
				Size:               createRootVolumeSize,
				Labels:             iaas.Labels{},
				Annotations:        iaas.Annotations{},
			},
		}

		if createAvailabilityZone != "" {
			az := createAvailabilityZone
			req.AvailabilityZone = &az
		}
		if createState != "" {
			state := iaas.MachineState(createState)
			switch state {
			case iaas.MachineStateRunning, iaas.MachineStateStopped:
				req.State = &state
			default:
				return fmt.Errorf("state must be one of: running, stopped")
			}
		}

		machine, err := client.IaaS().CreateMachine(cmd.Context(), req)
		if err != nil {
			return fmt.Errorf("failed to create machine: %w", err)
		}

		if createWait {
			waitCtx, cancel, err := shared.WaitContext(cmd.Context(), createWaitTimeout)
			if err != nil {
				return err
			}
			defer cancel()

			fmt.Println("Waiting for machine to be ready...")
			for {
				machine, err = client.IaaS().GetMachine(waitCtx, machine.Identity)
				if err != nil {
					return fmt.Errorf("failed to get machine: %w", err)
				}
				status := machine.Status.Status
				if strings.EqualFold(status, string(iaas.MachineStateRunning)) || strings.EqualFold(status, string(iaas.MachineStateStopped)) {
					break
				}
				if strings.EqualFold(status, "failed") || strings.EqualFold(status, "error") {
					return fmt.Errorf("machine creation failed with status: %s", status)
				}
				select {
				case <-waitCtx.Done():
					return fmt.Errorf("timeout waiting for machine %s to be ready (current status: %s)", machine.Identity, status)
				case <-time.After(2 * time.Second):
				}
			}
			fmt.Println("Machine is ready")
		}

		machineTypeName := createMachineType
		if machine.MachineType != nil {
			machineTypeName = machine.MachineType.Name
		}
		body := [][]string{{
			machine.Identity,
			machine.Name,
			machine.Status.Status,
			machineTypeName,
			formattime.FormatTime(machine.CreatedAt.Local(), false),
		}}
		if createNoHeader {
			table.Print(nil, body)
		} else {
			table.Print([]string{"ID", "Name", "Status", "Type", "Age"}, body)
		}
		return nil
	},
}

func resolveMachineImage(cmd *cobra.Command, iaasClient *iaas.Client, ref string) (string, error) {
	images, err := iaasClient.ListMachineImages(cmd.Context(), &iaas.ListMachineImagesRequest{})
	if err != nil {
		return "", fmt.Errorf("failed to list machine images: %w", err)
	}
	for _, image := range images {
		if strings.EqualFold(image.Identity, ref) || strings.EqualFold(image.Slug, ref) || strings.EqualFold(image.Name, ref) {
			return image.Identity, nil
		}
	}
	return "", fmt.Errorf("machine image not found: %s", ref)
}

func resolveVolumeType(cmd *cobra.Command, iaasClient *iaas.Client, ref string) (string, error) {
	volumeTypes, err := iaasClient.ListVolumeTypes(cmd.Context(), &iaas.ListVolumeTypesRequest{})
	if err != nil {
		return "", fmt.Errorf("failed to list volume types: %w", err)
	}
	for _, volumeType := range volumeTypes {
		if strings.EqualFold(volumeType.Identity, ref) || strings.EqualFold(volumeType.Name, ref) {
			return volumeType.Identity, nil
		}
	}
	return "", fmt.Errorf("volume type not found: %s", ref)
}

func init() {
	MachinesCmd.AddCommand(createCmd)

	createCmd.Flags().BoolVar(&createNoHeader, NoHeaderKey, false, "Do not print the header")
	createCmd.Flags().StringVar(&createName, "name", "", "Name of the machine (required)")
	createCmd.Flags().StringVar(&createDescription, "description", "", "Description of the machine")
	createCmd.Flags().StringVar(&createSubnet, "subnet", "", "Subnet identity (required)")
	createCmd.Flags().StringVar(&createMachineImage, "machine-image", "", "Machine image identity, slug, or name (required)")
	createCmd.Flags().StringVar(&createMachineType, "machine-type", "", "Machine type identity, slug, or name (required)")
	createCmd.Flags().IntVar(&createRootVolumeSize, "root-volume-size", 0, "Root volume size in GB (required)")
	createCmd.Flags().StringVar(&createRootVolumeType, "root-volume-type", "", "Root volume type identity or name (required)")
	createCmd.Flags().StringVar(&createCloudInit, "cloud-init", "", "Cloud-init user data")
	createCmd.Flags().StringVar(&createCloudInitRef, "cloud-init-ref", "", "Cloud-init template identity")
	createCmd.Flags().BoolVar(&createDeleteProtection, "delete-protection", false, "Enable delete protection")
	createCmd.Flags().StringVar(&createState, "state", "", "Initial state (running or stopped)")
	createCmd.Flags().StringVar(&createAvailabilityZone, "availability-zone", "", "Availability zone slug")
	createCmd.Flags().StringSliceVar(&createSecurityGroups, "security-group", []string{}, "Security group identity (can be specified multiple times)")
	createCmd.Flags().StringSliceVar(&createLabels, "labels", []string{}, "Labels in key=value format (can be specified multiple times)")
	createCmd.Flags().StringSliceVar(&createAnnotations, "annotations", []string{}, "Annotations in key=value format (can be specified multiple times)")
	createCmd.Flags().BoolVar(&createWait, "wait", false, "Wait for the machine to become ready")
	createCmd.Flags().DurationVar(&createWaitTimeout, "wait-timeout", 20*time.Minute, "Maximum time to wait for the machine to become ready")

	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagRequired("subnet")
	_ = createCmd.MarkFlagRequired("machine-image")
	_ = createCmd.MarkFlagRequired("machine-type")
	_ = createCmd.MarkFlagRequired("root-volume-size")
	_ = createCmd.MarkFlagRequired("root-volume-type")

	_ = createCmd.RegisterFlagCompletionFunc("subnet", completion.CompleteSubnetID)
	_ = createCmd.RegisterFlagCompletionFunc("machine-type", completion.CompleteMachineType)
	_ = createCmd.RegisterFlagCompletionFunc("security-group", completion.CompleteSecurityGroupID)
	_ = createCmd.RegisterFlagCompletionFunc("state", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"running", "stopped"}, cobra.ShellCompDirectiveNoFileComp
	})
}

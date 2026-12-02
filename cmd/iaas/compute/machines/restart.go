package machines

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/iaas"
)

var restartWait bool

var restartCmd = &cobra.Command{
	Use:               "restart",
	Short:             "Restart a machine",
	Long:              "Restart a running machine.",
	Example:           "tcloud compute machines restart vm-123\ntcloud compute machines restart vm-123 --wait",
	Aliases:           []string{"reboot"},
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completion.CompleteMachineID,
	RunE: func(cmd *cobra.Command, args []string) error {
		thalassaClient, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		machineIdentity, err := getSelectedMachine(args)
		if err != nil {
			return err
		}

		iaasClient := thalassaClient.IaaS()
		machine, err := iaasClient.GetMachine(cmd.Context(), machineIdentity)
		if err != nil {
			return err
		}

		if err := iaasClient.MachineRestart(cmd.Context(), machine.Identity); err != nil {
			return fmt.Errorf("failed to restart machine: %w", err)
		}
		fmt.Println("Machine is restarting...")

		if !restartWait {
			return nil
		}

		for {
			machine, err = iaasClient.GetMachine(cmd.Context(), machine.Identity)
			if err != nil {
				return err
			}
			if machine.Status.Status == string(iaas.MachineStateRunning) {
				break
			}
			select {
			case <-cmd.Context().Done():
				return cmd.Context().Err()
			case <-time.After(1 * time.Second):
			}
		}
		fmt.Println("Machine restarted")
		return nil
	},
}

func init() {
	MachinesCmd.AddCommand(restartCmd)
	restartCmd.Flags().BoolVarP(&restartWait, "wait", "w", false, "Wait for the machine to return to running")
}

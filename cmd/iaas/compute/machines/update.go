package machines

import (
	"context"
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
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

var (
	updateInstanceType       string
	updateAvailabilityZone   string
	updateMachineWait        bool
	updateMachineWaitTimeout time.Duration
	updateMachineForce       bool
	updateWithReboot         bool
	updateNoReboot           bool
)

var updateCmd = &cobra.Command{
	Use:   "update [machine]",
	Short: "Update a virtual machine",
	Long: `Change the instance type or the availability zone of a virtual machine.

The instance type sets the number of vCPUs and the amount of memory. The availability zone selects the zone inside the region. Other settings stay the same.

After an instance type change, the virtual machine reboots by default so the guest picks up the new size.
The command waits until the reboot finishes and the machine is running again.
Use --no-reboot to skip the reboot. --wait waits until the update finishes when no reboot runs.`,
	Example: `tcloud compute machines update vm-123 --instance-type g2i.medium
tcloud compute machines update vm-123 --availability-zone nl-01b
tcloud compute machines update vm-123 --instance-type g2i.medium --no-reboot --wait
tcloud compute machines update vm-123 --instance-type g1i-large --availability-zone nl-01b
tcloud compute machines update vm-123 --availability-zone nl-01b --wait
tcloud compute machines update vm-123 --availability-zone nl-01b --force`,
	Aliases:           []string{"resize", "set-type"},
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completion.CompleteMachineID,
	RunE: func(cmd *cobra.Command, args []string) error {
		input := machineUpdateInput{
			InstanceTypeSet:     cmd.Flags().Changed("instance-type"),
			InstanceType:        updateInstanceType,
			AvailabilityZoneSet: cmd.Flags().Changed("availability-zone"),
			AvailabilityZone:    updateAvailabilityZone,
		}
		if err := validateMachineUpdateFlags(input, cmd.Flags().Changed("with-reboot"), updateWithReboot, updateNoReboot); err != nil {
			return err
		}

		client, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		machineIdentity, err := getSelectedMachine(args)
		if err != nil {
			return err
		}

		iaasClient := client.IaaS()
		machine, err := iaasClient.GetMachine(cmd.Context(), machineIdentity)
		if err != nil {
			if tcclient.IsNotFound(err) {
				return fmt.Errorf("machine not found: %s", machineIdentity)
			}
			return fmt.Errorf("failed to get machine: %w", err)
		}

		var categories []iaas.MachineTypeCategory
		if input.InstanceTypeSet && strings.TrimSpace(input.InstanceType) != "" {
			categories, err = iaasClient.ListMachineTypeCategories(cmd.Context())
			if err != nil {
				return fmt.Errorf("failed to list machine types: %w", err)
			}
		}
		plan, err := planMachineUpdate(categories, machine, input)
		if err != nil {
			return err
		}
		if plan.empty() {
			fmt.Println(describeUnchangedUpdate(machine, input))
			return nil
		}

		reboot := rebootAfterInstanceTypeChange(updateNoReboot, plan)
		proceed, err := shared.PromptDestructiveUnlessForce(updateMachineForce, machineUpdateSummary(machine, plan, reboot))
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		overrides, err := plan.overrides()
		if err != nil {
			return err
		}
		req, err := buildMachineUpdate(machine, overrides)
		if err != nil {
			return err
		}

		updated, err := iaasClient.UpdateMachine(cmd.Context(), machine.Identity, req)
		if err != nil {
			return fmt.Errorf("failed to update machine: %w", err)
		}

		updated, err = completeMachineUpdate(cmd.Context(), iaasClient, machine.Identity, plan, updated, machineUpdateFollowUp{
			Wait:        updateMachineWait,
			Reboot:      reboot,
			WaitTimeout: updateMachineWaitTimeout,
		})
		if err != nil {
			return err
		}

		printMachine(updated)
		return nil
	},
}

func init() {
	MachinesCmd.AddCommand(updateCmd)

	updateCmd.Flags().StringVar(&updateInstanceType, "instance-type", "", "Instance type identity, slug, or name")
	updateCmd.Flags().StringVar(&updateAvailabilityZone, "availability-zone", "", "Availability zone slug")
	updateCmd.Flags().BoolVarP(&updateMachineWait, "wait", "w", false, "Wait until the update is complete when no reboot runs. Reboots always wait until the machine is running again")
	updateCmd.Flags().DurationVar(&updateMachineWaitTimeout, "wait-timeout", 20*time.Minute, "Maximum time to wait for the update or the reboot to complete")
	updateCmd.Flags().BoolVar(&updateMachineForce, "force", false, "Skip the confirmation")
	updateCmd.Flags().BoolVar(&updateNoReboot, "no-reboot", false, "Do not reboot after the instance type change")
	updateCmd.Flags().BoolVar(&updateWithReboot, "with-reboot", false, "Deprecated: reboot is the default after an instance type change")
	_ = updateCmd.Flags().MarkDeprecated("with-reboot", "reboot is the default after an instance type change; use --no-reboot to skip it")

	_ = updateCmd.RegisterFlagCompletionFunc("instance-type", completion.CompleteMachineType)
}

type machineUpdateInput struct {
	InstanceTypeSet     bool
	InstanceType        string
	AvailabilityZoneSet bool
	AvailabilityZone    string
}

type machineUpdatePlan struct {
	MachineType      *iaas.MachineType
	AvailabilityZone *string
}

func (plan machineUpdatePlan) empty() bool {
	return plan.MachineType == nil && plan.AvailabilityZone == nil
}

func (plan machineUpdatePlan) overrides() (machineUpdateOverrides, error) {
	overrides := machineUpdateOverrides{AvailabilityZone: plan.AvailabilityZone}
	if plan.MachineType == nil {
		return overrides, nil
	}
	ref, err := machineTypeReference(*plan.MachineType)
	if err != nil {
		return machineUpdateOverrides{}, err
	}
	overrides.MachineType = &ref
	return overrides, nil
}

func (plan machineUpdatePlan) target() machineUpdateTarget {
	target := machineUpdateTarget{}
	if plan.MachineType != nil {
		machineType := *plan.MachineType
		target.MachineType = &machineType
	}
	if plan.AvailabilityZone != nil {
		target.AvailabilityZone = *plan.AvailabilityZone
	}
	return target
}

type machineUpdateOverrides struct {
	MachineType      *string
	AvailabilityZone *string
}

type machineUpdateTarget struct {
	MachineType      *iaas.MachineType
	AvailabilityZone string
}

func planMachineUpdate(categories []iaas.MachineTypeCategory, current *iaas.Machine, input machineUpdateInput) (machineUpdatePlan, error) {
	if current == nil {
		return machineUpdatePlan{}, fmt.Errorf("machine is required")
	}
	if !input.InstanceTypeSet && !input.AvailabilityZoneSet {
		return machineUpdatePlan{}, fmt.Errorf("set --instance-type, --availability-zone, or both")
	}

	var plan machineUpdatePlan
	if input.InstanceTypeSet {
		resolved, err := findMachineType(categories, input.InstanceType)
		if err != nil {
			return machineUpdatePlan{}, err
		}
		if !machineUsesType(current.MachineType, resolved) {
			plan.MachineType = &resolved
		}
	}
	if input.AvailabilityZoneSet {
		zone := strings.TrimSpace(input.AvailabilityZone)
		if zone == "" {
			return machineUpdatePlan{}, fmt.Errorf("availability zone is required")
		}
		if !sameAvailabilityZone(current.AvailabilityZone, zone) {
			plan.AvailabilityZone = &zone
		}
	}
	return plan, nil
}

func describeUnchangedUpdate(current *iaas.Machine, input machineUpdateInput) string {
	typeLabel := "-"
	zoneLabel := "-"
	if current != nil {
		typeLabel = machineTypeLabel(current.MachineType)
		zoneLabel = availabilityZoneLabel(current.AvailabilityZone)
	}
	switch {
	case input.InstanceTypeSet && input.AvailabilityZoneSet:
		return fmt.Sprintf("Machine is already using instance type %s in availability zone %s", typeLabel, zoneLabel)
	case input.AvailabilityZoneSet:
		return fmt.Sprintf("Machine is already in availability zone %s", zoneLabel)
	default:
		return fmt.Sprintf("Machine is already using instance type %s", typeLabel)
	}
}

func validateMachineUpdateFlags(input machineUpdateInput, withRebootChanged, withReboot, noReboot bool) error {
	if withRebootChanged && withReboot && noReboot {
		return fmt.Errorf("--with-reboot and --no-reboot cannot be used together")
	}
	if withRebootChanged && withReboot && !input.InstanceTypeSet {
		return fmt.Errorf("--with-reboot requires --instance-type")
	}
	if noReboot && !input.InstanceTypeSet {
		return fmt.Errorf("--no-reboot requires --instance-type")
	}
	return nil
}

func rebootAfterInstanceTypeChange(noReboot bool, plan machineUpdatePlan) bool {
	return plan.MachineType != nil && !noReboot
}

type machineUpdateFollowUp struct {
	Wait        bool
	Reboot      bool
	WaitTimeout time.Duration
}

func completeMachineUpdate(ctx context.Context, client *iaas.Client, identity string, plan machineUpdatePlan, updated *iaas.Machine, follow machineUpdateFollowUp) (*iaas.Machine, error) {
	if client == nil {
		return nil, fmt.Errorf("client is required")
	}
	if strings.TrimSpace(identity) == "" {
		return nil, fmt.Errorf("machine is required")
	}

	if follow.Wait || follow.Reboot {
		waited, err := waitForUpdateToFinish(ctx, client, identity, plan, follow.WaitTimeout)
		if err != nil {
			return nil, err
		}
		updated = waited
	}
	if !follow.Reboot {
		return updated, nil
	}

	if err := client.MachineRestart(ctx, identity); err != nil {
		return nil, fmt.Errorf("failed to restart machine: %w", err)
	}
	fmt.Println("Machine is restarting...")

	restarted, err := waitForRebootToFinish(ctx, client, identity, follow.WaitTimeout)
	if err != nil {
		return nil, err
	}
	return restarted, nil
}

func waitForUpdateToFinish(ctx context.Context, client *iaas.Client, identity string, plan machineUpdatePlan, timeout time.Duration) (*iaas.Machine, error) {
	waitCtx, cancel, err := shared.WaitContext(ctx, timeout)
	if err != nil {
		return nil, err
	}
	defer cancel()

	fmt.Println("Waiting for the machine update to finish...")
	updated, err := waitForMachineUpdate(waitCtx, client, identity, plan.target())
	if err != nil {
		return nil, err
	}
	fmt.Println("Machine update finished")
	return updated, nil
}

func waitForRebootToFinish(ctx context.Context, client *iaas.Client, identity string, timeout time.Duration) (*iaas.Machine, error) {
	waitCtx, cancel, err := shared.WaitContext(ctx, timeout)
	if err != nil {
		return nil, err
	}
	defer cancel()

	fmt.Println("Waiting for the machine reboot to finish...")
	updated, err := waitForMachineRestart(waitCtx, client, identity)
	if err != nil {
		return nil, err
	}
	fmt.Println("Machine restarted")
	return updated, nil
}

func machineUpdateSummary(current *iaas.Machine, plan machineUpdatePlan, reboot bool) string {
	var summary strings.Builder
	name := ""
	identity := ""
	if current != nil {
		name = current.Name
		identity = current.Identity
	}
	fmt.Fprintf(&summary, "Change %s (%s)?\n", name, identity)
	if plan.MachineType != nil {
		fmt.Fprintf(&summary, "Instance type: %s to %s.\n", machineTypeLabel(currentMachineType(current)), machineTypeLabel(plan.MachineType))
	}
	if plan.AvailabilityZone != nil {
		fmt.Fprintf(&summary, "Availability zone: %s to %s.\n", availabilityZoneLabel(currentAvailabilityZone(current)), *plan.AvailabilityZone)
	}
	if plan.MachineType != nil {
		if reboot {
			fmt.Fprintf(&summary, "The virtual machine will reboot after the instance type change.\n")
		} else {
			fmt.Fprintf(&summary, "The virtual machine will not reboot.\n")
		}
	}
	return summary.String()
}

func currentMachineType(current *iaas.Machine) *iaas.MachineType {
	if current == nil {
		return nil
	}
	return current.MachineType
}

func currentAvailabilityZone(current *iaas.Machine) *string {
	if current == nil {
		return nil
	}
	return current.AvailabilityZone
}

// buildMachineUpdate copies the current machine into an update request.
// The update call replaces stored machine fields, so omitted values are filled from the current machine.
func buildMachineUpdate(current *iaas.Machine, overrides machineUpdateOverrides) (iaas.UpdateMachine, error) {
	if current == nil {
		return iaas.UpdateMachine{}, fmt.Errorf("machine is required")
	}

	description := ""
	if current.Description != nil {
		description = *current.Description
	}

	req := iaas.UpdateMachine{
		Name:                     current.Name,
		Description:              description,
		Labels:                   cloneStringMap(current.Labels),
		Annotations:              cloneStringMap(current.Annotations),
		DeleteProtection:         new(current.DeleteProtection),
		SecurityGroupAttachments: securityGroupIdentities(current),
		State:                    stableMachineState(current),
	}
	if current.Subnet != nil && current.Subnet.Identity != "" {
		subnet := current.Subnet.Identity
		req.Subnet = &subnet
	}

	machineType, err := machineTypeForUpdate(current, overrides.MachineType)
	if err != nil {
		return iaas.UpdateMachine{}, err
	}
	if machineType != "" {
		req.MachineType = &machineType
	}
	zone, err := availabilityZoneForUpdate(current, overrides.AvailabilityZone)
	if err != nil {
		return iaas.UpdateMachine{}, err
	}
	if zone != "" {
		req.AvailabilityZone = &zone
	}
	return req, nil
}

func machineTypeForUpdate(current *iaas.Machine, override *string) (string, error) {
	if override != nil {
		machineType := strings.TrimSpace(*override)
		if machineType == "" {
			return "", fmt.Errorf("instance type is required")
		}
		return machineType, nil
	}
	if current == nil || current.MachineType == nil {
		return "", nil
	}
	ref, err := machineTypeReference(*current.MachineType)
	if err != nil {
		return "", nil
	}
	return ref, nil
}

func availabilityZoneForUpdate(current *iaas.Machine, override *string) (string, error) {
	if override != nil {
		zone := strings.TrimSpace(*override)
		if zone == "" {
			return "", fmt.Errorf("availability zone is required")
		}
		return zone, nil
	}
	if current == nil || current.AvailabilityZone == nil {
		return "", nil
	}
	return strings.TrimSpace(*current.AvailabilityZone), nil
}

func findMachineType(categories []iaas.MachineTypeCategory, ref string) (iaas.MachineType, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return iaas.MachineType{}, fmt.Errorf("instance type is required")
	}
	for _, category := range categories {
		for _, machineType := range category.MachineTypes {
			if machineTypeMatches(&machineType, ref) {
				return machineType, nil
			}
		}
	}
	return iaas.MachineType{}, fmt.Errorf("instance type not found: %s", ref)
}

func machineTypeMatches(machineType *iaas.MachineType, ref string) bool {
	if machineType == nil {
		return false
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return false
	}
	if machineType.Identity != "" && strings.EqualFold(machineType.Identity, ref) {
		return true
	}
	if machineType.Name != "" && strings.EqualFold(machineType.Name, ref) {
		return true
	}
	return machineType.Slug != "" && strings.EqualFold(machineType.Slug, ref)
}

func machineUsesType(current *iaas.MachineType, next iaas.MachineType) bool {
	if current == nil {
		return false
	}
	if current.Identity != "" && next.Identity != "" && strings.EqualFold(current.Identity, next.Identity) {
		return true
	}
	if current.Name != "" && next.Name != "" && strings.EqualFold(current.Name, next.Name) {
		return true
	}
	return current.Slug != "" && next.Slug != "" && strings.EqualFold(current.Slug, next.Slug)
}

func machineTypeReference(machineType iaas.MachineType) (string, error) {
	if machineType.Identity != "" {
		return machineType.Identity, nil
	}
	if machineType.Name != "" {
		return machineType.Name, nil
	}
	if machineType.Slug != "" {
		return machineType.Slug, nil
	}
	return "", fmt.Errorf("instance type has no identity")
}

func machineTypeLabel(machineType *iaas.MachineType) string {
	if machineType == nil {
		return "-"
	}
	if machineType.Name != "" {
		return machineType.Name
	}
	if machineType.Slug != "" {
		return machineType.Slug
	}
	if machineType.Identity != "" {
		return machineType.Identity
	}
	return "-"
}

func stableMachineState(current *iaas.Machine) *iaas.MachineState {
	if current == nil {
		return nil
	}
	candidates := []string{string(current.State), current.Status.Status}
	for _, candidate := range candidates {
		switch iaas.MachineState(strings.ToLower(strings.TrimSpace(candidate))) {
		case iaas.MachineStateRunning:
			state := iaas.MachineStateRunning
			return &state
		case iaas.MachineStateStopped:
			state := iaas.MachineStateStopped
			return &state
		}
	}
	return nil
}

func securityGroupIdentities(current *iaas.Machine) []string {
	if current == nil {
		return nil
	}
	if ids := nonEmptyStrings(current.SecurityGroupAttachments); len(ids) > 0 {
		return ids
	}
	ids := make([]string, 0, len(current.SecurityGroups))
	for _, group := range current.SecurityGroups {
		if group.Identity == "" {
			continue
		}
		ids = append(ids, group.Identity)
	}
	if len(ids) == 0 {
		return nil
	}
	return ids
}

func sameAvailabilityZone(current *string, next string) bool {
	next = strings.TrimSpace(next)
	if current == nil || next == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(*current), next)
}

func availabilityZoneLabel(zone *string) string {
	if zone == nil || strings.TrimSpace(*zone) == "" {
		return "-"
	}
	return strings.TrimSpace(*zone)
}

func machineUpdateSettled(machine *iaas.Machine, target machineUpdateTarget) bool {
	if machine == nil {
		return false
	}
	if target.MachineType != nil && !machineUsesType(machine.MachineType, *target.MachineType) {
		return false
	}
	if target.AvailabilityZone != "" && !sameAvailabilityZone(machine.AvailabilityZone, target.AvailabilityZone) {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(machine.Status.Status)) {
	case string(iaas.MachineStateRunning), string(iaas.MachineStateStopped):
		return true
	default:
		return false
	}
}

func machineUpdateFailed(machine *iaas.Machine) error {
	if machine == nil {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(machine.Status.Status)) {
	case "failed", "error":
		if message := strings.TrimSpace(machine.Status.StatusMessage); message != "" {
			return fmt.Errorf("machine update failed: %s (%s)", machine.Status.Status, message)
		}
		return fmt.Errorf("machine update failed with status: %s", machine.Status.Status)
	default:
		return nil
	}
}

func waitForMachineUpdate(ctx context.Context, client *iaas.Client, identity string, target machineUpdateTarget) (*iaas.Machine, error) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastStatus := ""
	for {
		machine, err := client.GetMachine(ctx, identity)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("timeout waiting for machine %s to finish the update (current status: %s): %w", identity, lastStatus, ctx.Err())
			}
			return nil, fmt.Errorf("failed to get machine: %w", err)
		}
		lastStatus = machine.Status.Status
		if err := machineUpdateFailed(machine); err != nil {
			return nil, err
		}
		if machineUpdateSettled(machine, target) {
			return machine, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for machine %s to finish the update (current status: %s)", identity, lastStatus)
		case <-ticker.C:
		}
	}
}

func machineStatusIsRunning(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), string(iaas.MachineStateRunning))
}

// machineRestartProgress tracks reboot completion. The machine must leave running
// (stopping, stopped, starting, or another non-running status) before running again.
func machineRestartProgress(leftRunning bool, status string) (bool, bool) {
	if !machineStatusIsRunning(status) {
		return true, false
	}
	if leftRunning {
		return true, true
	}
	return false, false
}

func waitForMachineRestart(ctx context.Context, client *iaas.Client, identity string) (*iaas.Machine, error) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	leftRunning := false
	lastStatus := ""
	for {
		machine, err := client.GetMachine(ctx, identity)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("timeout waiting for machine %s to finish the reboot (current status: %s): %w", identity, lastStatus, ctx.Err())
			}
			return nil, fmt.Errorf("failed to get machine: %w", err)
		}
		lastStatus = machine.Status.Status
		if err := machineUpdateFailed(machine); err != nil {
			return nil, err
		}
		nextLeftRunning, settled := machineRestartProgress(leftRunning, machine.Status.Status)
		leftRunning = nextLeftRunning
		if settled {
			return machine, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for machine %s to finish the reboot (current status: %s)", identity, lastStatus)
		case <-ticker.C:
		}
	}
}

func printMachine(machine *iaas.Machine) {
	if machine == nil {
		return
	}
	body := [][]string{{
		machine.Identity,
		machine.Name,
		machine.Status.Status,
		machineTypeLabel(machine.MachineType),
		availabilityZoneLabel(machine.AvailabilityZone),
		formattime.FormatTime(machine.CreatedAt.Local(), false),
	}}
	table.Print([]string{"ID", "Name", "Status", "Type", "Zone", "Age"}, body)
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func nonEmptyStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value == "" {
			continue
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

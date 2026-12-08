package machines

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thalassa-cloud/client-go/iaas"
)

func TestBuildMachineUpdate(t *testing.T) {
	description := "web server"
	zone := " nl-01a "
	running := iaas.MachineStateRunning

	tests := []struct {
		name         string
		current      *iaas.Machine
		machineType  *string
		zoneOverride *string
		wantErr      string
		assertReq    func(t *testing.T, current *iaas.Machine, req iaas.UpdateMachine)
	}{
		{
			name:        "nil machine",
			machineType: stringPtr("mt-medium"),
			wantErr:     "machine is required",
		},
		{
			name:        "empty instance type",
			current:     &iaas.Machine{Name: "web-1"},
			machineType: stringPtr("  "),
			wantErr:     "instance type is required",
		},
		{
			name:         "empty availability zone",
			current:      &iaas.Machine{Name: "web-1"},
			zoneOverride: stringPtr("  "),
			wantErr:      "availability zone is required",
		},
		{
			name: "copies current settings and sets the machine type",
			current: &iaas.Machine{
				Name:                     "web-1",
				Description:              &description,
				Labels:                   iaas.Labels{"env": "prod"},
				Annotations:              iaas.Annotations{"owner": "platform"},
				Subnet:                   &iaas.Subnet{Identity: "subnet-1"},
				AvailabilityZone:         &zone,
				DeleteProtection:         true,
				State:                    running,
				SecurityGroupAttachments: []string{"sg-1", "", "sg-2"},
			},
			machineType: stringPtr(" mt-medium "),
			assertReq: func(t *testing.T, current *iaas.Machine, req iaas.UpdateMachine) {
				assert.Equal(t, "web-1", req.Name)
				assert.Equal(t, description, req.Description)
				assert.Equal(t, iaas.Labels{"env": "prod"}, req.Labels)
				assert.Equal(t, iaas.Annotations{"owner": "platform"}, req.Annotations)
				require.NotNil(t, req.Subnet)
				assert.Equal(t, "subnet-1", *req.Subnet)
				require.NotNil(t, req.AvailabilityZone)
				assert.Equal(t, "nl-01a", *req.AvailabilityZone)
				require.NotNil(t, req.DeleteProtection)
				assert.True(t, *req.DeleteProtection)
				require.NotNil(t, req.MachineType)
				assert.Equal(t, "mt-medium", *req.MachineType)
				require.NotNil(t, req.State)
				assert.Equal(t, iaas.MachineStateRunning, *req.State)
				assert.Equal(t, []string{"sg-1", "sg-2"}, req.SecurityGroupAttachments)

				req.Labels["env"] = "changed"
				assert.Equal(t, "prod", current.Labels["env"])
				*req.State = iaas.MachineStateStopped
				assert.Equal(t, running, current.State)
				*req.AvailabilityZone = "other"
				assert.Equal(t, zone, *current.AvailabilityZone)
			},
		},
		{
			name: "uses security group objects when attachments are empty",
			current: &iaas.Machine{
				Name: "web-1",
				SecurityGroups: []iaas.SecurityGroup{
					{Identity: "sg-9"},
					{Identity: ""},
				},
				Status: iaas.ResourceStatus{Status: "Stopped"},
			},
			machineType: stringPtr("mt-small"),
			assertReq: func(t *testing.T, _ *iaas.Machine, req iaas.UpdateMachine) {
				assert.Equal(t, []string{"sg-9"}, req.SecurityGroupAttachments)
				require.NotNil(t, req.State)
				assert.Equal(t, iaas.MachineStateStopped, *req.State)
				assert.Nil(t, req.Subnet)
				assert.Nil(t, req.AvailabilityZone)
				assert.Empty(t, req.Description)
				require.NotNil(t, req.DeleteProtection)
				assert.False(t, *req.DeleteProtection)
			},
		},
		{
			name: "leaves transitional state unset",
			current: &iaas.Machine{
				Name:   "web-1",
				State:  iaas.MachineStateDeleting,
				Status: iaas.ResourceStatus{Status: "updating"},
			},
			machineType: stringPtr("mt-small"),
			assertReq: func(t *testing.T, _ *iaas.Machine, req iaas.UpdateMachine) {
				assert.Nil(t, req.State)
				assert.Nil(t, req.SecurityGroupAttachments)
			},
		},
		{
			name: "sets the availability zone and keeps the current instance type",
			current: &iaas.Machine{
				Name:             "web-1",
				MachineType:      &iaas.MachineType{Identity: "mt-1", Name: "t4.small"},
				AvailabilityZone: &zone,
			},
			zoneOverride: stringPtr(" nl-01b "),
			assertReq: func(t *testing.T, current *iaas.Machine, req iaas.UpdateMachine) {
				require.NotNil(t, req.MachineType)
				assert.Equal(t, "mt-1", *req.MachineType)
				require.NotNil(t, req.AvailabilityZone)
				assert.Equal(t, "nl-01b", *req.AvailabilityZone)
				*req.AvailabilityZone = "other"
				assert.Equal(t, zone, *current.AvailabilityZone)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := buildMachineUpdate(tt.current, machineUpdateOverrides{
				MachineType:      tt.machineType,
				AvailabilityZone: tt.zoneOverride,
			})
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			tt.assertReq(t, tt.current, req)
		})
	}
}

func TestFindMachineType(t *testing.T) {
	categories := []iaas.MachineTypeCategory{{
		Name: "general",
		MachineTypes: []iaas.MachineType{
			{Identity: "mt-1", Name: "t4.small", Slug: "t4-small"},
			{Identity: "mt-2", Name: "t4.medium", Slug: "t4-medium"},
		},
	}}

	tests := []struct {
		name    string
		ref     string
		want    string
		wantErr string
	}{
		{name: "empty", ref: " ", wantErr: "instance type is required"},
		{name: "missing", ref: "t4.large", wantErr: "instance type not found: t4.large"},
		{name: "identity", ref: "mt-2", want: "mt-2"},
		{name: "name", ref: "T4.Small", want: "mt-1"},
		{name: "slug", ref: "t4-medium", want: "mt-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findMachineType(categories, tt.ref)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Identity)
		})
	}
}

func TestMachineUsesType(t *testing.T) {
	next := iaas.MachineType{Identity: "mt-1", Name: "t4.small", Slug: "t4-small"}

	tests := []struct {
		name    string
		current *iaas.MachineType
		want    bool
	}{
		{name: "nil", current: nil, want: false},
		{name: "identity", current: &iaas.MachineType{Identity: "MT-1"}, want: true},
		{name: "name", current: &iaas.MachineType{Name: "T4.SMALL"}, want: true},
		{name: "slug", current: &iaas.MachineType{Slug: "t4-small"}, want: true},
		{name: "different", current: &iaas.MachineType{Identity: "mt-9", Name: "t4.large", Slug: "t4-large"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, machineUsesType(tt.current, next))
		})
	}
}

func TestMachineTypeReference(t *testing.T) {
	tests := []struct {
		name        string
		machineType iaas.MachineType
		want        string
		wantErr     string
	}{
		{name: "identity", machineType: iaas.MachineType{Identity: "mt-1", Name: "t4.small", Slug: "t4-small"}, want: "mt-1"},
		{name: "name", machineType: iaas.MachineType{Name: "t4.small", Slug: "t4-small"}, want: "t4.small"},
		{name: "slug", machineType: iaas.MachineType{Slug: "t4-small"}, want: "t4-small"},
		{name: "empty", wantErr: "instance type has no identity"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := machineTypeReference(tt.machineType)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMachineUpdateStatus(t *testing.T) {
	want := iaas.MachineType{Identity: "mt-2", Name: "t4.medium"}
	target := machineUpdateTarget{MachineType: &want}
	zone := "nl-01b"

	settled := []iaas.Machine{
		{MachineType: &want, Status: iaas.ResourceStatus{Status: "running"}},
		{MachineType: &iaas.MachineType{Name: "T4.MEDIUM"}, Status: iaas.ResourceStatus{Status: "Stopped"}},
	}
	for _, machine := range settled {
		assert.True(t, machineUpdateSettled(&machine, target))
		assert.NoError(t, machineUpdateFailed(&machine))
	}

	pending := &iaas.Machine{MachineType: &want, Status: iaas.ResourceStatus{Status: "updating"}}
	assert.False(t, machineUpdateSettled(pending, target))
	assert.NoError(t, machineUpdateFailed(pending))

	wrongType := &iaas.Machine{MachineType: &iaas.MachineType{Identity: "mt-1"}, Status: iaas.ResourceStatus{Status: "running"}}
	assert.False(t, machineUpdateSettled(wrongType, target))

	moved := &iaas.Machine{
		MachineType:      &want,
		AvailabilityZone: &zone,
		Status:           iaas.ResourceStatus{Status: "running"},
	}
	assert.True(t, machineUpdateSettled(moved, machineUpdateTarget{MachineType: &want, AvailabilityZone: "NL-01B"}))
	assert.False(t, machineUpdateSettled(moved, machineUpdateTarget{AvailabilityZone: "nl-01a"}))
	assert.True(t, machineUpdateSettled(moved, machineUpdateTarget{AvailabilityZone: "nl-01b"}))

	failed := &iaas.Machine{Status: iaas.ResourceStatus{Status: "failed", StatusMessage: " capacity exceeded "}}
	require.EqualError(t, machineUpdateFailed(failed), "machine update failed: failed (capacity exceeded)")

	errored := &iaas.Machine{Status: iaas.ResourceStatus{Status: "error"}}
	require.EqualError(t, machineUpdateFailed(errored), "machine update failed with status: error")
	assert.NoError(t, machineUpdateFailed(nil))
	assert.False(t, machineUpdateSettled(nil, target))
}

func TestPlanMachineUpdate(t *testing.T) {
	currentZone := "nl-01a"
	current := &iaas.Machine{
		Name:             "web-1",
		Identity:         "vm-123",
		MachineType:      &iaas.MachineType{Identity: "mt-1", Name: "t4.small", Slug: "t4-small"},
		AvailabilityZone: &currentZone,
	}
	categories := []iaas.MachineTypeCategory{{
		MachineTypes: []iaas.MachineType{
			{Identity: "mt-1", Name: "t4.small", Slug: "t4-small"},
			{Identity: "mt-2", Name: "t4.medium", Slug: "t4-medium"},
		},
	}}

	tests := []struct {
		name     string
		current  *iaas.Machine
		input    machineUpdateInput
		wantErr  string
		wantType string
		wantZone string
		message  string
	}{
		{
			name:    "nil machine",
			input:   machineUpdateInput{InstanceTypeSet: true, InstanceType: "t4.medium"},
			wantErr: "machine is required",
		},
		{
			name:    "no changes requested",
			current: current,
			wantErr: "set --instance-type, --availability-zone, or both",
		},
		{
			name:    "unknown instance type",
			current: current,
			input:   machineUpdateInput{InstanceTypeSet: true, InstanceType: "t4.large"},
			wantErr: "instance type not found: t4.large",
		},
		{
			name:    "blank availability zone",
			current: current,
			input:   machineUpdateInput{AvailabilityZoneSet: true, AvailabilityZone: " "},
			wantErr: "availability zone is required",
		},
		{
			name:     "changes the instance type",
			current:  current,
			input:    machineUpdateInput{InstanceTypeSet: true, InstanceType: "t4.medium"},
			wantType: "mt-2",
		},
		{
			name:     "changes the availability zone",
			current:  current,
			input:    machineUpdateInput{AvailabilityZoneSet: true, AvailabilityZone: " nl-01b "},
			wantZone: "nl-01b",
		},
		{
			name:     "changes both",
			current:  current,
			input:    machineUpdateInput{InstanceTypeSet: true, InstanceType: "mt-2", AvailabilityZoneSet: true, AvailabilityZone: "nl-01b"},
			wantType: "mt-2",
			wantZone: "nl-01b",
		},
		{
			name:    "instance type is already set",
			current: current,
			input:   machineUpdateInput{InstanceTypeSet: true, InstanceType: "T4.SMALL"},
			message: "Machine is already using instance type t4.small",
		},
		{
			name:    "availability zone is already set",
			current: current,
			input:   machineUpdateInput{AvailabilityZoneSet: true, AvailabilityZone: "NL-01A"},
			message: "Machine is already in availability zone nl-01a",
		},
		{
			name:    "both values are already set",
			current: current,
			input:   machineUpdateInput{InstanceTypeSet: true, InstanceType: "mt-1", AvailabilityZoneSet: true, AvailabilityZone: "nl-01a"},
			message: "Machine is already using instance type t4.small in availability zone nl-01a",
		},
		{
			name:     "keeps a new zone when the instance type is unchanged",
			current:  current,
			input:    machineUpdateInput{InstanceTypeSet: true, InstanceType: "t4.small", AvailabilityZoneSet: true, AvailabilityZone: "nl-01c"},
			wantZone: "nl-01c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := planMachineUpdate(categories, tt.current, tt.input)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			if tt.message != "" {
				assert.True(t, plan.empty())
				assert.Equal(t, tt.message, describeUnchangedUpdate(tt.current, tt.input))
				return
			}
			assert.False(t, plan.empty())
			if tt.wantType == "" {
				assert.Nil(t, plan.MachineType)
			} else {
				require.NotNil(t, plan.MachineType)
				assert.Equal(t, tt.wantType, plan.MachineType.Identity)
			}
			if tt.wantZone == "" {
				assert.Nil(t, plan.AvailabilityZone)
			} else {
				require.NotNil(t, plan.AvailabilityZone)
				assert.Equal(t, tt.wantZone, *plan.AvailabilityZone)
			}
		})
	}
}

func stringPtr(value string) *string {
	return &value
}

func TestValidateMachineUpdateFlags(t *testing.T) {
	tests := []struct {
		name              string
		input             machineUpdateInput
		withRebootChanged bool
		withReboot        bool
		noReboot          bool
		wantErr           string
	}{
		{
			name:              "deprecated reboot requires an instance type",
			withRebootChanged: true,
			withReboot:        true,
			wantErr:           "--with-reboot requires --instance-type",
		},
		{
			name:              "deprecated reboot with an instance type",
			input:             machineUpdateInput{InstanceTypeSet: true, InstanceType: "g2i.medium"},
			withRebootChanged: true,
			withReboot:        true,
		},
		{
			name:     "no reboot requires an instance type",
			noReboot: true,
			wantErr:  "--no-reboot requires --instance-type",
		},
		{
			name:              "reboot flags conflict",
			input:             machineUpdateInput{InstanceTypeSet: true, InstanceType: "g2i.medium"},
			withRebootChanged: true,
			withReboot:        true,
			noReboot:          true,
			wantErr:           "--with-reboot and --no-reboot cannot be used together",
		},
		{
			name:     "no reboot with an instance type",
			input:    machineUpdateInput{InstanceTypeSet: true, InstanceType: "g2i.medium"},
			noReboot: true,
		},
		{
			name:  "availability zone without reboot flags",
			input: machineUpdateInput{AvailabilityZoneSet: true, AvailabilityZone: "nl-01b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMachineUpdateFlags(tt.input, tt.withRebootChanged, tt.withReboot, tt.noReboot)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestRebootAfterInstanceTypeChange(t *testing.T) {
	machineType := iaas.MachineType{Identity: "mt-2", Name: "g2i.medium"}
	zone := "nl-01b"

	tests := []struct {
		name     string
		noReboot bool
		plan     machineUpdatePlan
		want     bool
	}{
		{name: "new instance type", plan: machineUpdatePlan{MachineType: &machineType}, want: true},
		{name: "instance type and zone", plan: machineUpdatePlan{MachineType: &machineType, AvailabilityZone: &zone}, want: true},
		{name: "zone only", plan: machineUpdatePlan{AvailabilityZone: &zone}, want: false},
		{name: "no reboot", noReboot: true, plan: machineUpdatePlan{MachineType: &machineType}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, rebootAfterInstanceTypeChange(tt.noReboot, tt.plan))
		})
	}
}

func TestMachineUpdateSummaryRebootMessage(t *testing.T) {
	machineType := iaas.MachineType{Name: "pgp-2xlarge"}
	current := &iaas.Machine{
		Name:        "worker-1",
		Identity:    "vm-123",
		MachineType: &iaas.MachineType{Name: "pgp-xlarge"},
	}

	withReboot := machineUpdateSummary(current, machineUpdatePlan{MachineType: &machineType}, true)
	assert.Contains(t, withReboot, "The virtual machine will reboot after the instance type change.")

	withoutReboot := machineUpdateSummary(current, machineUpdatePlan{MachineType: &machineType}, false)
	assert.Contains(t, withoutReboot, "The virtual machine will not reboot.")

	zoneOnly := machineUpdateSummary(current, machineUpdatePlan{AvailabilityZone: stringPtr("nl-01b")}, false)
	assert.NotContains(t, zoneOnly, "reboot")
}

func TestMachineRestartProgress(t *testing.T) {
	tests := []struct {
		name        string
		leftRunning bool
		status      string
		wantLeft    bool
		wantSettled bool
	}{
		{name: "still running before reboot observed", leftRunning: false, status: "Running", wantLeft: false, wantSettled: false},
		{name: "stopping", leftRunning: false, status: "stopping", wantLeft: true, wantSettled: false},
		{name: "stopped", leftRunning: false, status: "stopped", wantLeft: true, wantSettled: false},
		{name: "starting", leftRunning: true, status: "starting", wantLeft: true, wantSettled: false},
		{name: "running after leaving", leftRunning: true, status: "running", wantLeft: true, wantSettled: true},
		{name: "running after Stopping", leftRunning: true, status: "Running", wantLeft: true, wantSettled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLeft, gotSettled := machineRestartProgress(tt.leftRunning, tt.status)
			assert.Equal(t, tt.wantLeft, gotLeft)
			assert.Equal(t, tt.wantSettled, gotSettled)
		})
	}
}

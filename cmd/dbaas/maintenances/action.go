package maintenances

import (
	"context"
	"fmt"
	"time"

	"github.com/thalassa-cloud/cli/internal/formattime"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/table"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
	"github.com/thalassa-cloud/client-go/dbaas"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
)

type maintenanceActionFunc func(ctx context.Context, client *dbaas.Client, clusterIdentity, maintenanceIdentity string) (*dbaas.DbClusterScheduledMaintenance, error)

func runMaintenanceAction(
	ctx context.Context,
	clusterIdentity, maintenanceIdentity, confirmMsg, failureMsg string,
	force, noHeader bool,
	extraHeader string,
	extraValue func(*dbaas.DbClusterScheduledMaintenance) string,
	action maintenanceActionFunc,
) error {
	client, err := thalassaclient.GetThalassaClient()
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	proceed, err := shared.PromptDestructiveUnlessForce(force, confirmMsg)
	if err != nil {
		return err
	}
	if !proceed {
		return nil
	}

	maintenance, err := action(ctx, client.DBaaS(), clusterIdentity, maintenanceIdentity)
	if err != nil {
		if tcclient.IsNotFound(err) {
			return fmt.Errorf("maintenance not found: %s", maintenanceIdentity)
		}
		return fmt.Errorf("%s: %w", failureMsg, err)
	}

	body := [][]string{{
		maintenance.Identity,
		string(maintenance.Type),
		string(maintenance.Status),
		formattime.FormatTime(maintenance.ScheduledAt.Local(), true),
		extraValue(maintenance),
	}}
	if noHeader {
		table.Print(nil, body)
	} else {
		table.Print([]string{"ID", "Type", "Status", "Scheduled", extraHeader}, body)
	}
	return nil
}

func formatOptionalTime(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return formattime.FormatTime(t.Local(), true)
}

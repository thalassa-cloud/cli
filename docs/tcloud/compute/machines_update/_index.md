---
linkTitle: "tcloud compute machines update"
title: "compute machines update"
slug: tcloud_compute_machines_update
url: /docs/tcloud/compute/machines_update/
weight: 9987
cascade:
  type: docs
---
## tcloud compute machines update

Update a virtual machine

### Synopsis

Change the instance type or the availability zone of a virtual machine.

The instance type sets the number of vCPUs and the amount of memory. The availability zone selects the zone inside the region. Other settings stay the same.

After an instance type change, the virtual machine reboots by default so the guest picks up the new size. The command waits until the reboot finishes and the machine is running again. Use --no-reboot to skip the reboot. --wait waits until the update finishes when no reboot runs.

```
tcloud compute machines update [machine] [flags]
```

### Examples

```
tcloud compute machines update vm-123 --instance-type g2i.medium
tcloud compute machines update vm-123 --availability-zone nl-01b
tcloud compute machines update vm-123 --instance-type g2i.medium --no-reboot --wait
tcloud compute machines update vm-123 --instance-type g1i-large --availability-zone nl-01b
tcloud compute machines update vm-123 --availability-zone nl-01b --wait
tcloud compute machines update vm-123 --availability-zone nl-01b --force
```

### Options

```
      --availability-zone string   Availability zone slug
      --force                      Skip the confirmation
  -h, --help                       help for update
      --instance-type string       Instance type identity, slug, or name
      --no-reboot                  Do not reboot after the instance type change
  -w, --wait                       Wait until the update is complete when no reboot runs. Reboots always wait until the machine is running again
      --wait-timeout duration      Maximum time to wait for the update or the reboot to complete (default 20m0s)
```

### Options inherited from parent commands

```
      --access-token string    Access Token authentication (overrides context)
      --api string             API endpoint (overrides context)
      --client-id string       OIDC client ID for OIDC authentication (overrides context)
      --client-secret string   OIDC client secret for OIDC authentication (overrides context)
  -c, --context string         Context name
      --debug                  Debug mode
      --ignore-dir-config      Ignore directory-local .thalassa defaults
  -O, --organisation string    Organisation slug or identity (overrides context)
  -P, --project string         Project identity (overrides context; slug is resolved to identity; use "root" for organisation scope)
      --token string           Personal access token (overrides context)
```

### SEE ALSO

* [tcloud compute machines](/docs/tcloud/compute/machines/)	 - Manage virtual machine instances

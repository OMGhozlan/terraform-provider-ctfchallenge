---
page_title: "ctfchallenge_service Resource - ctfchallenge"
subcategory: "Atlas"
description: |-
  Manage a state-only simulated application service.
---

# ctfchallenge_service (Resource)

Creates a service with a simulated endpoint and status. No actual service, network membership, DNS record or traffic is provisioned. Use resource and data source references to express real Terraform dependencies.

## Example Usage

```terraform
resource "ctfchallenge_network" "core" {
  name = "atlas"
  cidr = "10.20.0.0/24"
}

data "ctfchallenge_image" "base" {
  family = "linux"
}

resource "ctfchallenge_service" "api" {
  name       = "atlas-api"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = 2
  port {
    number   = 443
    protocol = "tcp"
  }
}

output "endpoint" {
  value = ctfchallenge_service.api.endpoint
}
```

## Schema

### Required

- `name` (String) Non-empty service name.
- `network_id` (String) Non-empty network identifier; changing it forces replacement.
- `image_id` (String) Non-empty image identifier; changing it forces replacement.

### Optional

- `replicas` (Number) Integer from 1 to 20; defaults to 1.
- `enabled` (Boolean) Defaults to `true`.
- `tags` (Map of String) Infrastructure labels.
- `port` (Block List) Zero or more ingress entries, in order. See below.

### Nested schema for `port`

- `number` (Number, required) Integer from 1 to 65535.
- `protocol` (String, optional) `tcp` or `udp`; defaults to `tcp`.

### Read-Only

- `id` (String) Generated `svc-` identifier; preserved for in-place updates.
- `region` (String) Provider region.
- `endpoint` (String) Fictional URL `https://<name>.<region>.invalid`; name changes recompute it.
- `status` (String) `ready` if enabled, otherwise `disabled`.

## Lifecycle and import

Changes to name, replicas, enabled, tags or ports update in place. Network and image changes force replacement. Import is not implemented for services. The provider does not query a shared inventory or verify that an arbitrary non-empty ID identifies an existing network/image; Atlas grading checks intended relationships.

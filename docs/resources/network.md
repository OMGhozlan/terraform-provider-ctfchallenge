---
page_title: "ctfchallenge_network Resource - ctfchallenge"
subcategory: "Atlas"
description: |-
  Manage a state-only simulated network.
---

# ctfchallenge_network (Resource)

Creates a simulated network in the configured provider region. No network or external API is created. Names are not globally unique.

## Example Usage

```terraform
resource "ctfchallenge_network" "core" {
  name = "atlas"
  cidr = "10.20.0.0/24"
  tags = { environment = "dev" }
}

output "network_id" {
  value = ctfchallenge_network.core.id
}
```

## Schema

### Required

- `name` (String) Non-empty human-readable name. Updates in place.
- `cidr` (String) Valid IPv4 or IPv6 CIDR as accepted by Go's `net.ParseCIDR`. Changing it forces replacement.

### Optional

- `tags` (Map of String) Infrastructure labels. Updates in place.

### Read-Only

- `id` (String) Generated `net-` identifier, preserved for in-place updates.
- `region` (String) Provider configuration region (`core` or `edge`).

## Import

Only the deterministic core fixture `net-legacy-catalog` is importable. It has name `legacy-catalog`, CIDR `10.90.0.0/24`, and empty tags. With the default core provider:

```terraform
resource "ctfchallenge_network" "legacy" {
  name = "legacy-catalog"
  cidr = "10.90.0.0/24"
  tags = {}
}

import {
  to = ctfchallenge_network.legacy
  id = "net-legacy-catalog"
}
```

For Mission 17, grade the live import plan **before** applying. The fixture is not an actual remote network. Mission 18 uses a `removed` block with `destroy = false` to hand off state ownership.

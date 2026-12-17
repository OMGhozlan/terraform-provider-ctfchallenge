---
page_title: "ctfchallenge_image Data Source - ctfchallenge"
subcategory: "Atlas"
description: |-
  Look up a deterministic regional image.
---

# ctfchallenge_image (Data Source)

Returns a deterministic image ID and version without contacting an external API.

## Example Usage

```terraform
data "ctfchallenge_image" "base" {
  family  = "linux"
  channel = "stable"
}

output "image_id" {
  value = data.ctfchallenge_image.base.id
}
```

Use the `provider` meta-argument with a configured alias to look up an image in another region.

## Schema

### Required

- `family` (String) `linux` or `windows`.

### Optional

- `channel` (String) `stable` (default) or `canary`.

### Read-Only

- `id` (String) `img-<region>-<family>-<channel>`.
- `region` (String) Provider region.
- `version` (String) `1.0` for stable, `2.0` for canary.

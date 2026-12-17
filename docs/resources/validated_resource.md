---
page_title: "ctfchallenge_validated_resource Resource - ctfchallenge"
subcategory: "Legacy"
description: |-
  Classic synthetic validation fixture.
---

# ctfchallenge_validated_resource (Resource)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Returns computed values for demonstrations of Terraform preconditions and postconditions. The provider's `validated` and `solved` values depend only on whether `required_value` is non-empty. The `validation_rules` block is self-reported metadata, not a native lifecycle rule.

## Example Usage

```terraform
resource "ctfchallenge_validated_resource" "example" {
  name           = "example"
  required_value = "synthetic"

  lifecycle {
    postcondition {
      condition     = self.validated
      error_message = "Expected a non-empty required value."
    }
  }
}
```

## Schema

### Required

- `name` (String) Resource name.
- `required_value` (String) Value used for the synthetic validation.

### Optional

- `optional_value` (String) Defaults to empty string; not used in validation.
- `validation_rules` (Block List, at most one) `has_precondition`, `has_postcondition`, `validates_input`, `validates_output` (optional Booleans, default `false`).

### Read-Only

- `id` (String) Synthetic identifier.
- `computed_id` (String) Generated identifier; legacy update may regenerate it.
- `state` (String) `active`.
- `validated` (Boolean) Non-empty value check.
- `solved` (Boolean) Same as `validated`.
- `validation_timestamp` (String) UTC RFC3339 timestamp.
- `quality_score` (Number) Ten times the byte length of `required_value`, not a bounded score.

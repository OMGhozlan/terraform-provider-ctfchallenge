---
page_title: "ctfchallenge_validation_helper Data Source - ctfchallenge"
subcategory: "Legacy"
description: |-
  Read a classic synthetic validation result.
---

# ctfchallenge_validation_helper (Data Source)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Returns fixed synthetic validation values, not an assessment of an actual resource. It does not query infrastructure.

## Example Usage

```terraform
data "ctfchallenge_validation_helper" "example" {
  resource_id     = "synthetic-id"
  validation_type = "strict"
}

output "score" {
  value = data.ctfchallenge_validation_helper.example.validation_score
}
```

## Schema

### Required

- `resource_id` (String) Synthetic resource identifier.

### Optional

- `validation_type` (String) Defaults to `basic` (score 85). `strict` returns 90, `comprehensive` returns 95. Other values use the basic result.

### Read-Only

- `id` (String) Synthetic validation identifier.
- `is_valid` (Boolean) Always `true`.
- `validation_score` (Number) Fixed score based on type.
- `status` (String) Always `passed`.
- `recommendations` (List of String) Static suggestions.

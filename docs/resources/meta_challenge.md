---
page_title: "ctfchallenge_meta_challenge Resource - ctfchallenge"
subcategory: "Legacy"
description: |-
  Classic self-reported meta-argument challenge.
---

# ctfchallenge_meta_challenge (Resource)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Checks only the presence of specific submitted configuration keys. It does not inspect Terraform meta-arguments or the dependency graph. Use Atlas Missions 05–10 and 14 for real meta-argument exercises.

## Example Usage

```terraform
resource "ctfchallenge_meta_challenge" "example" {
  challenge_type = "for_each"
  configuration = {
    foreach_type = "set"
    difficulties = "beginner,intermediate,advanced"
  }
}

output "success" {
  value = ctfchallenge_meta_challenge.example.success
}
```

## Schema

### Required

- `challenge_type` (String) `count`, `for_each`, `depends_on`, or `lifecycle`. Changing it forces replacement; unknown types yield `success = false`.
- `configuration` (Map of String) Self-reported proof. Required keys by type: `count_value` and `resource_ids`; `foreach_type` and `difficulties`; `dependency_chain_length` and `resource_chain`; `uses_create_before_destroy` and `ignore_changes`, respectively. Key values are not behaviorally validated.

### Optional

- `hints_used` (Number) Defaults to 0. Informational, no scoring enforcement.
- `metadata` (Block List, at most one) Optional self-reported `meta_arguments_used` (List of String), `resource_count` (Number), `complexity_score` (Number), `notes` (String).

### Read-Only

- `id` (String) Attempt identifier.
- `validation_result` (String) Result message; check `success` for the boolean outcome.
- `success` (Boolean) Whether the key-presence check passed.

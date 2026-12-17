---
page_title: "ctfchallenge_hint Data Source - ctfchallenge"
subcategory: "Legacy"
description: |-
  Read a classic hint with an advisory point cost.
---

# ctfchallenge_hint (Data Source)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Legacy hint levels range from 0 to 2. The `cost` is nominal (10, 20 or 30 points); no score is deducted or persisted. Atlas hints are free and accessed using `ctf hint <mission-id> [1|2]`.

## Example Usage

```terraform
data "ctfchallenge_hint" "example" {
  challenge_id = "terraform_basics"
  level        = 0
}

output "hint" {
  value = data.ctfchallenge_hint.example.hint
}
```

## Schema

### Required

- `challenge_id` (String) Classic challenge ID.

### Optional

- `level` (Number) Integer 0–2; defaults to 0. Other levels cause a read error.

### Read-Only

- `id` (String) Hint identifier.
- `hint` (String) Hint text.
- `cost` (Number) Advisory legacy cost, not a deduction.

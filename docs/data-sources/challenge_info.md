---
page_title: "ctfchallenge_challenge_info Data Source - ctfchallenge"
subcategory: "Legacy"
description: |-
  Read details about a classic challenge.
---

# ctfchallenge_challenge_info (Data Source)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Queries the classic catalogue for one challenge. It does not grade a solution or reveal a flag.

## Example Usage

```terraform
data "ctfchallenge_challenge_info" "example" {
  challenge_id = "terraform_basics"
}

output "name" {
  value = data.ctfchallenge_challenge_info.example.name
}
```

## Schema

### Required

- `challenge_id` (String) Classic challenge ID. Unknown IDs return an error.

### Read-Only

- `id` (String) Challenge ID.
- `name` (String) Challenge name.
- `description` (String) Challenge description.
- `points` (Number) Nominal available points.
- `difficulty` (String) Difficulty label.
- `category` (String) Category label.

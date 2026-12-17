---
page_title: "ctfchallenge_list Data Source - ctfchallenge"
subcategory: "Legacy"
description: |-
  List the classic challenge catalogue.
---

# ctfchallenge_list (Data Source)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Lists legacy challenges, ordered by their IDs. Filters match the stored values exactly. The catalogue is separate from the Atlas mission list; totals are calculated from matching entries.

## Example Usage

```terraform
data "ctfchallenge_list" "beginner" {
  difficulty = "beginner"
}

output "challenges" {
  value = data.ctfchallenge_list.beginner.challenges
}
```

## Schema

### Optional

- `difficulty` (String) Exact difficulty filter; empty means all.
- `category` (String) Exact category filter; empty means all.

### Read-Only

- `id` (String) Query identifier.
- `challenges` (List of Object) Objects containing `id`, `name`, `description`, `points`, `difficulty` and `category`.
- `total_points` (Number) Sum of listed challenge values, not points earned.

---
page_title: "ctfchallenge_missions Data Source - ctfchallenge"
subcategory: "Atlas"
description: |-
  Read the ordered Atlas mission catalogue.
---

# ctfchallenge_missions (Data Source)

Lists the complete ordered catalogue (18 missions, 4,675 points). No flags, remote scoreboard or progress records are returned.

## Example Usage

```terraform
data "ctfchallenge_missions" "all" {}

output "mission_titles" {
  value = [for mission in data.ctfchallenge_missions.all.missions : mission.title]
}

output "total_points" {
  value = data.ctfchallenge_missions.all.total_points
}
```

## Schema

There are no configurable arguments.

### Read-Only

- `id` (String) Catalogue identifier (`atlas-v2`).
- `total_points` (Number) Sum of all mission point values.
- `missions` (List of Object) Ordered mission records.

### Nested schema for `missions`

- `mission_id` (String) Mission ID.
- `title` (String) Mission title.
- `goal` (String) Learning objective.
- `mode` (String) `applied` or `transition`.
- `tasks` (List of String) Required tasks.
- `topics` (List of String) Terraform concepts.
- `hints` (List of String) Two free hints.
- `prerequisites` (List of String) Recommended prior mission IDs.
- `points` (Number) Points available.

Use `ctf list` or `ctf progress` to inspect the catalogue and your score without altering Terraform configuration.

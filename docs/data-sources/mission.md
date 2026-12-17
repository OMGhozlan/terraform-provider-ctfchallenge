---
page_title: "ctfchallenge_mission Data Source - ctfchallenge"
subcategory: "Atlas"
description: |-
  Read an individual Atlas mission.
---

# ctfchallenge_mission (Data Source)

Read one mission from the embedded catalogue. This does not grade submissions or track progress.

## Example Usage

```terraform
data "ctfchallenge_mission" "first" {
  mission_id = "01"
}

output "tasks" {
  value = data.ctfchallenge_mission.first.tasks
}
```

## Schema

### Required

- `mission_id` (String) Two-character mission ID (`01` through `18`). Unknown IDs return an error.

### Read-Only

- `id` (String) Mission ID.
- `title` (String) Mission title.
- `goal` (String) Learning objective.
- `mode` (String) `applied` or `transition`.
- `tasks` (List of String) Required tasks.
- `topics` (List of String) Terraform concepts.
- `hints` (List of String) Two free hints.
- `prerequisites` (List of String) Recommended prior mission IDs.
- `points` (Number) Points available.

For flags, run the matching provider executable with `ctf grade <mission-id>` from the workshop. Grade `applied` missions after applying and `transition` missions before applying.

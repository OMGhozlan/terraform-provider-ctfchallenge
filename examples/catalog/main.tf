data "ctfchallenge_missions" "all" {}

output "mission_ids" {
  value = [for m in data.ctfchallenge_missions.all.missions : m.mission_id]
}

output "total_points" {
  value = data.ctfchallenge_missions.all.total_points
}

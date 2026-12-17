resource "ctfchallenge_network" "core" {
  name = local.prefix
  cidr = "10.20.0.0/24"
  tags = local.common_tags
}

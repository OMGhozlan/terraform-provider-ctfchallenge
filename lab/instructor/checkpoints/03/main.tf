resource "ctfchallenge_network" "core" {
  name = local.prefix
  cidr = "10.20.0.0/24"
  tags = local.common_tags
}

data "ctfchallenge_image" "base" {
  family  = "linux"
  channel = "stable"
}

resource "ctfchallenge_service" "api" {
  name       = "${local.prefix}-api"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = 2
  tags       = local.common_tags
}

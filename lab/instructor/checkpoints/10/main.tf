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
  tags       = local.api_tags

  dynamic "port" {
    for_each = local.allowed_ports
    content {
      number   = port.value
      protocol = "tcp"
    }
  }
}

resource "ctfchallenge_service" "worker" {
  count      = var.worker_count
  name       = "${local.prefix}-worker-${count.index + 1}"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = 1
  tags       = local.common_tags
}

resource "ctfchallenge_service" "workload" {
  for_each   = var.workloads
  name       = "${local.prefix}-${each.key}"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = each.value.replicas
  tags       = local.common_tags
}

resource "ctfchallenge_service" "debug" {
  count      = var.enable_debug ? 1 : 0
  name       = "${local.prefix}-debug"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  tags       = local.common_tags
}

resource "ctfchallenge_service" "audit" {
  name       = "${local.prefix}-audit"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  tags       = local.common_tags

  depends_on = [ctfchallenge_service.api]
}

resource "ctfchallenge_network" "edge" {
  provider = ctfchallenge.edge
  name     = "${local.prefix}-edge"
  cidr     = "10.30.0.0/24"
  tags     = local.common_tags
}

data "ctfchallenge_image" "edge" {
  provider = ctfchallenge.edge
  family   = "linux"
  channel  = "stable"
}

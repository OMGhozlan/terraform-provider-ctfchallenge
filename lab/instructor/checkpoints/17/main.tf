resource "ctfchallenge_network" "core" {
  name = local.prefix
  cidr = "10.20.0.0/24"
  tags = local.common_tags

  lifecycle {
    prevent_destroy = true
  }
}

data "ctfchallenge_image" "base" {
  family  = "linux"
  channel = var.release_channel

  lifecycle {
    postcondition {
      condition     = self.region == "core"
      error_message = "The base image must come from the core catalog."
    }
  }
}

resource "ctfchallenge_service" "api" {
  name       = "${local.prefix}-api"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = var.api_replicas
  tags       = local.api_tags

  dynamic "port" {
    for_each = local.allowed_ports
    content {
      number   = port.value
      protocol = "tcp"
    }
  }

  lifecycle {
    create_before_destroy = true
    ignore_changes        = [tags]
    replace_triggered_by  = [terraform_data.rollout]

    precondition {
      condition     = var.api_replicas >= 2
      error_message = "The API needs at least two replicas."
    }
    postcondition {
      condition     = self.status == "ready"
      error_message = "The API must be ready."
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

resource "ctfchallenge_service" "telemetry" {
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

check "no_debug" {
  assert {
    condition     = !var.enable_debug
    error_message = "Debug services should be disabled in the baseline."
  }
}

module "edge_worker" {
  source = "./modules/service"
  providers = {
    ctfchallenge = ctfchallenge.edge
  }
  name       = "${local.prefix}-edge-worker"
  network_id = ctfchallenge_network.edge.id
  image_id   = data.ctfchallenge_image.edge.id
  replicas   = 2
}

resource "terraform_data" "rollout" {
  triggers_replace = var.rollout_marker
}

moved {
  from = ctfchallenge_service.audit
  to   = ctfchallenge_service.telemetry
}

resource "ctfchallenge_network" "legacy" {
  name = "legacy-catalog"
  cidr = "10.90.0.0/24"
  tags = {}
}

import {
  to = ctfchallenge_network.legacy
  id = "net-legacy-catalog"
}

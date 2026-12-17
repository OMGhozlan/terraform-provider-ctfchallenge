locals {
  prefix      = "${var.project}-${var.environment}"
  common_tags = {
    environment = var.environment
    project     = var.project
  }
}

locals {
  allowed_ports    = [for p in var.port_candidates : p if p != 22]
  api_tags         = merge(local.common_tags, { role = "api", owner = var.api_owner })
  effective_owner = coalesce(var.owner, "platform")
}

locals {
  release_manifest = templatefile("${path.module}/manifest.tftpl", {
    name   = local.prefix
    region = "core"
  })
}

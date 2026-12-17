locals {
  prefix      = "${var.project}-${var.environment}"
  common_tags = {
    environment = var.environment
    project     = var.project
  }
}

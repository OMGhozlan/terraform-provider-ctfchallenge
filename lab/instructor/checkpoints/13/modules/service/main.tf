resource "ctfchallenge_service" "this" {
  name       = var.name
  network_id = var.network_id
  image_id   = var.image_id
  replicas   = var.replicas
}

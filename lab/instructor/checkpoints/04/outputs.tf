output "network_id" {
  value = ctfchallenge_network.core.id
}

output "api_endpoint" {
  value = ctfchallenge_service.api.endpoint
}

output "allowed_ports" {
  value = local.allowed_ports
}

output "effective_owner" {
  value = local.effective_owner
}

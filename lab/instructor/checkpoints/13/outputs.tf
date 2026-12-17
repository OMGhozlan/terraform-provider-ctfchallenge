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

output "worker_endpoints" {
  value = ctfchallenge_service.worker[*].endpoint

  precondition {
    condition     = length(ctfchallenge_service.worker) >= 1
    error_message = "At least one worker must exist."
  }
}

output "workload_endpoints" {
  value = { for key, svc in ctfchallenge_service.workload : key => svc.endpoint }
}

output "debug_endpoint" {
  value = try(ctfchallenge_service.debug[0].endpoint, null)
}

output "edge_endpoint" {
  value = module.edge_worker.endpoint
}

output "release_manifest" {
  value = local.release_manifest
}

output "manifest_digest" {
  value = sha256(local.release_manifest)
}

output "training_token" {
  value     = var.training_token
  sensitive = true
}

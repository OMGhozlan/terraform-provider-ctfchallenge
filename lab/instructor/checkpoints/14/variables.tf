variable "project" {
  type    = string
  default = "atlas"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "port_candidates" {
  type    = list(number)
  default = [80, 443, 8080, 22]
}

variable "owner" {
  type     = string
  default  = null
  nullable = true
}

variable "worker_count" {
  type    = number
  default = 3

  validation {
    condition     = var.worker_count >= 1 && var.worker_count <= 5
    error_message = "Worker count must be between 1 and 5."
  }
}

variable "workloads" {
  type = map(object({ replicas = number }))
  default = {
    frontend = { replicas = 2 }
    metrics  = { replicas = 1 }
  }
}

variable "enable_debug" {
  type    = bool
  default = false
}

variable "api_replicas" {
  type    = number
  default = 2
}

variable "training_token" {
  type      = string
  default   = "training-token-only"
  sensitive = true
}

variable "release_channel" {
  type    = string
  default = "stable"
}

variable "api_owner" {
  type    = string
  default = "ops"
}

variable "rollout_marker" {
  type    = string
  default = "v1"
}

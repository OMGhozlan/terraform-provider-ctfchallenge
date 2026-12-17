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

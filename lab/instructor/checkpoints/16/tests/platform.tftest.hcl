run "default_capacity" {
  command = plan

  assert {
    condition     = ctfchallenge_service.api.replicas == 2
    error_message = "Default API capacity must be two replicas."
  }
}

run "invalid_worker_count" {
  command = plan

  variables {
    worker_count = 6
  }

  expect_failures = [var.worker_count]
}

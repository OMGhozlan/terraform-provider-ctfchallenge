# Atlas learner mission book

Use one workshop directory and build the configuration incrementally. For missions 01–15: format, validate, review plan, apply, grade. For missions 16–18: grade before apply; then apply and inspect state. Required names/inputs are specified to make grading deterministic; file layout and expressions can otherwise vary, subject to the targeted learning construct. Use `ctf hint <id> 1` or `2` for hints. All resources are simulations. Use the matching release companion (`ctf version`); initialize again at Mission 12 using the same mirror or Registry method you started with.

## 01 — Boot the Atlas platform (100 points)

Provision the first network and learn the Terraform edit/plan/apply/output cycle.

**Tasks**

1. In main.tf declare resource ctfchallenge_network.core. Set name to "atlas", cidr to "10.20.0.0/24".
2. Expose its provider-generated id with root output network_id. Do not invent an ID.
3. Run fmt, validate, plan, apply and inspect state list and output.

**Topics:** terraform and required_providers blocks, resource blocks, labels, arguments, literals, computed attributes and output, init, fmt, validate, plan, apply, state list.

**Grade:** after applying the baseline.

## 02 — Parameterize the environment (125 points)

Make the network reusable between environments without changing the HCL.

**Tasks**

1. Declare typed string variables project (default "atlas") and environment (default "dev"). Create locals prefix (project + hyphen + environment) and common_tags (map containing environment and project).
2. Update the core network name using local.prefix and tags using local.common_tags. Keep the CIDR and network_id output.
3. Use a template/interpolation for prefix. Try terraform plan -var="environment=qa" without applying; the grader also probes this.

**Topics:** variable, locals, types, defaults, string interpolation, map/object literals, variable precedence and -var overrides.

**Grade:** after applying the baseline.

## 03 — Find an image and deploy the API (150 points)

Use a data source to discover the current image and let references create dependencies.

**Tasks**

1. Declare data.ctfchallenge_image.base with family "linux" and channel "stable" (default is also stable).
2. Create ctfchallenge_service.api named <prefix>-api; use network_id from the core network and image_id from the image data source. Set replicas to 2 and tags to local.common_tags.
3. Output api_endpoint from the service endpoint. Inspect terraform graph; do not add redundant depends_on.

**Topics:** data blocks and attributes, implicit dependency graph, computed vs known values, resource references.

**Grade:** after applying the baseline.

## 04 — Design the port policy (175 points)

Transform typed collections and express a simple security policy.

**Tasks**

1. Declare port_candidates as list(number), default [80, 443, 8080, 22]. Define local.allowed_ports using a filtered for expression that excludes port 22. Output allowed_ports.
2. Define local.api_tags by merging common_tags with role = "api" and owner = "ops" using merge; use it for the API tags.
3. Declare optional string input owner (default null, nullable). Set local.effective_owner to coalesce(var.owner, "platform"). Output effective_owner. Experiment with terraform console, indexing and type conversions.

**Topics:** list, object/map, null, nullable, for expressions and filters, comparison, function calls, coalesce, merge, console.

**Grade:** after applying the baseline.

## 05 — Scale the worker pool (200 points)

Use count for a homogeneous pool whose instances have numeric addresses.

**Tasks**

1. Add number variable worker_count with default 3. Create ctfchallenge_service.worker using count = var.worker_count; use count.index in names <prefix>-worker-1, -2, -3.
2. Use the same core network and base image, replicas = 1. Output worker_endpoints with a splat expression over the workers.
3. Observe the plan when worker_count is 2; do not apply the alternate plan.

**Topics:** count, count.index, arithmetic and string templates, splat expressions, index-based instance addresses.

**Grade:** after applying the baseline.

## 06 — Deploy keyed workloads (225 points)

Use stable keys rather than positional indexes for heterogeneous services.

**Tasks**

1. Declare workloads as map(object({ replicas = number })) with default frontend = {replicas=2}, metrics = {replicas=1}.
2. Create ctfchallenge_service.workload using for_each = var.workloads; use each.key for <prefix>-<key> names and each.value.replicas for sizing. Reuse the core network and base image.
3. Output workload_endpoints as a map from workload key to its endpoint using a for expression.

**Topics:** map(object(...)), for_each, each.key, each.value, map for expressions, keyed addresses and sets as alternative for_each input.

**Grade:** after applying the baseline.

## 07 — Enable a debug service only when needed (225 points)

Express an optional resource and safely access an absent instance.

**Tasks**

1. Declare enable_debug as bool default false. Create ctfchallenge_service.debug with count based on a conditional expression: one if enabled, zero otherwise. Name it <prefix>-debug and use the core network and base image.
2. Output debug_endpoint using try on the first debug instance endpoint with null as fallback. Leave debug disabled in the baseline.
3. Plan with enable_debug=true and verify one instance is proposed.

**Topics:** bool, conditional expression, count = 0, index access, try, null, known-before-apply requirement.

**Grade:** after applying the baseline.

## 08 — Generate service ingress (250 points)

Use dynamic nested blocks rather than repeating provider block syntax.

**Tasks**

1. Extend ctfchallenge_service.api using a dynamic "port" block iterating over local.allowed_ports.
2. Generate a port block per number with protocol "tcp" and number from the iterator. Do not create extra service resources.
3. Keep the port policy from mission 04.

**Topics:** dynamic blocks, for_each iterator, content, nested blocks vs list arguments, iterator scope.

**Grade:** after applying the baseline.

## 09 — Sequence audit initialization (250 points)

Declare an operational dependency where there is no data dependency.

**Tasks**

1. Create ctfchallenge_service.audit named <prefix>-audit on the same network and image.
2. The audit service must start after API initialization, even though it does not consume API attributes. Add depends_on = [ctfchallenge_service.api].
3. Keep the API-to-network and API-to-image dependencies implicit.

**Topics:** depends_on, hidden operational dependencies, graph ordering.

**Grade:** after applying the baseline.

## 10 — Expand to the edge region (275 points)

Use alternate provider configurations in the same root module.

**Tasks**

1. Define a second provider ctfchallenge with alias "edge" and region "edge"; retain the default core provider.
2. Create ctfchallenge_network.edge named <prefix>-edge, CIDR "10.30.0.0/24"; select the edge provider with the provider meta-argument.
3. Lookup data.ctfchallenge_image.edge for linux stable using the edge alias.

**Topics:** provider configuration, alias, provider meta-argument, provider requirements vs configurations, data source provider selection.

**Grade:** after applying the baseline.

## 11 — Enforce platform contracts (325 points)

Use Terraform validation at the right boundary and distinguish errors from warnings.

**Tasks**

1. Add validation to worker_count: inclusive 1..5; give a meaningful error message. Add number input api_replicas default 2 and bind api.replicas to it.
2. On API lifecycle add a precondition requiring api_replicas >= 2 and a postcondition requiring self.status == "ready". Use descriptive error messages.
3. Add data.ctfchallenge_image.base lifecycle postcondition requiring self.region == "core". Add precondition to worker_endpoints output requiring at least one worker.
4. Add check "no_debug" with assert condition !var.enable_debug and a warning message. The grader probes invalid worker_count, invalid api_replicas and the warning.

**Topics:** variable validation, lifecycle precondition/postcondition, self, output precondition, data postcondition, check/assert, blocking error vs non-blocking warning.

**Grade:** after applying the baseline.

## 12 — Extract a reusable service module (350 points)

Package a service into a typed interface and deploy it through the edge provider.

**Tasks**

1. Create modules/service with its own required_providers (same source), no provider block, typed name/network_id/image_id/replicas inputs and a ctfchallenge_service.this resource referencing them. Expose endpoint output.
2. In root call module.edge_worker with source "./modules/service", passing name <prefix>-edge-worker, network_id from edge network, image_id from edge catalog, replicas 2. Map ctfchallenge = ctfchallenge.edge through providers.
3. Expose edge_endpoint from module.edge_worker.endpoint. Re-run init after adding the module.

**Topics:** module source, inputs, outputs, provider inheritance, providers map, required_providers in child, module addresses.

**Grade:** after applying the baseline.

## 13 — Publish a deployment manifest (350 points)

Generate useful configuration and expose a synthetic credential safely in CLI output.

**Tasks**

1. Create manifest.tftpl rendering the prefix and region on separate lines as name=<prefix> and region=core (end with newline).
2. Define local.release_manifest using templatefile with path.module and variables name = local.prefix, region = "core". Output release_manifest and manifest_digest = sha256(local.release_manifest).
3. Declare synthetic training_token string default "training-token-only", sensitive = true; output training_token with sensitive = true, referencing the variable. Never use a real secret.
4. Explore jsonencode/jsondecode and file functions in console; sensitive redacts display, not the underlying local state.

**Topics:** templates, templatefile, path.module, file functions, sha256, encoding functions, sensitive, output contracts and state sensitivity.

**Grade:** after applying the baseline.

## 14 — Control infrastructure lifecycle (400 points)

Practice replacements and protection using real Terraform planning.

**Tasks**

1. Declare release_channel (string default "stable") and wire it into the base image channel. Declare api_owner (string default "ops") and include owner in api tags.
2. Add create_before_destroy = true and ignore_changes = [tags] to API lifecycle, preserving conditions from mission 11. Add terraform_data.rollout with triggers_replace = var.rollout_marker (string default "v1"); add replace_triggered_by = [terraform_data.rollout] to API lifecycle.
3. Add prevent_destroy = true to the core network lifecycle. Grade after apply; the grader plans canary, changed owner, rollout marker and destroy without applying them.
4. For final cleanup only, remove prevent_destroy and review a destroy plan.

**Topics:** lifecycle: create_before_destroy, ignore_changes, prevent_destroy, replace_triggered_by, ForceNew, replacement order, terraform_data, plan-only experiments.

**Grade:** after applying the baseline.

## 15 — Test the platform (375 points)

Make regression tests part of the Terraform development workflow.

**Tasks**

1. Create tests/platform.tftest.hcl with run "default_capacity" (command = plan) asserting ctfchallenge_service.api.replicas == 2.
2. Add run "invalid_worker_count" (command = plan) setting worker_count = 6 in variables and expect_failures = [var.worker_count].
3. Run terraform test. The grader inspects the test syntax and runs this test file; the normal applied workspace is not modified.

**Topics:** terraform test, run, command, assert, variables and expect_failures, plan-based tests.

**Grade:** after applying the baseline.

## 16 — Refactor without recreating (300 points)

Rename audit to telemetry without changing the existing infrastructure identity.

**Tasks**

1. BEFORE applying: rename ctfchallenge_service.audit to ctfchallenge_service.telemetry, retaining name and all settings and dependencies.
2. Add a moved block with from = ctfchallenge_service.audit and to = ctfchallenge_service.telemetry.
3. Grade BEFORE apply. The grader requires the prior audit address and a live plan showing previous_address and no-op. Then apply and inspect terraform state list/show.

**Topics:** state addresses, moved blocks, refactoring, plan previous_address, state show and list.

**Grade:** before apply; apply after passing.

## 17 — Adopt an existing network (300 points)

Practice declarative import from a deterministic simulated external inventory fixture.

**Tasks**

1. Add ctfchallenge_network.legacy with name "legacy-catalog" and cidr "10.90.0.0/24" using the default provider.
2. Add import { to = ctfchallenge_network.legacy; id = "net-legacy-catalog" } as a multiline block. The provider supports exactly this synthetic import fixture.
3. Grade BEFORE apply; the grader checks Terraform planned an import of this ID, not a create. Then apply and inspect state.

**Topics:** import block, resource configuration, state adoption vs creation, provider importer.

**Grade:** before apply; apply after passing.

## 18 — Hand off infrastructure without destroying it (300 points)

Remove a resource from Terraform management while preserving the simulated remote object.

**Tasks**

1. After applying mission 17, remove the legacy resource block and its import block.
2. Add removed { from = ctfchallenge_network.legacy; lifecycle { destroy = false } } in multiline HCL.
3. Grade BEFORE apply; the grader checks a forget action for the previously managed legacy network. Apply, then confirm it is absent from state. This is a state-only simulation of handoff.

**Topics:** removed block, lifecycle destroy=false, forget vs delete, state ownership, handoff and cleanup.

**Grade:** before apply; apply after passing.


---
page_title: "Atlas Terraform language coverage"
subcategory: "Learning"
description: |-
  Curriculum alignment and optional practice topics for the Atlas lab.
---

# Language coverage

The core program targets Terraform >= 1.7 (for `removed` blocks and the native test framework), with provider SDK v2 retained from the original repository. The language documentation includes features requiring later Terraform versions and provider protocol/framework capabilities. The CI matrix targets 1.7.5, 1.14.0, 1.15.6 and 1.17.1; see the repository workflow for the current matrix. The curriculum baseline remains 1.7. The curriculum teaches **Terraform fundamentals and core declarative workflows**, not every individual built-in function or every HCP feature.

| Official language area | Scored mission(s) | Evidence / limitation |
|---|---|---|
| Files, block labels, attributes, resource addresses, required providers | 01 | Applied resource and actual reference; format/init/validate taught; no mandated split beyond starter |
| Variables, defaults, type constraints, locals, outputs | 02, 04–07, 11–13 | Actual AST and values, input override probes |
| Primitive strings, numbers, booleans; list, map, object, null | 02, 04–07 | Typed values, filtered lists, map objects, conditional singleton |
| Set and tuple types; optional object attrs; conversion, `any` | Extension A | Discussed with console exercises; not a scored gate |
| Operators, references, template interpolation, indexing | 02–07, 11, 13 | Names, filters, capacity, optional access, interpolation |
| For expressions, splats, conditional, function calls | 04–08, 13 | AST + actual output + scale/key probes |
| `dynamic` and iterator scope | 08 | Real nested port blocks, no fake dynamic metadata |
| Data sources, unknown values and implicit dependencies | 03, 10 | Provider catalog results and actual ID refs; graph inspection |
| `count`, `for_each`, `depends_on` | 05–09 | Instance keys/count, graph refs, probe plans; module/data variants in Extension B |
| `provider` and `providers` | 10, 12 | Actual alias configuration and computed edge region |
| `lifecycle` create_before_destroy, prevent_destroy, ignore_changes, replace_triggered_by | 14 | Native replacement action order, blocked destroy, ignored change, trigger replacement |
| Validation, resource/data conditions, output precondition, `check` | 11 | Native AST; probes for variable/precondition failure and non-blocking warning; resource/data postcondition and output precondition exercised on successful baseline, not independent negative probes |
| Local module source, requirements, inputs/outputs and aliases | 12 | Child AST and nested actual state |
| File functions, templates, hashing, sensitive | 13 | Manifest rendering, SHA-256, output sensitivity; extra encoding/functions in Extension A |
| Tests | 15 | Native plan tests with assert and expect_failures; mock/apply tests in Extension C |
| State, `moved`, `import`, `removed` | 16–18 | Live plan transitions with prior state evidence, learner applies; no simulated cloud persistence or external drift |
| State CLI, lockfile, local backend, CLI workspaces and state migration | 01, 16–18; Extension D | CLI basics taught; backend/workspace exercises not scored; no remote backend required |
| Provisioners, `connection`, `when`, `on_failure` | Extension E | Explain as exceptional last resort; not run arbitrary commands in the core game |
| Ephemeral resources/values (1.10+), write-only arguments (1.11+), newer actions/action_trigger, resource identity, query/list blocks | Extension F / future | Outside SDK v2.29 and baseline; do not claim implementation |
| HCP Terraform Stacks, cloud and remote backends | Extension F / future | Platform-specific; no cloud prerequisites in this CTF |

## Optional practice beyond the scored path

These are deliberate follow-on exercises, not additional flags. Use a **copy** of the workshop or a fresh throwaway local configuration, never the state needed for a pending transition.

### A. Type system and expression toolbox

Use `terraform console` with examples such as `toset(["api", "api", "worker"])`, `tolist(toset(["api", "worker"]))`, `tomap({a = 1, b = 2})`, `["api", 2, true]`, `type(["api", 2, true])`, `can(regex("^[a-z]+$", "api"))`, `flatten([[1, 2], [3]])`, `zipmap(["api", "worker"], [2, 3])`, `alltrue([true, false])`, `jsondecode(jsonencode({ replicas = 2 }))`, `cidrsubnet("10.20.0.0/16", 8, 2)`. `type` is console-specific. Try `object({ replicas = optional(number, 1) })` in a variable declaration. Experiment with arithmetic, equality, comparisons, boolean and unary operators, grouped expressions, string escaping, heredoc, `%{ for ... }` and `%{ if ... }` template directives. Contrast lists with tuples and maps with objects. Read functions by category (numeric, string, collection, encoding, filesystem, date/time, hash/crypto, IP network, type conversion). Do not memorize every function.

### B. Module/data iteration and input sources

Reuse the existing service module with `for_each` over a typed `set(string)` of edge service names, pass `each.key` into the module, and expose a keyed output. In another block use `count` for a fixed batch of identical module instances. Iterate `ctfchallenge_image` data with `for_each` over Linux/Windows. Compare their addresses. Discuss the `depends_on` module meta-argument and why it is usually too broad. Practice `terraform.tfvars`, `*.auto.tfvars`, `-var-file`, `TF_VAR_*`, and `-var` precedence, then remove temporary overrides. For a reusable module needing multiple aliases, declare `configuration_aliases` in its provider requirement and explicitly map them in the caller.

### C. Terraform tests

Try an isolated native test with `command = apply` against the simulator, then assert a computed endpoint or `status` (test resources are separate and automatically cleaned up). Use `mock_provider` (Terraform 1.7+) to supply computed data in a plan test; do not mistake mocks for provider integration coverage. Compare failed postconditions versus non-blocking checks. Core grader only runs plan tests from `tests/platform.tftest.hcl`.

### D. Backends, state and workspaces

In a fresh copy, inspect `.terraform.lock.hcl`, `terraform providers`, `terraform state list`, `terraform state show`, `terraform show`, and `terraform graph`. Create an isolated CLI workspace (`terraform workspace new sandbox`), plan/apply, and see that the default workspace state is separate. Destroy sandbox resources, select default, and delete the sandbox workspace. Try explicit local backend configuration with `path = "alternate.tfstate"` and carefully review `terraform init -migrate-state` on a disposable copy. Explain remote state, locks and encryption; a remote service is not required here. Do not commit state or use it as a secret store. Avoid `state rm`/`state mv` where declarative blocks are preferable. No real drift can be demonstrated because the simulator has no independent API state.

### E. Provisioners and imperative escape hatches

Read the official provisioner reference. Explain why `local-exec`, `remote-exec`, `file`, connection credentials and failure handling belong in specialized workflows, not routine Terraform declarative resources. If demonstrating a local command, use `terraform_data` and a harmless print in an isolated disposable test, with full user review. No provisioner execution is required by the scored lab.

### F. Later Terraform feature track

Terraform 1.10 introduced ephemeral resources/values, 1.11 write-only arguments. Newer releases support additional constructs such as actions, lifecycle action triggers, list/query blocks, and newer import identities; HCP Stacks have a different configuration surface. Do not simulate these as ordinary arguments or claim SDK v2.29 support. An advanced track would require a newer Terraform version and updated provider SDK or Terraform Plugin Framework where appropriate, plus dedicated integration tests and an explicit minimum version. A real cloud backend and stateful external inventory would similarly be optional, separately scoped labs.

## Official sources

- [Terraform language overview](https://developer.hashicorp.com/terraform/language)
- [Configuration syntax](https://developer.hashicorp.com/terraform/language/syntax/configuration)
- [Expressions and type system](https://developer.hashicorp.com/terraform/language/expressions)
- [Functions](https://developer.hashicorp.com/terraform/language/functions)
- [Meta-arguments](https://developer.hashicorp.com/terraform/language/meta-arguments) and [lifecycle rules](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle)
- [Validate configurations](https://developer.hashicorp.com/terraform/language/validate)
- [Providers within modules](https://developer.hashicorp.com/terraform/language/modules/develop/providers)
- [Terraform tests](https://developer.hashicorp.com/terraform/language/tests)
- [JSON plan/state format](https://developer.hashicorp.com/terraform/internals/json-format)
- [Removed block](https://developer.hashicorp.com/terraform/language/block/removed)
- [CLI initialization](https://developer.hashicorp.com/terraform/cli/commands/init)
- [Provisioners](https://developer.hashicorp.com/terraform/language/provisioners)
- [Ephemeral block](https://developer.hashicorp.com/terraform/language/block/ephemeral)
- [SDK v2 resource capabilities](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources)
- [Terraform Stacks](https://developer.hashicorp.com/terraform/language/stacks)

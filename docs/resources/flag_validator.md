---
page_title: "ctfchallenge_flag_validator Resource - ctfchallenge"
subcategory: "Legacy"
description: |-
  Classic self-reported proof validator.
---

# ctfchallenge_flag_validator (Resource)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Submits legacy challenge-specific proof, not actual parsed HCL. The legacy catalogue is discoverable using `ctfchallenge_list`. Failed proofs return an apply diagnostic; successful proofs return a sensitive flag and nominal points, not an authoritative score.

## Example Usage

```terraform
resource "ctfchallenge_flag_validator" "example" {
  challenge_id = "terraform_basics"
  proof_of_work = {
    dependencies = "first,second,third"
  }
}

output "result" {
  value = ctfchallenge_flag_validator.example.validated
}
```

This demonstrates why Atlas replaces the proof interface: the three strings are not verified Terraform resource dependencies.

## Schema

### Required

- `challenge_id` (String) Classic challenge identifier. Changing it forces replacement.

### Optional

Provide a proof using one of the following. Structured proofs take precedence over manual proof if present; multiple structured proof types may be supplied but legacy validators differ in what they consume.

- `proof_of_work` (Map of String) Manual proof fields.
- `resource_proof` (Block List) Required `resource_type`, `resource_name` (String); optional `attributes` and `meta_arguments` (Map of String), `lifecycle_config` (JSON-encoded String).
- `data_source_proof` (Block List) Required `data_source_type`, `data_source_name` (String); optional `attributes` (Map of String), `lifecycle_config` (JSON-encoded String).
- `module_proof` (Block List, at most one) Required `module_name` (String); optional `input_validations` and `output_validations` (JSON-encoded String), `resources_count` (Number).

### Read-Only

- `id` (String) Validation attempt identifier.
- `validated` (Boolean) Validation outcome.
- `message` (String) Result message.
- `flag` (String, Sensitive) Revealed upon success.
- `points` (Number) Nominal points if successful, otherwise 0.
- `timestamp` (String) Successful completion timestamp in RFC3339 format.
- `proof_source` (String) `manual`, `resources:<count>`, `data_sources:<count>`, or `module`.
- `validation_details` (List of String) Detailed validation feedback.

Use `terraform output -raw` only on an explicitly declared sensitive flag output. Treat state and plans as sensitive.

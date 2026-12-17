---
page_title: "ctfchallenge_puzzle_box Resource - ctfchallenge"
subcategory: "Legacy"
description: |-
  Classic XOR bonus puzzle.
---

# ctfchallenge_puzzle_box (Resource)

> **Legacy v1 interface.** Retained for compatibility. This interface is not part of Atlas grading; use the Atlas resources and `ctf grade` for the new curriculum.

Validates five integer strings (`input_1` through `input_5`). The puzzle is solved when their bitwise XOR is zero. No external object is created; this is a normal managed resource, not a Terraform ephemeral resource.

## Example Usage

```terraform
resource "ctfchallenge_puzzle_box" "xor" {
  inputs = {
    input_1 = "15"
    input_2 = "23"
    input_3 = "42"
    input_4 = "37"
    input_5 = "23"
  }
}

output "bonus_flag" {
  value     = ctfchallenge_puzzle_box.xor.secret_output
  sensitive = true
}
```

The example satisfies `15 XOR 23 XOR 42 XOR 37 XOR 23 = 0`. For a solved puzzle, inspect the explicitly declared output with `terraform output -raw bonus_flag`.

## Schema

### Required

- `inputs` (Map of String) Five keys `input_1` to `input_5`, containing parseable integer strings. Other keys are not considered by the puzzle validator.

### Read-Only

- `id` (String) Attempt identifier.
- `solved` (Boolean) Whether the XOR result is zero.
- `message` (String) Puzzle result or input feedback.
- `secret_output` (String, Sensitive) Bonus flag if solved; empty if unsolved.

Import is not implemented. This bonus is not part of the Atlas score.

---
page_title: "CTF Challenge Provider — Atlas"
subcategory: ""
description: |-
  A local simulated infrastructure provider and companion Terraform learning CTF.
---

# CTF Challenge Provider — Atlas

Build a multi-region fictional application platform through 18 progressive missions. The provider implements local simulated network and service resources, a deterministic image catalog, and an ordered mission catalog. The companion executable's `ctf` subcommand checks actual HCL and live Terraform plan/state evidence. All resources are state-only; no cloud credentials or infrastructure are required.

Atlas requires Terraform >= 1.7 and < 2.0. Install the version matching your workshop and companion executable. Use the [GitHub releases](https://github.com/omghozlan/terraform-provider-ctfchallenge/releases) to download the learner kit and matching binary when available, or build from the tagged source. The `ctf` CLI is a subcommand of that executable, not a separate tool installed globally by Terraform. Run `terraform init` for Registry installation, or `ctf init` for a workspace-local mirror. Do not mix installation methods within a workshop.

```terraform
terraform {
  required_version = ">= 1.7.0, < 2.0.0"
  required_providers {
    ctfchallenge = {
      source  = "omghozlan/ctfchallenge"
      version = "= 2.0.2"
    }
  }
}

provider "ctfchallenge" {
  region = "core"
}
```

## Provider configuration

- `region` (optional string): `core` (default) or `edge`.
- `player_name` (legacy optional string): defaults to `TF_CTF_PLAYER` or `anonymous`; not used for Atlas scoring.
- `api_endpoint` (legacy optional string): defaults to `TF_CTF_API` or an empty string; retained for schema compatibility; no score-tracking API implemented.

The original `flag_validator`, `meta_challenge`, `validated_resource`, `puzzle_box` and old challenge data sources are legacy. They accept self-reported proof and are not the Atlas curriculum. See the project README, learner mission book and language coverage guide for the new flow.

## Play Atlas

Run the matching provider executable with `ctf version`, `ctf list`, `ctf info 01`, `ctf hint 01 1` and `ctf grade 01`. Missions 01–15 are graded after apply; 16–18 are graded before apply. Use `ctf progress` to see local points. All missions use synthetic data, with no remote scoring.

See the [versioned learner instructions](https://github.com/omghozlan/terraform-provider-ctfchallenge/blob/v2.0.2/lab/MISSIONS.md) and the [repository README](https://github.com/omghozlan/terraform-provider-ctfchallenge/blob/v2.0.2/README.md) for the complete workflow.

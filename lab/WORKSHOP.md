# Atlas — learner quick start

Welcome to the 18-mission Terraform CTF. Build a local simulated application platform and earn 4,675 points. You need Terraform >= 1.7 and < 2.0 on PATH, but no Go installation or cloud account when using a release binary.

## 1. Download matching files

From the [v2.0.1 release](https://github.com/omghozlan/terraform-provider-ctfchallenge/releases/tag/v2.0.1), download `atlas-workshop_2.0.1.zip` and the provider ZIP for your OS and CPU. Verify the signed checksums as described in the [release guide](https://github.com/omghozlan/terraform-provider-ctfchallenge/blob/v2.0.1/RELEASING.md). If the release is not published yet, use the source-build instructions in the repository README.

Extract the workshop ZIP into a new `workshop` directory. Extract the provider executable into its parent directory; rename it `terraform-provider-ctfchallenge` (or `terraform-provider-ctfchallenge.exe` on Windows). Keep `versions.tf` pinned to the companion's release:

```terraform
terraform {
  required_version = ">= 1.7.0, < 2.0.0"
  required_providers {
    ctfchallenge = {
      source  = "omghozlan/ctfchallenge"
      version = "= 2.0.1"
    }
  }
}
provider "ctfchallenge" {
  region = "core"
}
```

## 2. Initialize and start

Linux/macOS:

```sh
chmod +x terraform-provider-ctfchallenge
cd workshop
../terraform-provider-ctfchallenge ctf version
../terraform-provider-ctfchallenge ctf init
../terraform-provider-ctfchallenge ctf info 01
```

Windows PowerShell:

```powershell
Set-Location workshop
..\terraform-provider-ctfchallenge.exe ctf version
..\terraform-provider-ctfchallenge.exe ctf init
..\terraform-provider-ctfchallenge.exe ctf info 01
```

`ctf init` uses a local mirror; use it again after adding the child module in mission 12. Alternatively, if the version is published in the Terraform Registry, use `terraform init` directly and keep using that method for the workshop. The separate companion executable is still needed for grading. Do not mix source-built and Registry binaries or delete a Registry lock file just to bypass a checksum mismatch.

## 3. Play

Read `MISSIONS.md` and build one mission at a time in the same directory. For 01–15 run `terraform fmt -recursive`, `terraform validate`, `terraform plan`, `terraform apply`, then `../terraform-provider-ctfchallenge ctf grade 01` (substitute the current mission ID and the Windows path where needed). For 16–18 grade **before** applying; then review/apply and inspect state. Hints: `ctf hint 01 1` or `2`; score: `ctf progress`.

Use only synthetic values. Plans and state may contain sensitive output values. At the end, remove the mission 14 `prevent_destroy` protection, review `terraform plan -destroy`, then run `terraform destroy`. Keep configuration and progress until you are done.

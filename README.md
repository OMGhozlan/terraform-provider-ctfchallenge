# Terraform Provider CTF Challenge 🎯

[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://go.dev/)
[![Terraform](https://img.shields.io/badge/terraform-1.7+-purple.svg)](https://www.terraform.io/)
[![Missions](https://img.shields.io/badge/missions-18-orange.svg)](lab/MISSIONS.md)
[![Points](https://img.shields.io/badge/points-4675-green.svg)](lab/MISSIONS.md)

A Capture The Flag (CTF) game implemented as a Terraform provider. Learn Terraform by building infrastructure, solving interactive challenges, and capturing flags!

## 🎮 What is This?

Welcome to **Atlas**! Your mission is to build a multi-region application platform from scratch. Start with a single network, deploy services, scale workloads, introduce reusable modules, and finish by managing the infrastructure lifecycle like a Terraform engineer.

Each challenge builds on the previous one. Write real Terraform configurations, explore their plans, apply changes, and capture a flag when you demonstrate the required skill.

**Perfect for:**
- 🎓 Learning Terraform interactively
- 🏢 Team training and hands-on workshops
- 🎯 Educational CTFs and hackathons
- 💪 Practicing Infrastructure as Code
- 🎉 Having fun while learning!

## ✨ Features

- **18 Progressive Challenges** — From beginner to advanced, worth 4,675 points.
- **Real Terraform Workflows** — Use native HCL, resources, data sources, modules, plans, state, and tests.
- **Capture the Flag** — Earn flags by passing actual configuration and behavior checks.
- **Hint System** — Two free hints per mission to help you when you get stuck.
- **Progress Tracking** — Track completed challenges, flags, and points locally.
- **Comprehensive Documentation** — Learner missions, provider reference, and instructor checkpoints.
- **No Cloud Required** — All infrastructure is simulated; no cloud credentials, paid resources, or additional provider downloads.

## 🏆 Challenges

| # | Challenge | Difficulty | Points | What You'll Learn |
|---|---|---|---:|---|
| 01 | Boot the Atlas platform | Beginner | 100 | Resource blocks, outputs, plan and apply |
| 02 | Parameterize the environment | Beginner | 125 | Typed variables, locals and interpolation |
| 03 | Find an image and deploy the API | Beginner | 150 | Data sources and implicit dependencies |
| 04 | Design the port policy | Beginner | 175 | Collections, functions and for expressions |
| 05 | Scale the worker pool | Intermediate | 200 | `count`, `count.index` and splat expressions |
| 06 | Deploy keyed workloads | Intermediate | 225 | `for_each`, maps and stable resource keys |
| 07 | Enable a debug service only when needed | Intermediate | 225 | Conditional resources, `try` and null |
| 08 | Generate service ingress | Intermediate | 250 | Dynamic blocks and iterators |
| 09 | Sequence audit initialization | Intermediate | 250 | Explicit dependencies with `depends_on` |
| 10 | Expand to the edge region | Intermediate | 275 | Provider aliases and regional resources |
| 11 | Enforce platform contracts | Advanced | 325 | Input validation, preconditions, postconditions and checks |
| 12 | Extract a reusable service module | Advanced | 350 | Reusable modules, inputs, outputs and provider mappings |
| 13 | Publish a deployment manifest | Advanced | 350 | Templates, hashes and sensitive outputs |
| 14 | Control infrastructure lifecycle | Advanced | 400 | Lifecycle rules and replacement plans |
| 15 | Test the platform | Advanced | 375 | Native Terraform tests and assertions |
| 16 | Refactor without recreating | Advanced | 300 | State refactoring with `moved` |
| 17 | Adopt an existing network | Advanced | 300 | Declarative `import` |
| 18 | Hand off infrastructure without destroying it | Advanced | 300 | State handoff with `removed` |

**Total: 4,675 points!**

Ready to take on the challenge? Explore the [mission book](lab/MISSIONS.md) for the complete objectives and requirements.

## 🚀 Quick Start

### Installation

You will need [Terraform 1.7+](https://developer.hashicorp.com/terraform/install) (below 2.0). Go is only required for source builds; use a currently supported Go toolchain (source minimum 1.21).

#### Option A — Prebuilt release (recommended for players)

Once the matching release is published, download `atlas-workshop_2.0.0.zip` and the provider ZIP for your OS and architecture from [GitHub Releases](https://github.com/omghozlan/terraform-provider-ctfchallenge/releases). Verify the signed checksums using the [release guide](RELEASING.md). Extract the learner kit into `workshop/`, extract the executable into its parent, and rename it `terraform-provider-ctfchallenge` (or `terraform-provider-ctfchallenge.exe` on Windows). On Unix, ensure it is executable (`chmod +x terraform-provider-ctfchallenge`). From `workshop/`, run the matching executable with `ctf version`, `ctf init`, `ctf list`, and `ctf info 01` as shown below. No source build or cloud account is required.

#### Option B — Build from source

Use the matching tagged source or a checkout of the development repository. Ensure Go and Terraform are on PATH.

#### Linux / macOS

From the repository root:

```bash
# Build the provider and create your workshop
go build -o terraform-provider-ctfchallenge .
cp -R lab/starter workshop
cd workshop

# Install the local provider and discover your challenges
../terraform-provider-ctfchallenge ctf init
../terraform-provider-ctfchallenge ctf list
../terraform-provider-ctfchallenge ctf info 01
```

#### Windows (PowerShell)

From the repository root:

```powershell
# Build the provider and create your workshop
go build -o terraform-provider-ctfchallenge.exe .
Copy-Item -Recurse lab/starter workshop
Set-Location workshop

# Install the local provider and discover your challenges
..\terraform-provider-ctfchallenge.exe ctf init
..\terraform-provider-ctfchallenge.exe ctf list
..\terraform-provider-ctfchallenge.exe ctf info 01
```

The `ctf init` command automatically installs the provider into a workshop-local filesystem mirror and runs `terraform init`. No changes to your global Terraform configuration are needed. Build once with Go dependencies available, and the workshop can run offline. Learners can also use a prebuilt executable and the starter files.

The starter pins the Atlas build to `omghozlan/ctfchallenge` version `2.0.0`; `ctf version` reports the embedded release version. The local setup does not require a published Registry package. Alternatively, after publication, use normal `terraform init` with the same pinned version and the separately downloaded matching companion executable. Continue using the same installation method throughout the workshop. Terraform Registry installs the provider, not a global CTF CLI.

### Your First Challenge — Boot the Atlas Platform

Your first task is to create a network and expose its generated ID. The starter already contains the required provider configuration in `versions.tf`:

```terraform
terraform {
  required_version = ">= 1.7.0, < 2.0.0"

  required_providers {
    ctfchallenge = {
      source  = "omghozlan/ctfchallenge"
      version = "= 2.0.0"
    }
  }
}

provider "ctfchallenge" {
  region = "core"
}
```

Try the mission yourself using `ctf info 01`, or expand the walkthrough below to see how the first flag is earned.

<details>
<summary>🧩 Mission 01 — solution walkthrough</summary>

Add the network to `main.tf`:

```terraform
resource "ctfchallenge_network" "core" {
  name = "atlas"
  cidr = "10.20.0.0/24"
}
```

Expose its ID in `outputs.tf`:

```terraform
output "network_id" {
  value = ctfchallenge_network.core.id
}
```

Format, validate, review the plan, and apply your configuration:

```bash
terraform fmt -recursive
terraform validate
terraform plan
terraform apply
terraform output network_id
```

Capture your flag:

```bash
../terraform-provider-ctfchallenge ctf grade 01
```

On Windows, run `..\terraform-provider-ctfchallenge.exe ctf grade 01` instead.

Expected grading result:

```text
flag{atlas_01_foundation}
Earned 100 points.
```

🎉 **Congratulations! You've captured your first flag!**

</details>

### Continue Your Journey

```bash
# Read the next challenge
../terraform-provider-ctfchallenge ctf info 02

# Get a hint if you're stuck
../terraform-provider-ctfchallenge ctf hint 02 1

# Check your progress
../terraform-provider-ctfchallenge ctf progress
```

Throughout the README, Linux/macOS commands use `../terraform-provider-ctfchallenge`. On Windows, substitute `..\terraform-provider-ctfchallenge.exe`.

Stay in the **same workshop directory** throughout the CTF. Each mission extends the existing configuration and state. Use the default input values for grading; alternate input scenarios are assessed through plan-only probes. Rerun `ctf init` (or `terraform init` in Registry mode) when adding the child module in Mission 12.

## 📚 Documentation

### Resources

- **[ctfchallenge_network](docs/resources/network.md)** — Create and manage simulated networks.
- **[ctfchallenge_service](docs/resources/service.md)** — Deploy services, configure replicas, and define ingress ports.

### Data Sources

- **[ctfchallenge_image](docs/data-sources/image.md)** — Discover regional images and release channels.
- **[ctfchallenge_missions](docs/data-sources/missions.md)** — List the challenge catalogue and available points.
- **[ctfchallenge_mission](docs/data-sources/mission.md)** — Read detailed challenge information and hints.

### Guides

- **[Learner Mission Book](lab/MISSIONS.md)** — All 18 missions, without solutions.
- **[Terraform Language Coverage](docs/guides/language-coverage.md)** — Language constructs, official references, and optional exercises.
- **[Instructor Checkpoints](lab/instructor/README.md)** — Cumulative reference solutions and test instructions (spoilers!).
- **[Architecture](ARCHITECTURE.md)** — Provider, assessment engine, and design decisions.
- **[Releasing](RELEASING.md)** — Version management, signed releases, Registry publishing and upgrades.
- **[Changelog](CHANGELOG.md)** — Version history.

## 🎯 How It Works

1. **Choose a challenge** — Read the mission to understand your goal.
2. **Write your solution** — Use ordinary Terraform configuration and the provided simulated infrastructure resources.
3. **Plan and apply** — Inspect the proposed changes and provision your infrastructure.
4. **Capture the flag** — Run `ctf grade <mission-id>` to validate your solution and earn points.
5. **Level up** — Keep building on your existing configuration as you unlock more advanced concepts.

The grader examines actual HCL constructs, live Terraform plans, and applied state. For selected missions, it generates additional plans with alternate inputs to ensure your code responds dynamically. No manual proof maps are needed.

> **State transition challenges (16–18):** Grade **before** applying the changes. The grader must observe the live move, import, or forget operation against the previous mission's applied state. Review and apply the transition afterward, then inspect `terraform state list` before continuing.

Flags follow the format `flag{atlas_XX_some_text}`. The CTF is designed for local learning; scoring is advisory, and the progression is not an enforced access lock.

## 💡 Example: Scaling Infrastructure

In Mission 05, you will use Terraform's `count` meta-argument to provision a worker pool. Rather than writing one resource block per worker, you can generate multiple instances and refer to them as a collection:

```terraform
variable "worker_count" {
  type    = number
  default = 3
}

resource "ctfchallenge_service" "worker" {
  count      = var.worker_count
  name       = "${local.prefix}-worker-${count.index + 1}"
  network_id = ctfchallenge_network.core.id
  image_id   = data.ctfchallenge_image.base.id
  replicas   = 1
  tags       = local.common_tags
}

output "worker_endpoints" {
  value = ctfchallenge_service.worker[*].endpoint
}
```

This example builds on the network, data source, and locals from Missions 01–04. Once you reach Mission 05, try `terraform plan -var="worker_count=2"` without applying the alternate plan. The grader checks your baseline instances, the actual `count` and splat expressions, and the scaling behavior.

**200 points earned when the mission passes!** 🎉

## 🎲 Bonus: Classic CTF Challenges

The original provider's challenge interfaces and [XOR puzzle box](docs/resources/puzzle_box.md) remain available for compatibility. Explore the [classic CTF documentation](legacy/README-v1.md) and archived guides in `legacy/` for the original game.

These are separate from Atlas. Legacy proof-based validators and bonus flags do not contribute to the new 4,675-point mission score. The archived examples may require adjustment before use and should not be combined into the workshop root.

## 🛠️ Development

### Building from Source

```bash
# Download dependencies
go mod download

# Build the provider
go build -o terraform-provider-ctfchallenge .

# Run the Go tests and static analysis
go test -v ./...
go vet ./...
```

### Project Structure

```text
terraform-provider-ctfchallenge/
├── provider/                 # Simulated infrastructure and provider schemas
├── internal/
│   ├── lab/                  # Mission catalogue and assessment engine
│   ├── labsource/            # HCL syntax and expression inspection
│   └── labcli/               # CTF commands, Terraform execution and scoring
├── lab/
│   ├── starter/              # Learner starting configuration
│   ├── MISSIONS.md           # Challenge objectives
│   └── instructor/          # Cumulative reference checkpoints
├── challenges/               # Classic v1 challenge validators
├── docs/                     # Provider reference and language coverage
├── examples/                 # Provider usage examples
├── legacy/                   # Archived classic CTF content
├── scripts/                  # End-to-end testing
├── .github/workflows/         # CI and release automation
├── main.go                   # Provider and CTF CLI entry point
├── RELEASING.md              # Maintainer release runbook
├── CHANGELOG.md
├── go.mod
└── README.md
```

### Running Tests

```bash
# Run all Go tests with coverage
go test -v -cover ./...

# Run the grader's regression tests
go test -v ./internal/lab

# Test Mission 18 plan compatibility specifically
go test -v ./internal/lab -run TestMission18ForgetPlanCompatibility
```

### Adding a New Challenge

1. Define the mission, requirements, prerequisites, hints, and points in `internal/lab/catalog.json`.
2. Register a unique flag in `internal/lab/catalog.go`.
3. Implement structural and behavioral checks in `internal/lab/grade.go` and plan probes in `internal/lab/evidence.go` where needed.
4. Add positive and negative test cases, plus a cumulative instructor checkpoint.
5. Update the learner mission book, coverage guide, README catalogue, and integration expectations.
6. Run the Go test suite and end-to-end tests before opening a pull request.

## 🧪 Testing the Provider

Run the complete workshop with the instructor reference solutions (requires Bash, Python 3, Go and Terraform):

```bash
bash scripts/test-lab.sh
```

The test starts in an isolated temporary workspace, progresses through all 18 missions, verifies state transitions, checks the final 4,675-point score, and destroys the remaining simulated infrastructure. The [CI matrix](.github/workflows/test.yml) covers Terraform 1.7.5, 1.14.0, 1.15.6 and 1.17.1, plus a Windows smoke test, Registry example validation and release-asset checks; see [verification status](VERIFICATION.md) for execution results and limitations.

### Publishing a release

Maintain the version using `python3 scripts/release.py check` (or `bump X.Y.Z` for a subsequent release). Commit the changes, merge to `main`, then push the matching `vX.Y.Z` tag. GitHub Actions runs the tests before packaging and verifying a signed draft release; only verified drafts are published. See [RELEASING.md](RELEASING.md) for exact commands, signing and Registry checks.

## 📖 Tips for Players

1. **Use `terraform console`** — Experiment with expressions before adding them to your configuration.
2. **Request hints** — Each mission has two hints, with no point penalty.
3. **Read the plan** — Understand why Terraform wants to create, update, replace, move or forget a resource.
4. **Follow the mission order** — Later missions depend on earlier configuration and state.
5. **Keep your code under version control** — Commit your `.tf` files and templates, not state, plans, or score receipts.
6. **Use synthetic values only** — Sensitive outputs are redacted in normal CLI output, but may still exist in state and plan files.

### Troubleshooting

- **Mission 18 fails despite valid HCL:** Use the updated grader. Older Terraform versions can include forgotten resources in `planned_values`; the grader checks the actual `forget` action instead. Grade before apply, with Mission 17 still in state. See [Terraform issue #38641](https://github.com/hashicorp/terraform/issues/38641).
- **Version mismatch:** Use `ctf version` and `terraform version -json` to compare the companion with the selected provider. Use matching release files; when upgrading, change the exact provider pin and run `ctf init --upgrade` (mirror) or `terraform init -upgrade` (Registry).
- **Checksum mismatch after rebuilding locally:** This can occur when rebuilding an unpublished development provider at the same version. In your local workshop only, remove `.terraform` and `.terraform.lock.hcl`, then rerun `ctf init` with the updated executable. Preserve configuration, state, and `.ctf-progress.json`. Do not do this to a shared or production workspace. Never use these steps to replace or bypass verification of a published Registry package. Publish a new version for changes.
- **Destroy is blocked:** Mission 14 intentionally enables `prevent_destroy` on the core network. At the end of the workshop, remove that lifecycle rule, review `terraform plan -destroy`, and run `terraform destroy`. Do not delete state as a shortcut.

## 🎓 What You'll Learn

By completing the Atlas challenges, you'll practice:

- ✅ Terraform CLI workflows, resource blocks, data sources and outputs
- ✅ Variables, locals, expressions, functions, and type constraints
- ✅ Resource iteration, conditionals, and dynamic blocks
- ✅ Implicit and explicit dependencies
- ✅ Provider configurations and reusable modules
- ✅ Lifecycle management, validation, and Terraform tests
- ✅ State refactoring, import, and non-destructive resource handoff

The platform is a state-only simulator: it has no external resource database and does not create real network endpoints or cloud infrastructure. Advanced language topics outside the core curriculum are documented in the [coverage guide](docs/guides/language-coverage.md).

## 🏅 Scoring

Earn the full point value when you complete a mission. Hints are free, failed attempts do not deduct points, and grading a completed mission does not award its points again.

```bash
../terraform-provider-ctfchallenge ctf progress
```

Your progress is stored in `.ctf-progress.json` in the workshop. Once all 18 missions are complete, the scoreboard should show:

```text
Score: 4675 / 4675 (local, non-authoritative)
```

The local score is intended for practice, not a tamper-resistant competition leaderboard.

## 🤝 Contributing

Contributions are welcome! Suggest new challenges, improve the documentation, report bugs, and help make Terraform learning more fun.

Fork the repository, create a feature branch, add tests and documentation for your changes, and open a pull request. Keep changes respectful, inclusive, and educational.

## 📜 License

The original project README identifies the project as MIT-licensed. The supplied source archives do not include a standalone `LICENSE` file; confirm the license in the upstream repository before redistributing.

## 🙏 Acknowledgments

- HashiCorp for Terraform and the provider SDK
- The CTF community for inspiration
- All contributors and players!

## 📞 Support

- 📚 [Documentation](docs/)
- 🐛 [Issue Tracker](https://github.com/omghozlan/terraform-provider-ctfchallenge/issues)
- 💬 [Discussions](https://github.com/omghozlan/terraform-provider-ctfchallenge/discussions)

## 🚀 Roadmap

- [ ] Additional advanced language challenges
- [ ] More realistic simulated infrastructure and drift scenarios
- [ ] Optional trusted leaderboard and team mode
- [ ] Achievement badges and workshop walkthroughs

## 🎮 Ready to Play?

Build the provider, initialize your workshop, and start with Mission 01. Let the flag hunting begin!

---

**Made with ❤️ for the Terraform community**

*“The best way to learn is by doing. The most fun way to do is by playing.”*

🎯 **Happy Flag Hunting!** 🏴‍☠️

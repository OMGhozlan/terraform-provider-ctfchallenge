# Releasing Atlas

The Release workflow owns publication. Push a version tag; do not create a **published** release manually. A Git tag and a GitHub release are different objects. A published release with no assets still occupies its version and must not be reused for different provider binaries.

## Prerequisites

- Merge the intended source into `main`. Wait for the Tests workflow to pass.
- Configure GitHub Actions secrets `GPG_PRIVATE_KEY` and `PASSPHRASE` using the provider's existing signing key registered with Terraform Registry. The release workflow uses the built-in `github.token` with `contents: write`.
- Have Python 3 and Git locally. GitHub CLI (`gh`) is useful for inspecting the release state; authenticate with `gh auth login`.
- Do not manually edit, delete, unpublish or retag releases while the workflow is running. Consider enabling GitHub immutable releases under repository settings. Workflow concurrency serializes runs for the same ref; it cannot prevent an administrator from editing releases concurrently.

## Publish a fresh version

From the repository root, on a clean working branch:

```bash
python3 scripts/release.py check
# For a subsequent release, select an unused stable version:
# python3 scripts/release.py bump X.Y.Z
# Review and commit the resulting changes, then merge to main.
git switch main
git pull --ff-only origin main
git fetch --tags
```

Read the intended version from `internal/version/VERSION`. For example, in PowerShell:

```powershell
$version = (Get-Content internal/version/VERSION -Raw).Trim()
$tag = "v$version"
python scripts/release.py check --tag $tag
if ($LASTEXITCODE) { throw 'Release version check failed' }
git ls-remote --tags origin "refs/tags/$tag"
# If a tag already exists, stop and inspect its state rather than recreating it.
gh api --paginate "repos/{owner}/{repo}/releases?per_page=100" --jq ".[] | {tag_name,draft,published_at,assets: [.assets[].name]}"
# Confirm that the selected tag is unused before continuing.
git tag -a $tag -m "Atlas $tag"
git push origin $tag
```

The [Release workflow](.github/workflows/release.yml) checks the version and that the tagged commit is on `main`, reads the authenticated release inventory, runs all [Tests](.github/workflows/test.yml) for an unpublished version, builds and signs the provider and learner kit, downloads and verifies draft assets, smoke-tests the release executable, then publishes. Never use the GitHub UI's Publish release button to bypass these gates. Registry ingestion follows publication if its webhook is configured.

## Release state and recovery

| State | Workflow behavior | Maintainer action |
| --- | --- | --- |
| No GitHub release for the tag | Runs tests, creates a draft and publishes only after verification. | Push a new version tag; let CI handle publication. |
| Unpublished draft | Runs tests, rechecks the exact never-published draft ID, deletes that draft (not the tag), and rebuilds it on retry. Draft assets and draft notes are discarded. | Leave the draft unpublished; rerun a failed workflow if its tagged code is correct. |
| Published, complete asset inventory | Downloads the signed assets, verifies checksums, contents and signature against the configured signing key; no rebuild or upload. | No action if the audit succeeds. |
| Published, missing/invalid assets | Fails with a descriptive error (missing assets or integrity failure). | Publish a fresh patch version; do not replace or delete the published release. |
| Draft with a previous publication timestamp, duplicate release records, or invalid API response | Fails closed. | Investigate manually; use a fresh version for previously published artifacts. |

To inspect an existing release locally:

```powershell
gh release view v2.0.1 --json tagName,isDraft,publishedAt,url,assets --jq '{tagName,isDraft,publishedAt,url,assets: [.assets[].name]}'
```

A response of `isDraft: false` means the release is published, even if the assets array is empty. The old workflow printed `false` from `jq -e` in this case. The new preflight reports the actual state and checks for the 13 provider packages, manifest, learner kit, checksums and signature.

If `v2.0.1` was published prematurely, leave it untouched and use `v2.0.2` (or the next unused patch version). This repair's source is already bumped to `2.0.2`; check that it is unused before tagging. If another maintainer has used it, run the bump helper again with an unused higher version. HashiCorp [recommends a new version rather than modifying released packages](https://developer.hashicorp.com/terraform/registry/providers/publishing).

**Rerunning old jobs does not pick up code changes.** GitHub reruns use the original commit and ref. Commit workflow fixes and tag a new version to exercise the repaired workflow. A retry of the repaired workflow at the same unchanged tag is appropriate for an unpublished draft, or for a read-only audit of an already-published complete release. See [GitHub rerun behavior](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs).

## Local checks

```bash
python3 scripts/release.py check
python3 -m unittest discover -s scripts -p 'test_release.py' -v
python3 scripts/release.py package
bash scripts/test-lab.sh
bash scripts/test-docs.sh
```

The last two commands require Go and Terraform. For a diagnostic from an authenticated shell (Bash), use the same paginated REST input as CI:

```bash
gh api --paginate --slurp 'repos/{owner}/{repo}/releases?per_page=100' > releases.json
python3 scripts/release.py remote-state releases.json --tag "v$(cat internal/version/VERSION)"
```

The state check is read-only; do not commit `releases.json`. Published assets are immutable by project policy. The actual audit uses the configured GPG key and the source from the tagged commit; an inventory match alone is not proof of integrity.

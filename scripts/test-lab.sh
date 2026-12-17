#!/usr/bin/env bash
# End-to-end acceptance of the cumulative reference solutions. Local simulation only.
set -euo pipefail
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v terraform >/dev/null || { echo 'Terraform 1.7+ is required' >&2; exit 1; }
command -v go >/dev/null || { echo 'Go is required' >&2; exit 1; }
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
binary="$tmp/terraform-provider-ctfchallenge"
(cd "$repo" && go build -o "$binary" .)
work="$tmp/workshop"
mkdir -p "$work"
cd "$work"
for dir in "$repo"/lab/instructor/checkpoints/*; do
    id="$(basename "$dir")"
    echo "===== Mission $id ====="
    # Replace only the reference configuration in this temporary workspace, never state.
    rm -f ./*.tf ./manifest.tftpl
    rm -rf ./modules ./tests
    cp -R "$dir"/. .
    if [[ "$id" == '01' || "$id" == '12' ]]; then "$binary" ctf init; fi
    terraform fmt -recursive
    terraform fmt -check -recursive
    terraform validate -no-color
    if [[ "$id" == '16' || "$id" == '17' || "$id" == '18' ]]; then
        "$binary" ctf grade "$id"
        terraform apply -auto-approve -input=false -no-color
    else
        terraform apply -auto-approve -input=false -no-color
        "$binary" ctf grade "$id"
    fi
    # terraform plan returns 0 on a no-op, and 2 on changes (a failure here).
    terraform plan -input=false -no-color -detailed-exitcode
    if [[ "$id" == '16' || "$id" == '17' || "$id" == '18' ]]; then
        # Capture state separately so a failed state read cannot masquerade as
        # an absent resource (especially when checking a forget transition).
        state_addresses="$(terraform state list)"
        case "$id" in
            16)
                grep -Fx 'ctfchallenge_service.telemetry' <<< "$state_addresses"
                if grep -Fxq 'ctfchallenge_service.audit' <<< "$state_addresses"; then exit 1; fi
                ;;
            17)
                grep -Fx 'ctfchallenge_network.legacy' <<< "$state_addresses"
                ;;
            18)
                if grep -Fxq 'ctfchallenge_network.legacy' <<< "$state_addresses"; then
                    echo 'Mission 18: legacy network remains in state after apply' >&2
                    exit 1
                fi
                echo 'Mission 18: legacy network successfully removed from state'
                ;;
        esac
    fi
done
"$binary" ctf progress | grep -F 'Score: 4675 / 4675'
# Disable explicit protection only for the simulated lab cleanup.
python3 - <<'PY'
from pathlib import Path
p=Path('main.tf')
s=p.read_text().replace('  lifecycle {\n    prevent_destroy = true\n  }\n','',1)
p.write_text(s)
PY
terraform fmt
terraform destroy -auto-approve -input=false -no-color
state_addresses="$(terraform state list)"
[[ -z "$state_addresses" ]]
echo 'All 18 Atlas missions and cleanup passed.'

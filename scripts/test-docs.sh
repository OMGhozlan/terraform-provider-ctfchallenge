#!/usr/bin/env bash
# Validate standalone Terraform code blocks from the current Registry reference.
set -euo pipefail
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v terraform >/dev/null || { echo 'Terraform is required' >&2; exit 1; }
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
binary="$tmp/terraform-provider-ctfchallenge"
(cd "$repo" && go build -o "$binary" .)
mkdir -p "$tmp/work" "$tmp/examples"
cp "$repo/lab/starter/versions.tf" "$tmp/work/versions.tf"
python3 - "$repo" "$tmp/examples" <<'PY'
import re
from pathlib import Path
import sys
repo, dest = map(Path, sys.argv[1:])
for folder in ['resources', 'data-sources']:
    for path in sorted((repo / 'docs' / folder).glob('*.md')):
        snippets = re.findall(r'```terraform\s*\n(.*?)```', path.read_text(encoding='utf-8'), re.S)
        if not snippets:
            raise SystemExit(f'No Terraform example in {path}')
        for i, snippet in enumerate(snippets, 1):
            (dest / f'{folder}-{path.stem}-{i}.tf').write_text(snippet, encoding='utf-8')
PY
cd "$tmp/work"
"$binary" ctf init
for example in "$tmp/examples"/*.tf; do
  echo "===== Registry example $(basename "$example") ====="
  cp "$example" example.tf
  terraform fmt
  terraform validate -no-color
done
echo 'All Registry reference examples validated.'

#!/usr/bin/env python3
"""Maintain Atlas release pins, prepare a learner kit, and validate release assets."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys
import zipfile

ROOT = Path(__file__).resolve().parents[1]
VERSION = ROOT / 'internal/version/VERSION'
SEMVER = re.compile(r'(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)')
PIN = re.compile(r'(\bversion\s*=\s*"= )(\d+\.\d+\.\d+)(")')
PLATFORMS = ('linux_amd64', 'linux_386', 'linux_arm', 'linux_arm64', 'linux_s390x',
             'windows_amd64', 'windows_386', 'windows_arm64', 'darwin_amd64',
             'darwin_arm64', 'freebsd_amd64', 'freebsd_386', 'freebsd_arm64')
MANIFEST = 'terraform-registry-manifest.json'
PREFIX = 'terraform-provider-ctfchallenge'


def current():
    value = VERSION.read_text(encoding="utf-8").strip()
    if not SEMVER.fullmatch(value):
        raise ValueError(f'Invalid stable release version: {value!r}')
    return value


def pins():
    return [ROOT / 'lab/starter/versions.tf', ROOT / 'examples/catalog/versions.tf',
            *sorted((ROOT / 'lab/instructor/checkpoints').glob('*/versions.tf')),
            ROOT / 'README.md', ROOT / 'docs/index.md', ROOT / 'lab/WORKSHOP.md']


def check(tag=None):
    version = current()
    if tag is not None and tag != f'v{version}':
        raise ValueError(f'Tag {tag!r} must be v{version}')
    paths = pins()
    if len(paths) != 23:
        raise ValueError(f'Expected starter, example, 18 checkpoints and 3 documents; found {len(paths)}')
    for path in paths:
        values = [m[1] for m in PIN.findall(path.read_text(encoding="utf-8"))]
        if not values or set(values) != {version}:
            raise ValueError(f'Stale or missing release pin in {path.relative_to(ROOT)}: {values}')
    for path in [ROOT / 'README.md', ROOT / 'lab/WORKSHOP.md']:
        if f'atlas-workshop_{version}.zip' not in path.read_text(encoding="utf-8"):
            raise ValueError(f'Stale workshop asset name in {path.relative_to(ROOT)}')
    if f'/blob/v{version}/' not in (ROOT / 'docs/index.md').read_text(encoding="utf-8"):
        raise ValueError('Registry index must link to the matching tagged learner documentation')
    if json.loads((ROOT / MANIFEST).read_text(encoding="utf-8")) != {'version': 1, 'metadata': {'protocol_versions': ['5.0']}}:
        raise ValueError('Unexpected SDKv2 Registry manifest')
    provider = (ROOT / 'provider/provider.go').read_text(encoding="utf-8")
    for section, folder in [('ResourcesMap', 'resources'), ('DataSourcesMap', 'data-sources')]:
        registered = set(re.findall(r'"ctfchallenge_(\w+)"\s*:', provider.split(section + ':', 1)[1].split('},', 1)[0]))
        documented = {p.stem for p in (ROOT / 'docs' / folder).glob('*.md')}
        if not registered or registered != documented:
            raise ValueError(f'{section} reference mismatch: {registered ^ documented}')
    # Relative Markdown links in current docs must resolve. Archived v1 material is historical.
    for path in [ROOT / 'README.md', ROOT / 'RELEASING.md', *sorted((ROOT / 'docs').rglob('*.md'))]:
        for link in re.findall(r'(?<!!)\]\(([^\s)]+)\)', path.read_text(encoding="utf-8")):
            if link.startswith(('https://', 'http://', '#', 'mailto:')):
                continue
            target = link.split('#', 1)[0]
            if target and not (path.parent / target).exists():
                raise ValueError(f'Broken link in {path.relative_to(ROOT)}: {link}')
    print(f'Version {version}, documentation and provider reference checks passed.')
    return version


def bump(value):
    if not SEMVER.fullmatch(value):
        raise ValueError('Use stable MAJOR.MINOR.PATCH, without v')
    old = check()
    if tuple(map(int, value.split('.'))) <= tuple(map(int, old.split('.'))):
        raise ValueError('New version must be greater than the current version')
    for path in pins():
        text = path.read_text(encoding="utf-8")
        text = PIN.sub(lambda m: m[1] + value + m[3], text)
        # The learner quick-start refers to the matching asset and tagged source.
        if path.suffix == '.md':
            text = text.replace(f'v{old}', f'v{value}').replace(f'_{old}', f'_{value}')
            text = text.replace(f'`{old}`', f'`{value}`')
        path.write_bytes(text.encode("utf-8"))
    VERSION.write_bytes((value + "\n").encode("utf-8"))
    check()
    print('Review the version changes and release notes before committing.')


def kit_files():
    files = {p.name: p for p in (ROOT / 'lab/starter').glob('*.tf')}
    files.update({'README.md': ROOT / 'lab/WORKSHOP.md', 'MISSIONS.md': ROOT / 'lab/MISSIONS.md',
                  '.gitignore': ROOT / '.gitignore'})
    return files


def package():
    version = check()
    folder = ROOT / 'release-assets'
    folder.mkdir(exist_ok=True)
    for old in folder.glob('atlas-workshop_*.zip'):
        old.unlink()
    path = folder / f'atlas-workshop_{version}.zip'
    with zipfile.ZipFile(path, 'w', compression=zipfile.ZIP_DEFLATED) as z:
        for name, source in sorted(kit_files().items()):
            info = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o644 << 16
            z.writestr(info, source.read_bytes())
    print(f'Created {path.relative_to(ROOT)}')
    return path


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def expected_asset_names(version):
    base = f'{PREFIX}_{version}'
    return ({f'{base}_{platform}.zip' for platform in PLATFORMS}
            | {f'{base}_manifest.json', f'atlas-workshop_{version}.zip',
               f'{base}_SHA256SUMS', f'{base}_SHA256SUMS.sig'})


def remote_state(pages, tag, expect=None):
    """Classify authenticated gh api --paginate --slurp output. Fail closed."""
    if tag != f'v{current()}':
        raise ValueError(f'Tag {tag!r} must match embedded version v{current()}')
    if not isinstance(pages, list) or not pages or any(not isinstance(p, list) for p in pages):
        raise ValueError('Expected one or more paginated release arrays; refusing to assume release is absent')
    releases = [r for page in pages for r in page]
    if any(not isinstance(r, dict) or not isinstance(r.get('tag_name'), str)
           or type(r.get('draft')) is not bool for r in releases):
        raise ValueError('Malformed release API response; refusing to publish')
    matches = [r for r in releases if r['tag_name'] == tag]
    if len(matches) > 1:
        raise ValueError(f'Multiple release entries for {tag}; resolve the ambiguity manually')
    state = 'missing'
    if matches:
        r = matches[0]
        if 'published_at' not in r:
            raise ValueError(f'Missing published_at for {tag}; cannot establish release history')
        if r['draft'] and r['published_at'] is not None:
            raise ValueError(f'{tag} is a draft with a previous publication timestamp; use a new version')
        state = 'draft' if r['draft'] else 'published'
        if state == 'published':
            assets = r.get('assets')
            if not isinstance(assets, list) or any(not isinstance(a, dict)
                                                   or not isinstance(a.get('name'), str) for a in assets):
                raise ValueError(f'{tag} is already published but the asset inventory is unavailable; inspect it manually')
            expected = expected_asset_names(tag[1:])
            uploaded = {a['name'] for a in assets if a.get('state') == 'uploaded'
                        and type(a.get('size')) is int and a['size'] > 0}
            names = [a['name'] for a in assets]
            missing = expected - uploaded
            unexpected = set(names) - expected
            duplicates = len(names) != len(set(names))
            if missing or unexpected or duplicates:
                raise ValueError(f'{tag} is already published with an incomplete or unexpected asset set. '
                                 f'Missing/not uploaded: {sorted(missing)}; unexpected: {sorted(unexpected)}; '
                                 f'duplicates: {duplicates}. Published releases are never rebuilt or overwritten. '
                                 'Bump to an unused patch version and push its tag.')
    allowed = {'writable': {'missing', 'draft'}, 'missing': {'missing'},
               'draft': {'draft'}, 'published': {'published'}}
    if expect is not None and state not in allowed[expect]:
        raise ValueError(f'{tag}: expected {expect}, found {state}. No release mutation performed by this check. '
                         'Inspect the release and rerun only if appropriate; use a new version for changes.')
    messages = {'missing': 'no release entry; safe to create a draft',
                'draft': 'unpublished draft; safe to retry draft packaging',
                'published': 'already published; expected assets present, read-only integrity audit required'}
    print(f'{tag}: {messages[state]}', file=sys.stderr)
    return state


def draft_id(pages, tag):
    remote_state(pages, tag, 'draft')
    release = next(r for page in pages for r in page if r['tag_name'] == tag)
    identifier = release.get('id')
    if type(identifier) is not int or identifier <= 0:
        raise ValueError(f'{tag}: missing or invalid draft release ID; refusing to reset')
    return identifier


def verify(folder):
    version = current()
    base = f'{PREFIX}_{version}'
    sums = folder / f'{base}_SHA256SUMS'
    manifest = f'{base}_manifest.json'
    kit = f'atlas-workshop_{version}.zip'
    archives = {f'{base}_{platform}.zip': platform for platform in PLATFORMS}
    expected = set(archives) | {manifest, kit}
    hashes = {}
    for line in sums.read_text(encoding="utf-8").splitlines():
        match = re.fullmatch(r'([0-9a-fA-F]{64}) [ *]([^/\\]+)', line)
        if not match or match[2] in hashes:
            raise ValueError(f'Malformed or duplicate checksum entry: {line!r}')
        hashes[match[2]] = match[1].lower()
    if set(hashes) != expected:
        raise ValueError(f'Checksum asset mismatch: {expected ^ set(hashes)}')
    actual = {p.name for p in folder.iterdir() if p.is_file()}
    if actual != expected | {sums.name, sums.name + '.sig'}:
        raise ValueError(f'Unexpected or missing release files: {actual ^ (expected | {sums.name, sums.name + ".sig"})}')
    for name, sha in hashes.items():
        if digest(folder / name) != sha:
            raise ValueError(f'Checksum mismatch: {name}')
    if not (folder / (sums.name + '.sig')).stat().st_size:
        raise ValueError('Missing signature bytes (cryptographic verification is performed by gpg in CI)')
    if json.loads((folder / manifest).read_text(encoding="utf-8")) != json.loads((ROOT / MANIFEST).read_text(encoding="utf-8")):
        raise ValueError('Registry manifest differs from source')
    for name, platform in archives.items():
        binary = f'{PREFIX}_v{version}' + ('.exe' if platform.startswith('windows_') else '')
        with zipfile.ZipFile(folder / name) as z:
            if z.namelist() != [binary] or z.testzip() is not None or z.getinfo(binary).file_size == 0:
                raise ValueError(f'Unexpected or corrupt provider archive: {name}')
    with zipfile.ZipFile(folder / kit) as z:
        files = kit_files()
        if sorted(z.namelist()) != sorted(files):
            raise ValueError('Learner kit contains missing or unexpected files')
        for name, source in files.items():
            if z.read(name) != source.read_bytes():
                raise ValueError(f'Learner kit differs from source: {name}')
    print(f'Verified {len(archives)} provider packages, manifest and learner kit (hashes and contents).')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    commands.add_parser('check').add_argument('--tag')
    commands.add_parser('bump').add_argument('version')
    commands.add_parser('package')
    commands.add_parser('verify').add_argument('directory', type=Path)
    remote = commands.add_parser('remote-state', help='classify authenticated GitHub release listing')
    remote.add_argument('listing', type=Path)
    remote.add_argument('--tag', required=True)
    remote.add_argument('--expect', choices=['writable', 'missing', 'draft', 'published'])
    draft = commands.add_parser('draft-id', help='identify exactly one never-published draft for the tag')
    draft.add_argument('listing', type=Path)
    draft.add_argument('--tag', required=True)
    args = parser.parse_args()
    try:
        if args.command == 'check': check(args.tag)
        elif args.command == 'bump': bump(args.version)
        elif args.command == 'package': package()
        elif args.command == 'verify': verify(args.directory)
        elif args.command == 'remote-state':
            print(remote_state(json.loads(args.listing.read_text(encoding='utf-8')), args.tag, args.expect))
        elif args.command == 'draft-id':
            print(draft_id(json.loads(args.listing.read_text(encoding='utf-8')), args.tag))
    except (OSError, ValueError, zipfile.BadZipFile) as exc:
        print(f'Release check failed: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())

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
    # for path in [ROOT / 'README.md', ROOT / 'RELEASING.md', ROOT / 'CHANGELOG.md', *sorted((ROOT / 'docs').rglob('*.md'))]:
    for path in [ROOT / 'README.md', *sorted((ROOT / 'docs').rglob('*.md'))]:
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
    print('Update CHANGELOG.md and review the version changes before committing.')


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
    args = parser.parse_args()
    try:
        if args.command == 'check': check(args.tag)
        elif args.command == 'bump': bump(args.version)
        elif args.command == 'package': package()
        elif args.command == 'verify': verify(args.directory)
    except (OSError, ValueError, zipfile.BadZipFile) as exc:
        print(f'Release check failed: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())

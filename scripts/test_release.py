import shutil
import tempfile
import unittest
from unittest.mock import patch
from pathlib import Path
import zipfile
import release


class ReleaseTests(unittest.TestCase):
    def test_tag(self):
        self.assertEqual(release.check('v' + release.current()), release.current())
        with self.assertRaises(ValueError):
            release.check('v0.0.1')

    def test_bump_in_scratch_copy(self):
        old = release.current()
        major, minor, patch_version = map(int, old.split('.'))
        new = f'{major}.{minor}.{patch_version + 1}'
        with tempfile.TemporaryDirectory() as d:
            root = Path(d) / 'repo'
            shutil.copytree(release.ROOT, root, ignore=shutil.ignore_patterns('.git', 'release-assets', '__pycache__'))
            with patch.object(release, 'ROOT', root), patch.object(release, 'VERSION', root / 'internal/version/VERSION'):
                release.bump(new)
                self.assertEqual(release.check('v' + new), new)
                self.assertIn(f'atlas-workshop_{new}.zip', (root / 'lab/WORKSHOP.md').read_text(encoding='utf-8'))
                with self.assertRaises(ValueError):
                    release.bump(old)
            self.assertEqual(release.current(), old)

    def test_assets(self):
        version = release.current()
        base = f'{release.PREFIX}_{version}'
        with tempfile.TemporaryDirectory() as d:
            folder = Path(d)
            for platform in release.PLATFORMS:
                with zipfile.ZipFile(folder / f'{base}_{platform}.zip', 'w') as z:
                    binary = f'{release.PREFIX}_v{version}' + ('.exe' if platform.startswith('windows_') else '')
                    z.writestr(binary, b'fake binary for checksum test')
            shutil.copyfile(release.ROOT / release.MANIFEST, folder / f'{base}_manifest.json')
            shutil.copyfile(release.package(), folder / f'atlas-workshop_{version}.zip')
            sums = folder / f'{base}_SHA256SUMS'
            sums.write_text(''.join(f'{release.digest(p)}  {p.name}\n' for p in sorted(folder.iterdir())))
            (folder / (sums.name + '.sig')).write_bytes(b'fake signature; GPG is checked separately')
            release.verify(folder)
            asset = folder / f'{base}_linux_amd64.zip'
            original = asset.read_bytes()
            asset.write_bytes(b'tampered')
            with self.assertRaisesRegex(ValueError, 'Checksum mismatch'):
                release.verify(folder)
            asset.write_bytes(original)
            asset.unlink()
            with self.assertRaises(ValueError):
                release.verify(folder)


if __name__ == '__main__':
    unittest.main()

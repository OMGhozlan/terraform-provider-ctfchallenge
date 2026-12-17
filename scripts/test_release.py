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

    def remote_release(self, draft=False, complete=True):
        tag = 'v' + release.current()
        assets = [{'name': name, 'state': 'uploaded', 'size': 10}
                  for name in sorted(release.expected_asset_names(release.current()))] if complete else []
        return {'id': 12345, 'tag_name': tag, 'draft': draft,
                'published_at': None if draft else '2026-12-17T00:00:00Z', 'assets': assets}

    def test_remote_state(self):
        tag = 'v' + release.current()
        draft = self.remote_release(draft=True, complete=False)
        published = self.remote_release()
        old = dict(published, tag_name='v1.1.2')
        cases = [
            ('no releases', [[]], 'missing'),
            ('other published versions', [[old]], 'missing'),
            ('existing empty draft', [[draft]], 'draft'),
            ('draft on second page', [[old], [draft]], 'draft'),
            ('complete published', [[published]], 'published'),
            ('published on second page', [[old], [published]], 'published'),
            ('prerelease also immutable', [[dict(published, prerelease=True)]], 'published'),
        ]
        for label, pages, expected in cases:
            with self.subTest(label=label):
                self.assertEqual(release.remote_state(pages, tag), expected)

    def test_remote_state_rejects_unsafe_responses(self):
        tag = 'v' + release.current()
        draft = self.remote_release(draft=True, complete=False)
        published = self.remote_release()
        incomplete = self.remote_release(complete=False)
        missing_asset = dict(published, assets=published['assets'][1:])
        empty_asset = dict(published, assets=[dict(published['assets'][0], size=0)] + published['assets'][1:])
        not_uploaded = dict(published, assets=[dict(published['assets'][0], state='starter')] + published['assets'][1:])
        unexpected = dict(published, assets=published['assets'] + [{'name': 'extra.zip', 'size': 10, 'state': 'uploaded'}])
        duplicate_asset = dict(published, assets=published['assets'] + [published['assets'][0]])
        cases = [
            ('original bare published release', [[incomplete]], 'already published'),
            ('missing expected asset', [[missing_asset]], 'Missing/not uploaded'),
            ('zero-byte asset', [[empty_asset]], 'Missing/not uploaded'),
            ('failed upload', [[not_uploaded]], 'Missing/not uploaded'),
            ('unexpected asset', [[unexpected]], 'unexpected'),
            ('duplicate asset', [[duplicate_asset]], 'duplicates: True'),
            ('duplicate release records', [[draft], [published]], 'Multiple release entries'),
            ('previously published draft', [[dict(draft, published_at=published['published_at'])]], 'previous publication'),
            ('missing publication history', [[{k: v for k, v in draft.items() if k != 'published_at'}]], 'Missing published_at'),
            ('unavailable assets', [[dict(published, assets=None)]], 'asset inventory is unavailable'),
            ('error response', {'message': 'API rate limit exceeded'}, 'paginated release arrays'),
            ('empty response', [], 'paginated release arrays'),
            ('non-slurped response', [draft], 'paginated release arrays'),
            ('missing draft flag', [[{'tag_name': tag}]], 'Malformed release API'),
            ('string draft flag', [[dict(draft, draft='false')]], 'Malformed release API'),
        ]
        for label, pages, message in cases:
            with self.subTest(label=label):
                with self.assertRaisesRegex(ValueError, message):
                    release.remote_state(pages, tag)
        with self.assertRaisesRegex(ValueError, 'must match embedded version'):
            release.remote_state([[]], 'v0.0.1')

    def test_remote_state_guards(self):
        tag = 'v' + release.current()
        pages = {'missing': [[]], 'draft': [[self.remote_release(draft=True)]],
                 'published': [[self.remote_release()]]}
        allowed = {'writable': {'missing', 'draft'}, 'missing': {'missing'},
                   'draft': {'draft'}, 'published': {'published'}}
        for expect, valid in allowed.items():
            for state, response in pages.items():
                with self.subTest(expect=expect, state=state):
                    if state in valid:
                        self.assertEqual(release.remote_state(response, tag, expect), state)
                    else:
                        with self.assertRaisesRegex(ValueError, f'expected {expect}, found {state}'):
                            release.remote_state(response, tag, expect)

    def test_exact_draft_id(self):
        tag = 'v' + release.current()
        draft = self.remote_release(draft=True)
        other = dict(draft, id=9999, tag_name='v1.1.2', name=tag)
        self.assertEqual(release.draft_id([[other], [dict(draft, name='custom title')]], tag), 12345)
        for bad in (None, 0, -1, '12345', True):
            with self.subTest(id=bad):
                with self.assertRaisesRegex(ValueError, 'invalid draft release ID'):
                    release.draft_id([[dict(draft, id=bad)]], tag)
        with self.assertRaisesRegex(ValueError, 'expected draft, found published'):
            release.draft_id([[self.remote_release()]], tag)
        with self.assertRaisesRegex(ValueError, 'previous publication'):
            release.draft_id([[dict(draft, published_at='2026-12-17T00:00:00Z')]], tag)
        with self.assertRaisesRegex(ValueError, 'expected draft, found missing'):
            release.draft_id([[other]], tag)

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

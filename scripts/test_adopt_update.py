#!/usr/bin/env python3
"""Synthetic Git tests for adopting an automated update proposal."""

from __future__ import annotations

from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

SOURCE = Path(__file__).resolve().parent.parent


class AdoptUpdateTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        base = Path(self.temp.name)
        self.remote = base / 'remote.git'
        subprocess.run(('git', 'init', '-q', '--bare', '--initial-branch=main', str(self.remote)), check=True)
        self.root = base / 'maintainer'
        (self.root / 'scripts').mkdir(parents=True)
        for name in ('changelog.py', 'adopt-update.py'):
            shutil.copy2(SOURCE / 'scripts' / name, self.root / 'scripts' / name)
        (self.root / 'CHANGELOG.md').write_text('# Changelog\n\n## Unreleased\n\n')
        (self.root / 'go.mod').write_text('module fixture\n\nrequire example.test/dep v1.0.0\n')
        self.git('init', '-q', '--initial-branch=main')
        self.git('config', 'user.name', 'Fixture')
        self.git('config', 'user.email', 'fixture@example.test')
        self.git('remote', 'add', 'origin', str(self.remote))
        self.git('add', '.')
        self.git('commit', '-qm', 'baseline')
        self.git('push', '-q', 'origin', 'main')
        self.base = self.git('rev-parse', 'HEAD').stdout.strip()
        # An automated proposal: one commit without a changelog entry.
        self.git('checkout', '-q', '-b', 'proposal')
        (self.root / 'go.mod').write_text('module fixture\n\nrequire example.test/dep v1.1.0\n')
        self.git('commit', '-qam', 'Bump the go-modules group with 1 update')
        self.proposal = self.git('rev-parse', 'HEAD').stdout.strip()
        self.git('push', '-q', 'origin', 'proposal:refs/pull/7/head')
        self.git('checkout', '-q', 'main')
        self.git('branch', '-q', '-D', 'proposal')

    def git(self, *args: str, check: bool = True) -> subprocess.CompletedProcess[str]:
        return subprocess.run(('git', *args), cwd=self.root, capture_output=True, text=True, check=check)

    def run_script(self, name: str, *args: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run((sys.executable, 'scripts/' + name, *args), cwd=self.root, capture_output=True, text=True)

    def remote_main(self) -> str:
        return subprocess.run(('git', '--git-dir', str(self.remote), 'rev-parse', 'main'), capture_output=True, text=True, check=True).stdout.strip()

    def test_adoption_is_one_commit_with_update_and_entry_and_is_not_pushed(self) -> None:
        result = self.run_script('adopt-update.py', '7')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.git('rev-list', '--count', self.base + '..HEAD').stdout.strip(), '1')
        self.assertEqual(sorted(self.git('show', '--name-only', '--format=', 'HEAD').stdout.split()), ['CHANGELOG.md', 'go.mod'])
        self.assertIn('v1.1.0', (self.root / 'go.mod').read_text())
        self.assertRegex((self.root / 'CHANGELOG.md').read_text(), r'- \d{4}-\d{2}-\d{2} \[Changed\] Adopt update proposal #7: Bump the go-modules group with 1 update\.')
        self.assertIn('Bump the go-modules group', self.git('log', '-1', '--format=%s').stdout)
        self.assertEqual(self.run_script('changelog.py', 'check', '--base', self.base).returncode, 0)
        self.assertEqual(self.remote_main(), self.base)
        self.assertIn('Nothing was pushed', result.stdout)
        self.assertEqual(self.git('status', '--porcelain').stdout, '')

    def test_unadopted_proposal_commit_fails_the_check(self) -> None:
        self.git('fetch', '-q', 'origin', 'refs/pull/7/head')
        self.git('merge', '-q', '--ff-only', 'FETCH_HEAD')
        result = self.run_script('changelog.py', 'check', '--base', self.base)
        self.assertEqual(result.returncode, 1)
        self.assertIn(self.proposal[:12], result.stderr)

    def test_custom_kind_and_summary(self) -> None:
        result = self.run_script('adopt-update.py', '7', '--kind', 'Security', '--summary', 'Update the fixture dependency for an advisory.')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('[Security] Update the fixture dependency for an advisory.', (self.root / 'CHANGELOG.md').read_text())

    def test_dirty_outdated_wrong_branch_missing_and_conflicting_are_refused(self) -> None:
        (self.root / 'notes.txt').write_text('uncommitted\n')
        result = self.run_script('adopt-update.py', '7')
        self.assertEqual(result.returncode, 1)
        self.assertIn('uncommitted changes', result.stderr)
        (self.root / 'notes.txt').unlink()

        self.git('checkout', '-q', '-b', 'topic')
        self.assertIn('Check out main', self.run_script('adopt-update.py', '7').stderr)
        self.git('checkout', '-q', 'main')

        self.assertIn('Cannot fetch proposal #99', self.run_script('adopt-update.py', '99').stderr)

        # A local commit not on the remote: the branch is not equal to its remote.
        (self.root / 'local.txt').write_text('local\n')
        self.git('add', 'local.txt')
        self.git('commit', '-qm', 'local work')
        self.assertIn('differs from origin/main', self.run_script('adopt-update.py', '7').stderr)
        self.git('reset', '-q', '--hard', self.base)

        # The default branch moved on the same line: the proposal no longer applies.
        (self.root / 'go.mod').write_text('module fixture\n\nrequire example.test/dep v2.0.0\n')
        self.git('commit', '-qam', 'manual bump')
        self.git('push', '-q', 'origin', 'main')
        head = self.git('rev-parse', 'HEAD').stdout
        result = self.run_script('adopt-update.py', '7')
        self.assertEqual(result.returncode, 1)
        self.assertIn('does not apply', result.stderr)
        self.assertEqual(self.git('rev-parse', 'HEAD').stdout, head)
        self.assertEqual(self.git('status', '--porcelain').stdout, '')

    def test_already_adopted_proposal_changes_nothing(self) -> None:
        self.assertEqual(self.run_script('adopt-update.py', '7').returncode, 0)
        self.git('push', '-q', 'origin', 'main')
        result = self.run_script('adopt-update.py', '7')
        self.assertEqual(result.returncode, 1)
        self.assertIn('already adopted', result.stderr)


if __name__ == '__main__':
    unittest.main()

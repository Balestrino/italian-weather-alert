#!/usr/bin/env python3
"""Adopt an automated update proposal as one commit that carries a changelog entry.

A proposal's own commit has no dated entry, so the changelog check rejects it by
design. This command squashes the proposal onto the default branch, records the
entry and commits. It never pushes: review the commit, then push it yourself.
"""

from __future__ import annotations

import argparse
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


class AdoptionError(RuntimeError):
    """A condition the maintainer can correct."""


def git(*args: str, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(('git', *args), cwd=ROOT, capture_output=True, text=True, check=check)


def adopt(number: int, remote: str, branch: str, kind: str, summary: str | None) -> str:
    if git('symbolic-ref', '--short', 'HEAD', check=False).stdout.strip() != branch:
        raise AdoptionError(f'Check out {branch} before adopting a proposal.')
    if git('status', '--porcelain').stdout.strip():
        raise AdoptionError('The working tree has uncommitted changes; commit or stash them first.')
    if git('fetch', '--quiet', remote, branch, check=False).returncode:
        raise AdoptionError(f'Cannot fetch {branch} from {remote}.')
    if git('rev-parse', 'HEAD').stdout != git('rev-parse', 'FETCH_HEAD').stdout:
        raise AdoptionError(f'{branch} differs from {remote}/{branch}; pull or push first.')
    if git('fetch', '--quiet', remote, f'refs/pull/{number}/head', check=False).returncode:
        raise AdoptionError(f'Cannot fetch proposal #{number} from {remote}.')
    proposal = git('rev-parse', 'FETCH_HEAD').stdout.strip()
    title = git('log', '-1', '--format=%s', proposal).stdout.strip()
    if git('merge', '--squash', '--quiet', proposal, check=False).returncode:
        git('reset', '--hard', '--quiet', 'HEAD')
        raise AdoptionError(f'Proposal #{number} does not apply to {branch}; ask for it to be rebased and retry.')
    if not git('diff', '--cached', '--name-only').stdout.strip():
        raise AdoptionError(f'Proposal #{number} changes nothing on {branch}; it is already adopted.')
    entry = summary or f'Adopt update proposal #{number}: {title}.'
    recorded = subprocess.run((sys.executable, str(ROOT / 'scripts/changelog.py'), 'record', '--kind', kind, '--summary', entry),
                              cwd=ROOT, capture_output=True, text=True)
    if recorded.returncode:
        git('reset', '--hard', '--quiet', 'HEAD')
        raise AdoptionError('The changelog entry could not be recorded: ' + recorded.stderr.strip())
    message = f'{title}\n\nAdopts update proposal #{number} ({proposal[:12]}) with its changelog entry.'
    committed = git('commit', '--quiet', '-m', message, check=False)
    if committed.returncode:
        git('reset', '--hard', '--quiet', 'HEAD')
        raise AdoptionError('The adoption commit failed: ' + committed.stderr.strip())
    return git('rev-parse', '--short', 'HEAD').stdout.strip()


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('number', type=int, help='pull request number of the proposal')
    parser.add_argument('--remote', default='origin')
    parser.add_argument('--branch', default='main', help='default branch that receives the commit')
    parser.add_argument('--kind', default='Changed', choices=('Added', 'Changed', 'Fixed', 'Removed', 'Security'))
    parser.add_argument('--summary', help='changelog summary; defaults to the proposal title')
    args = parser.parse_args()
    try:
        commit = adopt(args.number, args.remote, args.branch, args.kind, args.summary)
    except AdoptionError as error:
        print(error, file=sys.stderr)
        return 1
    print(f'Adopted proposal #{args.number} as {commit}. Nothing was pushed: run the checks, then push {args.branch}.')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())

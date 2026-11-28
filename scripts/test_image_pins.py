#!/usr/bin/env python3
"""Synthetic checks for image and action pins."""

from __future__ import annotations

from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
from image_pins import (PinError, check_actions, compose_images, dockerfile_images,  # noqa: E402
                        pinned, tag_mismatches, tagged_test_images, validate_pins, workflow_actions)

DIGEST = 'a' * 64
COMPOSE = f'''services:
  public:
    image: ${{IWA_APP_IMAGE:-iwa-app:local}}
  postgres:
    image: postgres:16-alpine@sha256:{DIGEST}
  rustfs:
    image: rustfs/rustfs:1.0.7@sha256:{DIGEST}
'''
DOCKERFILE = f'FROM golang:1.27.4-alpine@sha256:{DIGEST} AS build\nRUN true\nFROM alpine:3.22@sha256:{DIGEST}\nCOPY --from=build /a /a\n'
WORKFLOW = f'jobs:\n  go:\n    steps:\n      - uses: actions/checkout@{"b" * 40} # v7.0.1\n      - uses: ./local-action\n'
TEST = 'run("--pull=never", "postgres:16-alpine")\nrun("rustfs/rustfs:1.0.7")\n'


def repository(directory: str, **overrides: str) -> Path:
    root = Path(directory)
    files = {'compose.yaml': COMPOSE, 'Dockerfile': DOCKERFILE, '.github/workflows/ci.yml': WORKFLOW,
             'internal/storage/storage_integration_test.go': TEST, 'deploy/compose.staging.yaml': 'services:\n  public:\n    image: ${IWA_APP_IMAGE}\n'}
    files.update(overrides)
    for name, text in files.items():
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
    return root


class ImagePinTests(unittest.TestCase):
    def test_parsing_skips_application_images_stages_and_local_actions(self):
        self.assertEqual(compose_images(COMPOSE), [f'postgres:16-alpine@sha256:{DIGEST}', f'rustfs/rustfs:1.0.7@sha256:{DIGEST}'])
        self.assertEqual(dockerfile_images(DOCKERFILE + 'FROM build AS again\nFROM scratch\n'),
                         [f'golang:1.27.4-alpine@sha256:{DIGEST}', f'alpine:3.22@sha256:{DIGEST}'])
        self.assertEqual([action for action, _ in workflow_actions(WORKFLOW)], ['actions/checkout@' + 'b' * 40])
        self.assertEqual(pinned(compose_images(COMPOSE), 'compose.yaml')['rustfs/rustfs'], ('1.0.7', DIGEST))

    def test_repository_with_pins_and_matching_tags_passes(self):
        with tempfile.TemporaryDirectory() as directory:
            root = repository(directory)
            validate_pins(root)
            self.assertEqual(sorted(tagged_test_images(root)), ['postgres', 'rustfs/rustfs'])

    def test_unpinned_or_mismatched_references_fail_and_are_named(self):
        cases = {
            'compose image by tag': ({'compose.yaml': COMPOSE.replace(f'postgres:16-alpine@sha256:{DIGEST}', 'postgres:16-alpine')}, 'postgres:16-alpine without'),
            'compose image by digest only': ({'compose.yaml': COMPOSE.replace('rustfs/rustfs:1.0.7@', 'rustfs/rustfs@')}, 'rustfs/rustfs@sha256'),
            'overlay image by tag': ({'deploy/compose.production.yaml': 'services:\n  proxy:\n    image: caddy:2\n'}, 'caddy:2'),
            'base image by tag': ({'Dockerfile': DOCKERFILE.replace(f'alpine:3.22@sha256:{DIGEST}', 'alpine:3.22')}, 'alpine:3.22 without'),
            'action by tag': ({'.github/workflows/ci.yml': WORKFLOW.replace('@' + 'b' * 40 + ' # v7.0.1', '@v7')}, 'actions/checkout@v7'),
            'action without version comment': ({'.github/workflows/ci.yml': WORKFLOW.replace(' # v7.0.1', '')}, 'version comment'),
            'test names another version': ({'internal/storage/storage_integration_test.go': TEST.replace('1.0.7', '1.0.0')}, 'rustfs/rustfs:1.0.0'),
            'workflow pulls another version': ({'.github/workflows/coverage.yml': WORKFLOW + '      - run: docker pull postgres:17-alpine\n'}, 'postgres:17-alpine'),
            'script names another version': ({'scripts/smoke.py': "IMAGE = 'postgres:15-alpine'\n"}, 'postgres:15-alpine'),
        }
        for name, (overrides, message) in cases.items():
            with self.subTest(name), tempfile.TemporaryDirectory() as directory:
                with self.assertRaisesRegex(PinError, message):
                    validate_pins(repository(directory, **overrides))

    def test_tag_matching_ignores_pinned_and_unrelated_names(self):
        pins = {'postgres': ('16-alpine', DIGEST)}
        self.assertEqual(tag_mismatches(f'postgres:16-alpine postgres:16-alpine@sha256:{DIGEST} mypostgres:9 host postgres:5432/db', pins), [])
        self.assertEqual(tag_mismatches('postgres:17 postgres:16', pins), ['postgres:17', 'postgres:16'])

    def test_action_pin_requires_commit_and_version(self):
        check_actions([('actions/setup-go@' + 'c' * 40, ' # v7.1.0')], 'ci.yml')
        for action, rest in [('actions/setup-go@v7', ' # v7'), ('actions/setup-go@' + 'c' * 39, ' # v7.1.0'), ('actions/setup-go@' + 'c' * 40, ' # latest')]:
            with self.assertRaises(PinError):
                check_actions([(action, rest)], 'ci.yml')


if __name__ == '__main__':
    unittest.main()

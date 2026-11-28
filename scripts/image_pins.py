#!/usr/bin/env python3
"""Find third-party image and action references and check that they are pinned."""

from __future__ import annotations

from pathlib import Path
import re

IMAGE_PIN = re.compile(r'(?P<name>[a-z0-9][a-z0-9./_-]*):(?P<tag>[A-Za-z0-9][A-Za-z0-9._-]*)@sha256:(?P<digest>[0-9a-f]{64})\Z')
ACTION_PIN = re.compile(r'[\w.-]+/[\w./-]+@[0-9a-f]{40}\Z')
VERSION_COMMENT = re.compile(r'#\s*v\d+(\.\d+)*\b')
# Files that name images by plain tag: integration tests, helper scripts, workflows.
TAG_USERS = ('cmd/**/*_test.go', 'internal/**/*_test.go', 'api/**/*_test.go', 'scripts/*.py', 'scripts/*.sh', '.github/workflows/*.yml')


class PinError(RuntimeError):
    """A reference that is not pinned, or a tag that differs from its pin."""


def compose_images(text: str) -> list[str]:
    """Third-party images; application images are selected through variables."""
    images = re.findall(r'^\s*image:\s*(\S+)\s*$', text, re.MULTILINE)
    return [image for image in images if not image.startswith('${')]


def dockerfile_images(text: str) -> list[str]:
    stages, images = set(), []
    for match in re.finditer(r'^FROM\s+(?:--\S+\s+)*(\S+)(?:\s+AS\s+(\S+))?\s*$', text, re.MULTILINE | re.IGNORECASE):
        if match.group(1) not in stages and match.group(1) != 'scratch':
            images.append(match.group(1))
        if match.group(2):
            stages.add(match.group(2))
    return images


def workflow_actions(text: str) -> list[tuple[str, str]]:
    """Each third-party action with the rest of its line (the version comment)."""
    found = re.findall(r'^\s*(?:-\s*)?uses:\s*(\S+)(.*)$', text, re.MULTILINE)
    return [(action, rest) for action, rest in found if not action.startswith('./')]


def pinned(images: list[str], source: str) -> dict[str, tuple[str, str]]:
    """Map image name to (tag, digest); raise on an unpinned reference."""
    pins = {}
    for image in images:
        match = IMAGE_PIN.fullmatch(image)
        if not match:
            raise PinError(f'{source} references {image} without a tag and digest pin.')
        pins[match['name']] = (match['tag'], match['digest'])
    return pins


def check_actions(actions: list[tuple[str, str]], source: str) -> None:
    for action, rest in actions:
        if not ACTION_PIN.fullmatch(action) or not VERSION_COMMENT.search(rest):
            raise PinError(f'{source} uses {action} without a commit pin and version comment.')


def tag_mismatches(text: str, pins: dict[str, tuple[str, str]]) -> list[str]:
    """Plain name:tag references whose tag differs from the pinned one."""
    wrong = []
    for name, (tag, _) in pins.items():
        for found in re.findall(r'(?<![\w./-])' + re.escape(name) + r':([A-Za-z0-9][A-Za-z0-9._-]*)(?!@sha256:|[\w.-])', text):
            # host:port pairs such as postgres:5432 are not image references.
            if found != tag and not (found.isdigit() and len(found) >= 3):
                wrong.append(f'{name}:{found}')
    return wrong


def compose_pins(root: Path) -> dict[str, tuple[str, str]]:
    return pinned(compose_images((root / 'compose.yaml').read_text()), 'compose.yaml')


def tagged_test_images(root: Path) -> dict[str, tuple[str, str]]:
    """Pinned images that integration tests start by plain tag."""
    pins = compose_pins(root)
    sources = ''.join(path.read_text() for pattern in TAG_USERS[:3] for path in root.glob(pattern))
    return {name: pin for name, pin in pins.items() if re.search(r'(?<![\w./-])' + re.escape(name) + ':', sources)}


def validate_pins(root: Path) -> None:
    pins = compose_pins(root)
    for overlay in sorted((root / 'deploy').glob('compose*.yaml')):
        pinned(compose_images(overlay.read_text()), str(overlay.relative_to(root)))
    pinned(dockerfile_images((root / 'Dockerfile').read_text()), 'Dockerfile')
    for workflow in sorted((root / '.github/workflows').glob('*.yml')):
        check_actions(workflow_actions(workflow.read_text()), str(workflow.relative_to(root)))
    for pattern in TAG_USERS:
        for path in sorted(root.glob(pattern)):
            if path.name in ('image_pins.py', 'test_image_pins.py'):
                continue
            wrong = tag_mismatches(path.read_text(), pins)
            if wrong:
                raise PinError(f'{path.relative_to(root)} names {wrong[0]}, which differs from the pinned version.')

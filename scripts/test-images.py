#!/usr/bin/env python3
"""Obtain the pinned images integration tests use and tag them with plain names.

Integration tests start containers by tag with --pull=never. This reads the
pinned references from compose.yaml, pulls each by digest when it is not
already present, and tags it with the name the tests use.
"""

from __future__ import annotations

import argparse
from pathlib import Path
import subprocess
import sys

from image_pins import PinError, tagged_test_images

ROOT = Path(__file__).resolve().parents[1]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--list', action='store_true', help='print the references without contacting Docker')
    args = parser.parse_args()
    try:
        images = tagged_test_images(ROOT)
    except PinError as error:
        print(error, file=sys.stderr)
        return 1
    for name, (tag, digest) in sorted(images.items()):
        reference = f'{name}@sha256:{digest}'
        print(f'{name}:{tag} <- {reference}')
        if args.list:
            continue
        if subprocess.run(['docker', 'image', 'inspect', reference], capture_output=True).returncode:
            subprocess.run(['docker', 'pull', reference], check=True)
        subprocess.run(['docker', 'tag', reference, f'{name}:{tag}'], check=True)
    return 0


if __name__ == '__main__':
    raise SystemExit(main())

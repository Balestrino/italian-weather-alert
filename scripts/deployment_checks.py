#!/usr/bin/env python3
"""Validate templates or inspect one selected installation without changing it."""

from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import urllib.error
import urllib.request

from environment_config import (ADMIN_ORIGIN, APPLICATIONS, CORE, ROOT, PROJECTS, DIGEST,
                                Environment, EnvironmentError, admin_origin, docker_json,
                                inspect_boundaries, listener_origin)
from image_pins import PinError, validate_pins


def validate_admin_origin(environment: Environment, config: dict) -> None:
    # Ask Compose to parse the selected env file independently of YAML wiring.
    # Never print this output, which can include unrelated private settings.
    entries = environment.capture('--profile', '*', 'config', '--environment')
    intended = admin_origin(entries.decode(errors='replace').splitlines()) or ''
    for role, service in config['services'].items():
        values = service.get('environment') or {}
        if role == 'admin':
            if values.get(ADMIN_ORIGIN) != intended:
                raise EnvironmentError(f'{ADMIN_ORIGIN} missing or different from selected settings (value withheld).')
        elif ADMIN_ORIGIN in values:
            raise EnvironmentError(f'Only admin may receive {ADMIN_ORIGIN} (value withheld).')
    if not intended:
        return
    # Match the Go startup contract before a running admin is replaced.
    host, separator, port = intended.removeprefix('https://').partition(':')
    labels = host.split('.')
    if (not intended.startswith('https://') or len(host) > 253 or len(labels) < 2
            or re.fullmatch(r'[0-9]+|0x[0-9a-f]*', labels[-1])
            or not all(re.fullmatch(r'[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?', label) for label in labels)
            or (separator and (not re.fullmatch(r'[1-9][0-9]{0,4}', port) or int(port) > 65535 or port == '443'))):
        raise EnvironmentError(f'{ADMIN_ORIGIN} must be one canonical HTTPS origin (value withheld).')


def validate_config(environment: Environment, config: dict) -> None:
    if config['name'] != environment.project:
        raise EnvironmentError('Resolved Compose project differs from the selected environment.')
    for name in APPLICATIONS:
        if config['services'][name].get('environment', {}).get('IWA_ENVIRONMENT') != environment.name:
            raise EnvironmentError(f'{name} runtime environment must match the selected Compose environment.')
    for name in ('public', 'admin'):
        listener_origin(config, name)
    validate_admin_origin(environment, config)
    validate_topology(config)
    public = config['services']['public']
    expected = {'public_postgres_password', 'crawl_token', 'public_cursor_key'}
    if public['environment'].get('IWA_PUBLIC_COPY_ACCESS_ENABLED') == 'true':
        expected.update(('public_rustfs_access_key', 'public_rustfs_secret_key'))
    if ({item['source'] for item in public['secrets']} != expected or
            public['environment']['IWA_POSTGRES_PASSWORD_FILE'] != '/run/secrets/public_postgres_password'):
        raise EnvironmentError('Unexpected public service credentials.')
    for key in expected:
        path = Path(config['secrets'][key]['file']).resolve()
        if path.name != key or any(path == Path(config['secrets'][other]['file']).resolve()
                                   for other in ('postgres_password', 'admin_password', 'rustfs_access_key', 'rustfs_secret_key')):
            raise EnvironmentError('Public credential aliases a privileged secret.')
    admin = config['services']['admin']
    if (admin['environment'].get('IWA_ADMIN_PASSWORD_FILE') != '/run/secrets/admin_password' or
            not {'admin_password', 'public_postgres_password'} <= {s['source'] for s in admin['secrets']}):
        raise EnvironmentError('Missing admin password file setting.')
    for name, service in config['services'].items():
        if service.get('restart') != 'unless-stopped':
            raise EnvironmentError(f'{name} lacks the expected restart policy.')
        if name not in ('public', 'admin') and service.get('ports'):
            raise EnvironmentError(f'{name} publishes an internal host port.')
        if name in APPLICATIONS and environment.name != 'development' and service.get('build'):
            raise EnvironmentError('Release environments must not build application images.')
        if environment.name == 'production':
            if int(service.get('mem_limit', 0)) <= 0 or not 0 < service.get('cpus', 0) <= 1.5 or not 0 < service.get('pids_limit', 0) <= 512:
                raise EnvironmentError(f'Production {name} resource ceilings are missing or invalid.')
    for name, volume in config.get('volumes', {}).items():
        if volume['name'] != environment.project + '_' + name:
            raise EnvironmentError('Named volume differs from the selected project namespace.')


def validate_topology(config: dict) -> None:
    """The crawler reaches only its callers; administration only its ingress."""
    members: dict[str, set[str]] = {}
    for name, service in config['services'].items():
        for network in service.get('networks') or {}:
            members.setdefault(network, set()).add(name)
    for network in ('backend', 'crawl'):
        if not config.get('networks', {}).get(network, {}).get('internal'):
            raise EnvironmentError(f'The {network} network must be internal.')
    if 'crawl4ai' in members.get('backend', set()) or set(config['services']['crawl4ai'].get('networks') or {}) != {'crawl', 'crawl_egress'}:
        raise EnvironmentError('The crawler must join only its crawl and egress networks, never the data network.')
    crawler = config['services']['crawl4ai']
    if crawler.get('cap_drop') != ['ALL'] or 'no-new-privileges:true' not in (crawler.get('security_opt') or []) or not 0 < int(crawler.get('pids_limit') or 0) <= 512:
        raise EnvironmentError('The crawler must drop all capabilities, forbid new privileges and bound its processes.')
    if str((crawler.get('environment') or {}).get('CRAWL4AI_ALLOW_INTERNAL_URLS', 'false')).lower() == 'true':
        raise EnvironmentError('The crawler must keep refusing internal addresses; do not allow internal URLs.')
    if not members.get('crawl', set()) <= {'public', 'admin', 'worker', 'crawl4ai'}:
        raise EnvironmentError('Only the crawler and its callers may join the crawl network.')
    for name in ('postgres', 'rustfs'):
        if set(config['services'][name].get('networks') or {}) != {'backend'}:
            raise EnvironmentError(f'{name} must join only the data network.')
    admin = config['services']['admin']
    if members.get('admin_ingress') != {'admin'} or 'listeners' in (admin.get('networks') or {}):
        raise EnvironmentError('Only the administrative service may join its ingress network, and it must not join the public listener network.')
    host = admin.get('environment', {}).get('IWA_LISTEN', '').rsplit(':', 1)[0]
    aliases = {network: settings.get('aliases') or [] for network, settings in (admin.get('networks') or {}).items() if settings}
    if not host or host not in aliases.get('admin_ingress', []) or any(host in names for network, names in aliases.items() if network != 'admin_ingress'):
        raise EnvironmentError('The administrative listener must bind to an alias that exists only on its ingress network.')


def validate_background_selection(environment: Environment, config: dict) -> None:
    """Resolve profiles without starting services or requiring provider keys."""
    production = environment.name == 'production'
    worker_profile = 'production-worker' if production else 'processing-worker'
    for service, profile in (('worker', worker_profile), ('backup', 'application-backup')):
        if config['services'].get(service, {}).get('profiles') != [profile]:
            raise EnvironmentError(f'{environment.name} {service} must use only the {profile} profile.')
    default = set() if production else set(CORE)
    core_options = ('--profile', 'production') if production else ()
    selections = [((), default),
                  (core_options + ('--profile', worker_profile), set(CORE) | {'worker'}),
                  (core_options + ('--profile', 'application-backup'), set(CORE) | {'backup'})]
    if production:
        selections += [(('--profile', 'production'), set(CORE)),
                       (('--profile', 'processing-worker'), set())]
    for options, expected in selections:
        selected = set(json.loads(environment.capture(*options, 'config', '--format', 'json'))['services'])
        if selected != expected:
            raise EnvironmentError(f'{environment.name} background service selection differs for {options or "default startup"}: ' + ', '.join(sorted(selected ^ expected)))


def templates() -> None:
    try:
        validate_pins(ROOT)
    except PinError as error:
        raise EnvironmentError(str(error)) from error
    configs = {}
    for name in PROJECTS:
        environment = Environment(name, example=True)
        config = environment.config(all_services=True)
        validate_config(environment, config)
        validate_background_selection(environment, config)
        configs[name] = config
    production = Environment('production', example=True)
    if production.config()['services']:
        raise EnvironmentError('Production preparation activates services by default.')
    for volume in ('postgres_data', 'rustfs_data'):
        if len({c['volumes'][volume]['name'] for c in configs.values()}) != 3:
            raise EnvironmentError('Example environments share a named volume.')
    for secret in configs['development']['secrets']:
        paths = {c['secrets'][secret]['file'] for c in configs.values()}
        if len(paths) != 3:
            raise EnvironmentError('Example environments share a secret path.')
        for name, config in configs.items():
            if not Path(config['secrets'][secret]['file']).is_relative_to(ROOT / f'.local/{name}/secrets'):
                raise EnvironmentError('Example secret path is outside its environment directory.')
    ports = {listener_origin(c, role) for c in configs.values() for role in ('public', 'admin')}
    if len(ports) != 6:
        raise EnvironmentError('Example environments share a listener port.')
    core_memory = sum(int(configs['production']['services'][s]['mem_limit']) for s in CORE)
    if core_memory > 4 * 1024**3:
        raise EnvironmentError('Production core memory ceilings exceed the template budget.')
    print('PASS: pinned images and actions, example topology, crawler and administrative network isolation, isolated paths/volumes/ports, restart policies, opt-in workers, image-only staging/production and production ceilings.')
    print('Production example is prepared with no default active services; its image placeholder is not deployment-ready. Host recovery and capacity are not verified by this check.')


def request(origin: str, path: str) -> tuple[int, bytes]:
    try:
        with urllib.request.urlopen(origin + path, timeout=8) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as response:
        return response.code, response.read()


def check_http(config: dict) -> list[bytes]:
    responses = []
    for role in ('public', 'admin'):
        origin = listener_origin(config, role)
        paths = [('/health/ready', 200), ('/admin/status', 404 if role == 'public' else 401)]
        if role == 'public':
            paths += [('/config', 404), ('/debug/vars', 404)]
        for path, expected in paths:
            status, body = request(origin, path)
            if status != expected:
                raise EnvironmentError(f'{role} {path} returned {status}; expected {expected}.')
            responses.append(body)
    return responses


def used_secret_paths(config: dict, running: set[str]) -> set[Path]:
    return {Path(config['secrets'][s['source']]['file']) for role in running
            for s in config['services'][role].get('secrets', [])}


def check_secret_files(config: dict, running: set[str], containers: list[dict] = ()) -> None:
    for path in used_secret_paths(config, running):
        if not path.is_file() or not os.access(path, os.R_OK) or not path.read_bytes().strip():
            raise EnvironmentError('An active service secret is missing, empty or unreadable (value withheld).')
        # Container secrets are bind mounted; ownership/modes or an ACL must
        # allow the container UID to read. Do not alter existing custom ACLs.
        if not containers and not path.stat().st_mode & 0o004:
            print('CHECK: a secret lacks world-read permission; verify the mounted file is readable by its container UID or custom ACL (path/value withheld).')
    for container in containers:
        labels = container['Config'].get('Labels') or {}
        role = labels.get('com.docker.compose.service')
        if not container['State']['Running'] or labels.get('com.docker.compose.oneoff', 'false').lower() == 'true':
            continue
        for secret in config['services'][role].get('secrets', []):
            target = secret.get('target', secret['source'])
            target = target if target.startswith('/') else '/run/secrets/' + target
            result = subprocess.run(['docker', 'exec', container['Id'], 'sh', '-c', 'test -r "$1"', 'sh', target], capture_output=True)
            if result.returncode:
                raise EnvironmentError(f'{role} cannot read a mounted secret as its configured container user; repair that file\'s permissions or ACL (value withheld).')


CONNECT = 'import socket,sys; socket.create_connection((sys.argv[1], int(sys.argv[2])), 3).close()'
RESOLVE = 'import socket,sys; socket.gethostbyname(sys.argv[1])'


def probe(container: str, *command: str) -> bool:
    """Run a read-only probe inside a container; True when it succeeds."""
    try:
        return subprocess.run(['docker', 'exec', container, *command], capture_output=True, timeout=30).returncode == 0
    except subprocess.TimeoutExpired:
        return False


def check_isolation(config: dict, containers: list[dict]) -> None:
    """Probe, without changing anything, what the crawler and neighbours can reach."""
    running = {}
    for container in containers:
        labels = container['Config'].get('Labels') or {}
        if container['State']['Running'] and labels.get('com.docker.compose.oneoff', 'false').lower() != 'true':
            running[labels.get('com.docker.compose.service')] = container
    crawler, admin, public = running.get('crawl4ai'), running.get('admin'), running.get('public')
    if crawler:
        # A control that must succeed proves the probe itself works in this image.
        if not probe(crawler['Id'], 'python3', '-c', RESOLVE, 'crawl4ai'):
            raise EnvironmentError('The crawler isolation probe could not run; isolation is unverified.')
        for name in ('postgres', 'rustfs'):
            if probe(crawler['Id'], 'python3', '-c', RESOLVE, name):
                raise EnvironmentError(f'The crawler can resolve {name}; recreate the stack to adopt the isolated networks.')
    if not admin:
        return
    port = config['services']['admin']['environment']['IWA_LISTEN'].rsplit(':', 1)[1]
    ingress = config['networks']['admin_ingress']['name']
    addresses = [settings['IPAddress'] for network, settings in (admin['NetworkSettings'].get('Networks') or {}).items()
                 if network != ingress and settings.get('IPAddress')]
    # Controls that must succeed prove each connection probe works in its image.
    if crawler and public and not probe(crawler['Id'], 'python3', '-c', CONNECT, 'public', '8080'):
        raise EnvironmentError('The crawler connection probe could not run; administrative isolation is unverified.')
    if public and crawler and not probe(public['Id'], 'nc', '-z', '-w', '3', 'crawl4ai', '11235'):
        raise EnvironmentError('The listener connection probe could not run; administrative isolation is unverified.')
    for address in addresses:
        if crawler and probe(crawler['Id'], 'python3', '-c', CONNECT, address, port):
            raise EnvironmentError('The crawler can connect to the administrative listener; recreate the stack to adopt its ingress network.')
        if public and probe(public['Id'], 'nc', '-z', '-w', '3', address, port):
            raise EnvironmentError('A neighbouring container can reach the administrative listener; recreate the stack to adopt its ingress network.')
    print('Isolation: the crawler resolves neither data service and no neighbouring container reaches the administrative listener.')


def check_runtime(environment: Environment, config: dict) -> None:
    containers = environment.containers()
    if environment.name == 'production' and not containers:
        print('PREPARED: no production containers; runtime readiness and reboot recovery remain unverified.')
        return
    running = inspect_boundaries(environment, config, containers)
    check_secret_files(config, running, containers)
    check_http(config)
    check_isolation(config, containers)
    revision = 'unavailable (archive download)'
    result = subprocess.run(['git', '-C', str(environment.root), 'rev-parse', 'HEAD'], capture_output=True, text=True) if (environment.root / '.git').exists() else None
    if result and result.returncode == 0:
        revision = result.stdout.strip()
    print('Checkout revision:', revision)
    policy_mismatches = []
    for container in containers:
        labels = container['Config'].get('Labels') or {}
        role = labels['com.docker.compose.service']
        if not container['State']['Running'] or labels.get('com.docker.compose.oneoff', 'false').lower() == 'true':
            continue
        actual_policy = container['HostConfig']['RestartPolicy']['Name']
        if actual_policy != config['services'][role]['restart']:
            policy_mismatches.append(role)
        health = container['State'].get('Health', {}).get('Status')
        if health and health != 'healthy':
            raise EnvironmentError(f'{role} container health is {health}.')
        if role in APPLICATIONS:
            image = docker_json('image', 'inspect', container['Image'])[0]
            image_revision = (image['Config'].get('Labels') or {}).get('org.opencontainers.image.revision', 'unknown')
            configured = config['services'][role]['image']
            configured_image = docker_json('image', 'inspect', configured)[0]
            print(f'{role}: configured={configured}; running_revision={image_revision}; matches_checkout={image_revision == revision}; matches_configured_image={container["Image"] == configured_image["Id"]}')
            if container['Image'] != configured_image['Id']:
                raise EnvironmentError(f'{role} running image differs from its configured image; deploy deliberately before release validation.')
    if policy_mismatches:
        raise EnvironmentError('Runtime restart policies need a planned rollout for: ' + ', '.join(sorted(policy_mismatches)))
    print(f'PASS: {environment.name} runtime readiness, project/mount/port identity, health and restart policies. No services changed; a host reboot is not proven by this check.')


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--environment', choices=PROJECTS)
    parser.add_argument('--runtime', action='store_true')
    args = parser.parse_args()
    if args.runtime and not args.environment:
        parser.error('--runtime requires --environment')
    try:
        if args.environment:
            environment = Environment(args.environment)
            config = environment.config(all_services=True)
            validate_config(environment, config)
            validate_background_selection(environment, config)
            selected = config['services']['admin']['image']
            print(f'PASS: {environment.name} local configuration; project={environment.project}; application_image={selected}')
            if environment.name == 'production':
                if not DIGEST.fullmatch(selected) and selected != 'ghcr.io/balestrino/italian-weather-alert@sha256:REPLACE_WITH_APPROVED_DIGEST':
                    raise EnvironmentError('Production image selection is invalid; use an approved GHCR SHA-256 digest or the documented preparation placeholder.')
                print('IMAGE SELECTED: verify registry availability and operator approval before deployment.' if DIGEST.fullmatch(selected) else 'PREPARED: select an approved production digest before image operations.')
            if args.runtime:
                check_runtime(environment, config)
        else:
            templates()
        return 0
    except (EnvironmentError, OSError, ValueError) as error:
        print(str(error) if isinstance(error, EnvironmentError) else 'Check failed; inspect Docker availability and selected environment readiness (private output withheld).', file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())

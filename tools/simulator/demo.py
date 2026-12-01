#!/usr/bin/env python3
"""Run the Go simulator using a private Docker verification env, without sourcing shell code."""
import argparse
import os
from pathlib import Path
from urllib.parse import urlparse

ROOT = Path(__file__).resolve().parents[2]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('command', choices=['prepare', 'smoke', 'continuous'])
parser.add_argument('--env-file', required=True)
parser.add_argument('--fixture', default='/tmp/ecom-simulator.fixture.json')
parser.add_argument('--users', type=int, default=2)
parser.add_argument('--scenario', choices=['mixed', 'browse', 'cod_cancel', 'cod_delivery', 'mock_retry', 'negative'], default='mixed')
parser.add_argument('--duration')
parser.add_argument('--pace')
parser.add_argument('--max-orders', type=int)
parser.add_argument('--report')
args = parser.parse_args()
path = Path(args.env_file)
if path.is_symlink() or not path.is_file() or path.stat().st_mode & 0o077:
    raise SystemExit('Select a private regular env file (0600)')
values = dict(line.split('=', 1) for line in path.read_text().splitlines() if '=' in line and not line.startswith('#'))
dsn = values.get('TEST_DATABASE_URL') or values.get('DATABASE_URL', '')
database = urlparse(dsn).path.removeprefix('/')
if not database.endswith('_test'):
    raise SystemExit('Simulator requires an explicit *_test database env; existing development env is not accepted')
binary = ROOT / 'was/bin/ecom'
if not binary.is_file():
    raise SystemExit('Build the CLI first with make build')
command = [str(binary), '--config', str(ROOT / 'tools/simulator/config.example.toml'), '--env', 'test', 'simulate']
if args.command == 'prepare':
    command += ['prepare', '--database', database, '--fixture', args.fixture,
                '--base-url', 'http://127.0.0.1:' + values.get('API_PORT', '8080'),
                '--origin', 'http://127.0.0.1:' + values.get('FRONTEND_PORT', '8081'), '--users', str(args.users)]
else:
    command += ['run', '--fixture', args.fixture, '--mode', args.command if args.command == 'smoke' else 'continuous',
                '--scenario', args.scenario, '--duration', args.duration or ('10m' if args.command == 'smoke' else '0s')]
    if args.pace is not None:
        command += ['--pace', args.pace]
    if args.max_orders is not None:
        command += ['--max-orders', str(args.max_orders)]
    if args.report:
        command += ['--report', args.report]
# Replace the wrapper so signals and exit codes belong to the Go runner directly.
os.execve(binary, command, os.environ | values | {'APP_ENV': 'test', 'TEST_DATABASE_URL': dsn, 'ECOM_CONFIG': ''})

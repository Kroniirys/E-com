"""Run Phase06 verification only on an explicitly isolated Compose project."""
import argparse
import base64
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import time
import urllib.error
import urllib.request
from verification_scope import isolated_database_url, restore_database_url
import uuid

root = Path(__file__).resolve().parents[1]
p = argparse.ArgumentParser()
p.add_argument('--env-file', required=True)
p.add_argument('--project', default='ecom-phase06-verify')
p.add_argument('--action', choices=['regression', 'docker', 'benchmark', 'browser'], required=True)
p.add_argument('--evidence', default='docs/evidence/phase-06')
a = p.parse_args()
if not re.fullmatch(r'ecom-phase06-[a-z0-9-]+', a.project):
    raise SystemExit('Refusing non-Phase06 project')
v = dict(line.split('=', 1) for line in Path(a.env_file).read_text().splitlines() if '=' in line and not line.startswith('#'))
if not re.fullmatch(r'ecom_phase06_[a-z0-9_]*test', v.get('POSTGRES_DB', '')):
    raise SystemExit('Refusing non-Phase06 test database')
database_url = isolated_database_url(v.get('DATABASE_URL', ''), v['POSTGRES_DB'], v['POSTGRES_PORT'])
out = root / a.evidence
out.mkdir(parents=True, exist_ok=True)
base = 'http://127.0.0.1:' + v['API_PORT']
origin = 'http://127.0.0.1:' + v['FRONTEND_PORT']
env = {**os.environ, **v, 'APP_ENV': 'test', 'TEST_DATABASE_URL': v['DATABASE_URL'],
       'TEST_REDIS_URL': 'redis://127.0.0.1:' + v['REDIS_PORT'] + '/0',
       'TEST_RABBITMQ_URL': v['RABBITMQ_URL'], 'REDIS_URL': 'redis://127.0.0.1:' + v['REDIS_PORT'] + '/0',
       'GOWORK': 'off', 'GOCACHE': '/tmp/ecom-go-cache', 'GOMODCACHE': '/tmp/ecom-go-mod-cache',
       'GOFLAGS': '-p=2', 'E2E_EVIDENCE_DIR': str(out / 'native-e2e')}
go = os.environ.get('GO', '/snap/go/current/bin/go')
browser = os.environ.get('PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH') or shutil.which('google-chrome')
if browser:
    env['PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH'] = browser

def run(cmd, **kwargs):
    return subprocess.run(cmd, cwd=root, env=env, check=True, **kwargs)

def docker(*cmd, **kwargs):
    return run(['sg', 'docker', '-c', shlex.join(['docker', *cmd])], **kwargs)

def compose(*cmd, **kwargs):
    return docker('compose', '--env-file', str(Path(a.env_file).resolve()), '-p', a.project, *cmd, **kwargs)

def sql(query, database=None):
    return compose('exec', '-T', 'postgres', 'psql', '-U', v['POSTGRES_USER'], '-d', database or v['POSTGRES_DB'], '-At', '-v', 'ON_ERROR_STOP=1', '-c', query, capture_output=True, text=True).stdout.strip()

def call(path, method='GET', body=None, token=None, address=base):
    headers = {'Origin': origin, 'Content-Type': 'application/json'}
    if token:
        headers['Authorization'] = 'Bearer ' + token
    req = urllib.request.Request(address + path, method=method, headers=headers,
        data=json.dumps(body).encode() if body is not None else None)
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            raw = r.read()
            try: data = json.loads(raw)
            except ValueError: data = None
            return r.status, data, dict(r.headers)
    except urllib.error.HTTPError as r:
        return r.code, None, dict(r.headers)

def wait(check, seconds=60):
    until = time.monotonic() + seconds
    while time.monotonic() < until:
        try:
            if check(): return
        except (OSError, ValueError): pass
        time.sleep(0.5)
    raise RuntimeError('Bounded readiness/invariant wait failed')

def logged(name, cmd, **kwargs):
    with (out / name).open('w') as f:
        return run(cmd, stdout=f, stderr=subprocess.STDOUT, **kwargs)

if a.action == 'regression':
    logged('integration.txt', [go, '-C', 'was', 'test', '-tags=integration', '-count=1', '-v', './tests/integration'])
    logged('go-vet.txt', [go, '-C', 'was', 'vet', './...'])
    logged('e2e.txt', ['python3', 'scripts/run-e2e.py'])
    logged('restart.txt', ['python3', 'scripts/phase03-restart.py'])
    assert sql("SELECT count(*) FROM information_schema.schemata WHERE schema_name ~ '^ecom_(it|e2e)_'") == '0'
    (out / 'schema-cleanup.json').write_text(json.dumps({'remaining_isolated_schemas': 0}) + '\n')
    print('Regression, API restart and schema cleanup: PASS')

if a.action == 'browser':
    destination = out / 'docker-browser'
    destination.mkdir(exist_ok=True)
    with (out / 'docker-browser.txt').open('w') as log:
        subprocess.run(['npm', 'run', 'test:e2e', '--', 'e2e/phase05.spec.ts'], cwd=root / 'viewer',
            env={**env, 'E2E_BASE_URL': origin, 'E2E_EXTERNAL_SERVER': '1', 'E2E_EVIDENCE_DIR': str(destination.resolve())},
            check=True, stdout=log, stderr=subprocess.STDOUT)
    print('Docker Nginx browser checkout/notification/read: PASS')

if a.action == 'docker':
    checks = {}
    network = a.project + '_viewer-proxy'
    proxy = 'http://' + v['FRONTEND_PROXY_IP']
    prefix = v['FRONTEND_PROXY_IP'].rsplit('.', 1)[0]
    def proxy_client(ip, valid):
        code = """const statuses=[]; for(let i=0;i<Number(process.env.COUNT);i++) {
const r=await fetch(process.env.PROXY+'/api/v1/auth/login',{method:'POST',headers:{'Content-Type':'application/json','Origin':process.env.ORIGIN,'X-Forwarded-For':'203.0.113.'+(i+1)},body:JSON.stringify({email:process.env.EMAIL,password:process.env.PASSWORD})}); statuses.push(r.status); await r.text(); } console.log(JSON.stringify(statuses));"""
        local = {**env, 'PROXY': proxy, 'ORIGIN': origin, 'COUNT': '1' if valid else '6',
                 'EMAIL': v['SEED_CUSTOMER_EMAIL'] if valid else 'absent@phase06.test',
                 'PASSWORD': v['SEED_CUSTOMER_PASSWORD'] if valid else 'wrong-test-password-123'}
        cmd = ['docker', 'run', '--rm', '--network', network, '--ip', ip]
        for key in ['PROXY', 'ORIGIN', 'COUNT', 'EMAIL', 'PASSWORD']: cmd += ['--env', key]
        cmd += ['node:24-alpine', 'node', '--input-type=module', '-e', code]
        result = subprocess.run(['sg', 'docker', '-c', shlex.join(cmd)], cwd=root, env=local, capture_output=True, text=True, check=True)
        return json.loads(result.stdout)
    first = proxy_client(prefix + '.21', False)
    second = proxy_client(prefix + '.22', True)
    assert first == [401] * 5 + [429] and second == [200], (first, second)
    checks['nginx_distinct_client_quota_and_spoof_header_overwrite'] = 'PASS'
    status, _, headers = call('/health/live')
    assert status == 200 and headers.get('X-Content-Type-Options') == 'nosniff' and headers.get('X-Frame-Options') == 'DENY'
    checks['security_headers'] = 'PASS'
    assert call('/internal/metrics', address=origin)[2].get('Content-Type', '').startswith('text/html')
    checks['viewer_does_not_proxy_metrics'] = 'PASS'
    # Quiesce writes before comparing a logical backup and a repeated seed.
    compose('stop', 'worker', 'app', capture_output=True)
    tables = sql("SELECT tablename FROM pg_tables WHERE schemaname='public' ORDER BY tablename").splitlines()
    def snapshot(database=None):
        return {t: sql('SELECT count(*)::text || \':\' || md5(COALESCE(string_agg(row_to_json(x)::text,\'\' ORDER BY row_to_json(x)::text),\'\')) FROM "' + t + '" x', database) for t in tables}
    backup = Path('/tmp') / (a.project + '.dump')
    backup.touch(mode=0o600); os.chmod(backup, 0o600)
    restored = 'ecom_phase06_restore_' + uuid.uuid4().hex[:8] + '_test'
    try:
        before = snapshot()
        for _ in range(2): compose('run', '--rm', '--no-deps', 'seed', capture_output=True)
        assert snapshot() == before
        checks['seed_twice_preserves_all_rows'] = 'PASS'
        with backup.open('wb') as f:
            compose('exec', '-T', 'postgres', 'pg_dump', '-U', v['POSTGRES_USER'], '-d', v['POSTGRES_DB'], '-Fc', '--no-owner', '--no-acl', stdout=f, stderr=subprocess.PIPE)
        compose('exec', '-T', 'postgres', 'createdb', '-U', v['POSTGRES_USER'], restored, capture_output=True)
        with backup.open('rb') as f:
            compose('exec', '-T', 'postgres', 'pg_restore', '-U', v['POSTGRES_USER'], '-d', restored, '--no-owner', '--no-acl', '--exit-on-error', stdin=f, capture_output=True)
        assert snapshot(restored) == before
        checks['backup_restore_all_table_counts_and_content_hashes'] = 'PASS'
        restored_url = restore_database_url(database_url, restored)
        restore_env = {**env, 'DATABASE_URL': restored_url,
                       'HTTP_ADDR': '127.0.0.1:18101', 'APP_VERSION': 'phase06-restored', 'TRUSTED_PROXIES': ''}
        with (out / 'restore-api.log').open('w') as log:
            process = subprocess.Popen([str(root / 'was/bin/api')], env=restore_env, stdout=log, stderr=log)
            try:
                wait(lambda: call('/health/ready', address='http://127.0.0.1:18101')[0] == 200)
                assert call('/api/v1/foundation', address='http://127.0.0.1:18101')[1]['data']['version'] == 'phase06-restored'
                checks['restored_database_application_readiness'] = 'PASS'
            finally:
                process.terminate(); process.wait(timeout=15)
        (out / 'backup-restore.json').write_text(json.dumps({'checks': checks, 'table_count': len(tables), 'source_snapshot': before, 'equal_restored_snapshot': True}, indent=2) + '\n')
    finally:
        compose('exec', '-T', 'postgres', 'dropdb', '--if-exists', '-U', v['POSTGRES_USER'], restored, capture_output=True)
        compose('start', 'app', 'worker', capture_output=True)
    print(json.dumps(checks))

if a.action == 'benchmark':
    private = Path('/tmp') / (a.project + '-load.json')
    private.touch(mode=0o600); os.chmod(private, 0o600)
    logged('load-build.txt', [go, '-C', 'was', 'build', '-o', 'bin/loadfixture', './cmd/loadfixture'])
    with private.open('w') as f:
        subprocess.run([str(root / 'was/bin/loadfixture')], cwd=root, env={**env, 'ALLOW_LOAD_FIXTURE': 'create-isolated-load-data', 'EXPECTED_LOAD_DATABASE': v['POSTGRES_DB']}, stdout=f, check=True)
    identity = docker('image', 'inspect', 'grafana/k6:latest', '--format', '{{index .RepoDigests 0}}', capture_output=True, text=True).stdout.strip()
    (out / 'k6-image.txt').write_text(identity + '\n')
    measurements = []
    (out / 'load-dataset.json').write_text(json.dumps({table: int(sql('SELECT count(*) FROM ' + table)) for table in ['users', 'products', 'orders', 'outbox_events']}, indent=2) + '\n')
    def queues():
        credentials = base64.b64encode(('ecom:' + v['RABBITMQ_PASSWORD']).encode()).decode()
        req = urllib.request.Request('http://127.0.0.1:' + v['RABBITMQ_MANAGEMENT_PORT'] + '/api/queues/%2F', headers={'Authorization': 'Basic ' + credentials})
        with urllib.request.urlopen(req, timeout=10) as r:
            return [{key: q.get(key, 0) for key in ['name', 'messages_ready', 'messages_unacknowledged']} for q in json.load(r) if q['name'].startswith(v['BROKER_PREFIX'] + '.')]
    cases = [('login', 1, '31s'), ('catalog-cold', 50, '20s'), ('catalog-warm', 50, '20s'), ('catalog-cold', 100, '20s'), ('catalog-warm', 100, '20s'), ('checkout', 50, '20s'), ('checkout', 100, '20s'), ('mixed', 50, '20s'), ('mixed', 100, '20s')]
    for mode, vus, duration in cases:
        label = mode + '-' + str(vus)
        if mode == 'catalog-cold':
            # Delete only the catalog namespace; never flush rate limits or other datasets.
            import hashlib
            internal_url = 'postgres://' + v['POSTGRES_USER'] + ':' + v['POSTGRES_PASSWORD'] + '@postgres:5432/' + v['POSTGRES_DB'] + '?sslmode=disable'
            namespace = 'ecom:catalog:' + hashlib.sha256(internal_url.encode()).hexdigest()[:24] + ':'
            keys = compose('exec', '-T', 'redis', 'redis-cli', '--scan', '--pattern', namespace + '*', capture_output=True, text=True).stdout.splitlines()
            for key in keys: compose('exec', '-T', 'redis', 'redis-cli', 'DEL', key, capture_output=True)
        cmd = ['run', '--rm', '--network', 'host', '--user', str(os.getuid()),
               '-v', str(root / 'was/tests/load') + ':/scripts:ro', '-v', str(private) + ':/fixtures.json:ro', '-v', str(out.resolve()) + ':/results',
               '-e', 'BASE_URL=' + base, '-e', 'ORIGIN=' + origin, '-e', 'MODE=' + mode.split('-')[0], '-e', 'VUS=' + str(vus),
               '-e', 'DURATION=' + duration, '-e', 'RUN_ID=' + uuid.uuid4().hex, identity, 'run', '--summary-export', '/results/k6-' + label + '.json', '/scripts/benchmark.js']
        with (out / ('k6-' + label + '.txt')).open('w') as log:
            proc = subprocess.Popen(['sg', 'docker', '-c', shlex.join(['docker', *cmd])], cwd=root, stdout=log, stderr=subprocess.STDOUT)
            while proc.poll() is None:
                stats = docker('stats', '--no-stream', '--format', '{{json .}}', a.project + '-app-1', a.project + '-worker-1', a.project + '-postgres-1', capture_output=True, text=True).stdout
                with urllib.request.urlopen(base + '/internal/metrics', timeout=10) as r:
                    metrics = r.read().decode()
                with urllib.request.urlopen('http://127.0.0.1:' + v['WORKER_PORT'] + '/internal/metrics', timeout=10) as r:
                    worker_metrics = r.read().decode()
                measurements.append({'case': label, 'time': time.time(), 'docker_stats': stats.splitlines(), 'api_metrics': metrics, 'worker_metrics': worker_metrics, 'queues': queues()})
                (out / 'load-resources.json').write_text(json.dumps(measurements, indent=2) + '\n')
                time.sleep(2)
            if proc.returncode: raise RuntimeError('k6 run failed: ' + label)
        print('Measured ' + label, flush=True)
    drain_start = time.monotonic()
    wait(lambda: sql('SELECT count(*) FROM outbox_events WHERE published_at IS NULL') == '0', seconds=300)
    missing = "SELECT count(*) FROM outbox_events o WHERE o.type='order.created' AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.event_id=o.id)"
    wait(lambda: sql(missing) == '0', seconds=300)
    invariants = {
      'negative_stock': sql('SELECT count(*) FROM inventory WHERE quantity<0'),
      'incorrect_order_total': sql('SELECT count(*) FROM orders WHERE total_minor<>subtotal_minor-discount_minor+shipping_minor'),
      'duplicate_notification': sql('SELECT count(*) FROM (SELECT user_id,event_id,kind FROM notifications GROUP BY 1,2,3 HAVING count(*)>1) x'),
      'stock_ledger_mismatch': sql('SELECT count(*) FROM inventory i WHERE quantity<>COALESCE((SELECT sum(delta) FROM inventory_transactions t WHERE t.product_id=i.product_id),0)'),
      'pending_outbox': sql('SELECT count(*) FROM outbox_events WHERE published_at IS NULL'),
      'missing_order_notifications': sql(missing),
      'orders': sql('SELECT count(*) FROM orders'),
    }
    assert all(invariants[k] == '0' for k in invariants if k != 'orders'), invariants
    (out / 'load-resources.json').write_text(json.dumps(measurements, indent=2) + '\n')
    (out / 'load-invariants.json').write_text(json.dumps(invariants, indent=2) + '\n')
    (out / 'load-recovery.json').write_text(json.dumps({'observed_drain_seconds': time.monotonic() - drain_start, 'queues_after_drain': queues()}, indent=2) + '\n')
    print('Post-load invariants: PASS')

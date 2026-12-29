"""Create private Phase06 verification configuration without touching local .env."""
import argparse
import os
from pathlib import Path
import secrets

root = Path(__file__).resolve().parents[1]
p = argparse.ArgumentParser()
p.add_argument('--env-file', required=True)
p.add_argument('--port-offset', type=int, default=0)
a = p.parse_args()
if not 0 <= a.port_offset <= 99:
    raise SystemExit('port-offset must be between 0 and 99')
target = Path(a.env_file).resolve()
if target.exists() or root in target.parents:
    raise SystemExit('Use a new private env file outside the repository; existing files are never overwritten')
v = dict(l.split('=', 1) for l in (root / '.env.example').read_text().splitlines() if '=' in l and not l.startswith('#'))
o = a.port_offset
v.update(APP_VERSION='phase06', SEED_CATALOG_DATA='false', POSTGRES_PASSWORD=secrets.token_hex(24), AUTH_JWT_SECRET=secrets.token_hex(32),
         RABBITMQ_PASSWORD=secrets.token_hex(24), SEED_ADMIN_PASSWORD=secrets.token_urlsafe(24), SEED_CUSTOMER_PASSWORD=secrets.token_urlsafe(24),
         POSTGRES_DB='ecom_phase06_test', BROKER_PREFIX='ecom_phase06_' + secrets.token_hex(8), RATE_LIMIT_PREFIX='ecom:p06:' + secrets.token_hex(8) + ':',
         VIEWER_PROXY_SUBNET=f'172.30.{66 + o}.0/24', FRONTEND_PROXY_IP=f'172.30.{66 + o}.10')
for name, base in {'POSTGRES_PORT': 55446, 'API_PORT': 18095, 'FRONTEND_PORT': 18096, 'WORKER_PORT': 18097,
                   'API_PPROF_PORT': 19600, 'WORKER_PPROF_PORT': 19601, 'REDIS_PORT': 56386, 'RABBITMQ_PORT': 56786, 'RABBITMQ_MANAGEMENT_PORT': 15686, 'PROMETHEUS_PORT': 19096}.items():
    v[name] = str(base + o * 10)
v['DATABASE_URL'] = f"postgres://ecom:{v['POSTGRES_PASSWORD']}@127.0.0.1:{v['POSTGRES_PORT']}/ecom_phase06_test?sslmode=disable"
v['RABBITMQ_URL'] = f"amqp://ecom:{v['RABBITMQ_PASSWORD']}@127.0.0.1:{v['RABBITMQ_PORT']}/"
v['ALLOWED_ORIGINS'] = f"http://127.0.0.1:{v['FRONTEND_PORT']},http://localhost:{v['FRONTEND_PORT']},http://127.0.0.1:5173,http://localhost:5173"
fd = os.open(target, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
with os.fdopen(fd, 'w') as f:
    f.write('\n'.join(k + '=' + value for k, value in v.items()) + '\n')
print('Created private verification configuration; secrets are not displayed')

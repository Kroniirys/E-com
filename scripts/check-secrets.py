"""Scan tracked/unignored files and Git blobs locally without printing secrets."""
import json
import os
from pathlib import Path
import re
import subprocess

root = Path(__file__).resolve().parents[1]
os.chdir(root)
patterns = {
    'private_key': re.compile(rb'-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----'),
    'github_token': re.compile(rb'\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})'),
    'aws_access_key': re.compile(rb'\bAKIA[0-9A-Z]{16}\b'),
    'literal_jwt': re.compile(rb'\beyJ[A-Za-z0-9_-]{15,}\.[A-Za-z0-9_-]{15,}\.[A-Za-z0-9_-]{20,}\b'),
}
private = []
private_env = os.environ.get('PRIVATE_ENV_FILE')
if private_env:
    def values(path):
        return dict(l.split('=', 1) for l in Path(path).read_text().splitlines() if '=' in l and not l.startswith('#'))
    sample = values('.env.example')
    private = [v.encode() for k, v in values(private_env).items() if any(s in k for s in ('PASSWORD', 'SECRET')) and len(v) > 12 and v != sample.get(k)]
findings = []
def scan(raw, location):
    if b'\0' in raw[:8192]: return
    for label, pattern in patterns.items():
        if pattern.search(raw): findings.append({'location': location, 'rule': label})
    if any(value in raw for value in private): findings.append({'location': location, 'rule': 'generated_private_environment_value'})
files = subprocess.check_output(['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard']).split(b'\0')
for name in files:
    if name and Path(os.fsdecode(name)).is_file(): scan(Path(os.fsdecode(name)).read_bytes(), os.fsdecode(name))
objects = subprocess.check_output(['git', 'rev-list', '--objects', '--all']).splitlines()
proc = subprocess.Popen(['git', 'cat-file', '--batch'], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
blobs = 0
for item in objects:
    sha = item.split(b' ', 1)[0]
    proc.stdin.write(sha + b'\n'); proc.stdin.flush()
    header = proc.stdout.readline().split()
    raw = proc.stdout.read(int(header[2])); proc.stdout.read(1)
    if header[1] == b'blob':
        blobs += 1; scan(raw, sha.decode())
proc.stdin.close(); proc.wait()
report = {'scope': 'working tracked/unignored files and all reachable Git blobs', 'files': len([f for f in files if f]), 'history_blobs': blobs,
          'rules': list(patterns) + ['generated_private_environment_value'], 'findings': findings,
          'limitation': 'Pattern scan is not a guarantee of absence of arbitrary secrets; no entropy or provider validation.'}
print(json.dumps(report, indent=2))
raise SystemExit(1 if findings else 0)

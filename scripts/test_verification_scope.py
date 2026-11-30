"""Regressions for restore target selection and destructive-test scope guards."""
import unittest
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import shutil
from urllib.parse import urlparse
from verification_scope import isolated_database_url, restore_database_url


class VerificationScopeTest(unittest.TestCase):
    def test_local_setup_randomizes_database_password_consistently(self):
        root = Path(__file__).resolve().parents[1]
        with tempfile.TemporaryDirectory(prefix='ecom-local-setup-') as directory:
            clone = Path(directory)
            (clone / 'scripts').mkdir()
            shutil.copy(root / 'scripts/setup-local.py', clone / 'scripts/setup-local.py')
            shutil.copy(root / '.env.example', clone / '.env.example')
            command = [sys.executable, str(clone / 'scripts/setup-local.py')]
            subprocess.run(command, capture_output=True, check=True)
            before = (clone / '.env').read_bytes()
            values = dict(l.split('=', 1) for l in before.decode().splitlines() if '=' in l and not l.startswith('#'))
            self.assertNotEqual(values['POSTGRES_PASSWORD'], 'ecom_local_only')
            self.assertEqual(urlparse(values['DATABASE_URL']).password, values['POSTGRES_PASSWORD'])
            self.assertEqual(os.stat(clone / '.env').st_mode & 0o777, 0o600)
            self.assertNotEqual(subprocess.run(command, capture_output=True).returncode, 0)
            self.assertEqual((clone / '.env').read_bytes(), before)

    def test_private_setup_never_overwrites_existing_file(self):
        script = Path(__file__).with_name('setup-verification.py')
        with tempfile.TemporaryDirectory(prefix='ecom-phase06-') as directory:
            target = Path(directory) / 'verification.env'
            command = [sys.executable, str(script), '--env-file', str(target), '--port-offset', '1']
            subprocess.run(command, capture_output=True, check=True)
            before = target.read_bytes()
            self.assertEqual(os.stat(target).st_mode & 0o777, 0o600)
            self.assertIn(b'POSTGRES_PORT=55456', before)
            self.assertNotEqual(subprocess.run(command, capture_output=True).returncode, 0)
            self.assertEqual(target.read_bytes(), before)

    def test_restore_with_and_without_query(self):
        for suffix in ['', '?sslmode=disable']:
            value = isolated_database_url('postgres://u:p@127.0.0.1:55446/ecom_phase06_test' + suffix, 'ecom_phase06_test', '55446')
            restored = urlparse(restore_database_url(value, 'ecom_phase06_restore_test'))
            self.assertEqual(restored.path, '/ecom_phase06_restore_test')
            self.assertEqual(restored.query, value.query)
            self.assertEqual(restored.netloc, value.netloc)

    def test_rejects_other_database_host_port_and_schema(self):
        for raw in ['postgres://u:p@127.0.0.1:55446/other_test',
                    'postgres://u:p@elsewhere:55446/ecom_phase06_test',
                    'postgres://u:p@127.0.0.1:5432/ecom_phase06_test',
                    'postgres://u:p@127.0.0.1:55446/ecom_phase06_test?search_path=other',
                    'postgres://u:p@127.0.0.1:55446/ecom_phase06_test?host=elsewhere']:
            with self.assertRaises(ValueError):
                isolated_database_url(raw, 'ecom_phase06_test', '55446')


if __name__ == '__main__':
    unittest.main()

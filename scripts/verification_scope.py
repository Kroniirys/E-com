"""Validate the exact local database owned by a verification Compose project."""
from urllib.parse import parse_qs, urlparse, urlunparse


def isolated_database_url(raw, name, port):
    value = urlparse(raw)
    if (value.scheme not in {'postgres', 'postgresql'} or value.path != '/' + name
            or value.hostname not in {'127.0.0.1', 'localhost'} or value.port != int(port)):
        raise ValueError('DATABASE_URL must point to this isolated local Compose test database')
    if set(parse_qs(value.query)) - {'sslmode', 'connect_timeout'}:
        raise ValueError('Refusing database search_path or redirect options')
    return value


def restore_database_url(value, name):
    result = urlunparse(value._replace(path='/' + name))
    if urlparse(result).path != '/' + name:
        raise ValueError('Restored database path mismatch')
    return result

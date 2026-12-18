#!/usr/bin/env python3
"""Collect an attributed ABO subset and validate its offline media manifest."""
import argparse
import concurrent.futures
import csv
import gzip
import hashlib
import json
from pathlib import Path
import re
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
BASE = 'https://amazon-berkeley-objects.s3.amazonaws.com/'
GROUPS = [
    ('demo-ghe', 'Ghế', ['CHAIR'], 20, 1200000),
    ('demo-sofa', 'Sofa', ['SOFA'], 16, 6500000),
    ('demo-ban', 'Bàn', ['TABLE', 'DESK'], 16, 1500000),
    ('demo-den', 'Đèn', ['LAMP', 'LIGHT_FIXTURE'], 16, 450000),
    ('demo-tu-ke', 'Tủ và kệ', ['SHELF', 'CABINET', 'DRESSER'], 8, 1800000),
    ('demo-quat', 'Quạt điện', ['ELECTRIC_FAN'], 4, 950000),
    ('demo-nha-bep', 'Dụng cụ nhà bếp', ['KITCHEN'], 4, 350000),
    ('demo-giuong', 'Giường', ['BED'], 10, 3500000),
    ('demo-tham', 'Thảm', ['RUG'], 16, 550000),
    ('demo-tranh', 'Tranh treo tường', ['WALL_ART'], 12, 450000),
    ('demo-goi', 'Gối trang trí', ['PILLOW'], 10, 180000),
    ('demo-guong', 'Gương', ['HOME_MIRROR'], 5, 700000),
    ('demo-chau', 'Chậu cây', ['PLANTER'], 5, 220000),
    ('demo-don', 'Ghế đôn', ['OTTOMAN'], 12, 500000),
]

def digest(data):
    return hashlib.sha256(data).hexdigest()

def fetch(path, limit):
    if not re.fullmatch(r'[A-Za-z0-9_./-]+', path) or '..' in path:
        raise ValueError('Invalid source path')
    with urllib.request.urlopen(BASE + path, timeout=60) as response:
        if not response.url.startswith(BASE):
            raise ValueError('Unexpected source redirect')
        body = response.read(limit + 1)
    if len(body) > limit:
        raise ValueError('Source exceeds size limit')
    return body

def localized(row, field):
    return next((v['value'] for v in row.get(field, []) if v.get('language_tag') == 'en_US'), '')

def collect(cache):
    cache.mkdir(parents=True, exist_ok=True)
    for path in ['listings/metadata/listings_0.json.gz', 'images/metadata/images.csv.gz']:
        dest = cache / Path(path).name
        if not dest.exists():
            dest.write_bytes(fetch(path, 20000000))
    rows = [json.loads(line) for line in gzip.open(cache / 'listings_0.json.gz', 'rt')]
    with gzip.open(cache / 'images.csv.gz', 'rt') as source:
        images = {r['image_id']: r for r in csv.DictReader(source)}
    selected, products, categories, seen = [], [], [], set()
    for slug, label, types, quota, price in GROUPS:
        categories.append({'slug': slug, 'name': label})
        candidates = sorted((r for r in rows if r.get('domain_name') == 'amazon.com'
            and localized(r, 'item_name') and any(t['value'] in types for t in r.get('product_type', []))
            and r.get('main_image_id') in images), key=lambda r: r['item_id'])
        used = 0
        for r in candidates:
            name = localized(r, 'item_name')
            if r['main_image_id'] in seen or ('vacuum dust bags' in name.lower()):
                continue
            seen.add(r['main_image_id'])
            selected.append(r)
            brand = localized(r, 'brand') or 'Daisy'
            title = f"{label} {brand[:90]} · {r['item_id'][-6:]}"

            info = ['Tên nguồn: ' + name]
            for field, text in [('brand', 'Thương hiệu'), ('material', 'Chất liệu'), ('color', 'Màu nguồn')]:
                value = localized(r, field)
                if value:
                    info.append(text + ': ' + value)
            dims = r.get('item_dimensions', {})
            for axis, text in [('width', 'Rộng'), ('length', 'Dài'), ('height', 'Cao')]:
                d = dims.get(axis, {}).get('normalized_value', {})
                if d:
                    info.append(f"{text}: {d['value']} {d['unit']}")
            info += ['Dữ liệu minh họa đồ án; giá VND và tồn kho được tạo giả lập.',
                     'Ảnh và metadata: Amazon.com / Amazon Berkeley Objects (CC BY 4.0).']
            image_ids = list(dict.fromkeys([r['main_image_id']] + r.get('other_image_id', [])))
            entries = []
            for image_id in image_ids:
                if image_id not in images:
                    continue
                meta = images[image_id]
                entries.append({'file': digest(image_id.encode())[:24] + '.jpg',
                    'image_id': image_id, 'source_url': BASE + 'images/original/' + meta['path'],
                    'sha256': '', 'width': int(meta['width']), 'height': int(meta['height'])})
                if len(entries) == 2:
                    break
            token = int(digest(r['item_id'].encode())[:8], 16)
            products.append({'sku': 'DEMO-ABO-' + r['item_id'], 'name': title,
                'description': '\n'.join(info), 'category': slug,
                'price_minor': price + (token % 10) * 50000,
                'stock': 0 if token % 11 == 0 else 5 + token % 26,
                'price_origin': 'synthetic-vnd', 'stock_origin': 'synthetic',
                'source_id': r['item_id'], 'source_domain': r['domain_name'], 'images': entries})
            used += 1
            if used == quota:
                break
        if used != quota:
            raise ValueError(f'Insufficient records for {slug}: {used}/{quota}')
    for directory in ['raw', 'normalized', 'media', 'licenses']:
        (ROOT / directory).mkdir(exist_ok=True)
    def image_download(entry):
        dest = ROOT / 'media' / entry['file']
        if not dest.exists():
            data = fetch(entry['source_url'].removeprefix(BASE), 6000000)
            if not data.startswith(b'\xff\xd8\xff'):
                raise ValueError('Expected JPEG image')
            dest.write_bytes(data)
        entry['sha256'] = digest(dest.read_bytes())
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        list(pool.map(image_download, [im for p in products for im in p['images']]))
    (ROOT / 'licenses/ABO-CC-BY-4.0.txt').write_bytes(fetch('LICENSE-CC-BY-4.0.txt', 100000))
    (ROOT / 'raw/abo-selected.jsonl').write_text(''.join(json.dumps(r, ensure_ascii=False) + '\n' for r in selected))
    manifest = {'version': 1, 'source': 'ABO', 'license': 'CC-BY-4.0',
        'source_url': BASE + 'index.html', 'metadata_shard': 'listings_0.json.gz',
        'metadata_sha256': digest((cache / 'listings_0.json.gz').read_bytes()),
        'images_index_sha256': digest((cache / 'images.csv.gz').read_bytes()),
        'categories': categories, 'products': products}
    (ROOT / 'normalized/products.json').write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + '\n')
    validate()

def validate():
    def require(condition, message):
        if not condition:
            raise ValueError(message)
    m = json.loads((ROOT / 'normalized/products.json').read_text())
    require(m['version'] == 1 and m['source'] == 'ABO' and m['license'] == 'CC-BY-4.0', 'Unexpected manifest provenance')
    raw = [json.loads(line) for line in (ROOT / 'raw/abo-selected.jsonl').read_text().splitlines()]
    records = {(r['item_id'], r['domain_name']): r for r in raw}
    require(len(records) == len(raw) == len(m['products']), 'Raw record count or identity mismatch')
    cats = {c['slug'] for c in m['categories']}
    require(len(cats) == len(m['categories']), 'Duplicate category')
    skus, files = set(), set()
    for p in m['products']:
        require(p['sku'] not in skus and p['category'] in cats, 'Duplicate SKU or unknown category')
        require(p['price_origin'] == 'synthetic-vnd' and p['stock_origin'] == 'synthetic', 'Price/stock must remain synthetic')
        require(p['sku'] == 'DEMO-ABO-' + p['source_id'], 'SKU/source identity mismatch')
        source = records.get((p['source_id'], p['source_domain']))
        require(source is not None, 'Missing original listing')
        source_images = {source['main_image_id'], *source.get('other_image_id', [])}
        require(p['images'] and p['images'][0]['image_id'] == source['main_image_id'], 'Main image mapping mismatch')
        skus.add(p['sku'])
        for image in p['images']:
            require(image['image_id'] in source_images, 'Image does not belong to its listing')
            require(image['file'] == digest(image['image_id'].encode())[:24] + '.jpg', 'Image filename mapping mismatch')
            require(bool(re.fullmatch(r'[a-f0-9]{24}\.jpg', image['file'])), 'Unsafe media filename')
            require(image['source_url'].startswith(BASE + 'images/original/'), 'Unexpected image host')
            path = ROOT / 'media' / image['file']
            require(not path.is_symlink(), 'Symlink media is not supported')
            data = path.read_bytes()
            require(digest(data) == image['sha256'] and data.startswith(b'\xff\xd8\xff'), 'Media checksum or format mismatch')
            files.add(image['file'])
    require(files == {p.name for p in (ROOT / 'media').iterdir()}, 'Unreferenced or missing media files')
    print(json.dumps({'products': len(skus), 'categories': len(cats), 'images': len(files),
        'media_bytes': sum((ROOT / 'media' / f).stat().st_size for f in files), 'validation': 'PASS'}))

if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('command', choices=['collect', 'validate'])
    parser.add_argument('--cache', type=Path, default=Path('/tmp/ecom-catalog-cache'))
    args = parser.parse_args()
    if args.command == 'collect':
        collect(args.cache)
    else:
        validate()

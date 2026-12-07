import { createHash } from 'node:crypto'
import { copyFile, lstat, mkdir, readFile, realpath, rm, writeFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'

const source = fileURLToPath(new URL('../../data/catalog/', import.meta.url))
const target = fileURLToPath(new URL('../public/catalog-demo/', import.meta.url))
const manifest = JSON.parse(await readFile(join(source, 'normalized/products.json'), 'utf8'))
if (await realpath(join(source, 'media')) !== resolve(source, 'media')) throw new Error('Media symlinks are not supported')
const files = new Map()
for (const product of manifest.products) {
  for (const image of product.images) {
    if (!/^[a-f0-9]{24}\.jpg$/.test(image.file)) throw new Error('Invalid catalog media filename')
    if (files.has(image.file) && files.get(image.file) !== image.sha256) throw new Error('Conflicting media checksums')
    files.set(image.file, image.sha256)
  }
}
for (const [file, sha256] of files) {
  const path = join(source, 'media', file)
  if (!(await lstat(path)).isFile()) throw new Error('Expected regular media file')
  if (createHash('sha256').update(await readFile(path)).digest('hex') !== sha256) throw new Error(`Media checksum mismatch: ${file}`)
}
if (await lstat(target).catch(error => { if (error.code !== 'ENOENT') throw error }) !== undefined) {
  if ((await lstat(target)).isSymbolicLink()) throw new Error('Generated catalog directory must not be a symlink')
}
await rm(target, { recursive: true, force: true })
await mkdir(target, { recursive: true })
for (const file of files.keys()) await copyFile(join(source, 'media', file), join(target, file))
await copyFile(join(source, 'ATTRIBUTION.md'), join(target, 'ATTRIBUTION.txt'))
await copyFile(join(source, 'licenses/ABO-CC-BY-4.0.txt'), join(target, 'LICENSE.txt'))
await writeFile(join(target, 'index.html'), `<!doctype html><html lang="vi"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Daisy · Nguồn dữ liệu sản phẩm</title><link rel="icon" type="image/svg+xml" href="/daisy.svg"><link rel="stylesheet" href="/daisy-docs.css"><header class="docs-header"><a class="docs-brand" href="/#/" aria-label="Daisy, trang chủ">Daisy</a></header><main class="docs-content"><h1>Nguồn dữ liệu sản phẩm demo</h1><p>Ảnh và metadata: Amazon.com, Amazon Berkeley Objects (ABO), CC BY 4.0.</p><p>Tập con được chọn và chuẩn hóa cho đồ án. Giá VND và tồn kho là dữ liệu giả lập; tên nguồn được giữ nguyên. Không có liên kết tài trợ với Amazon.</p><p><a href="https://amazon-berkeley-objects.s3.amazonaws.com/index.html">Bộ dữ liệu gốc</a> · <a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a> · <a href="ATTRIBUTION.txt">Ghi công và thay đổi</a> · <a href="LICENSE.txt">Giấy phép</a></p></main></html>`)
console.log(`Prepared ${files.size} attributed catalog images`)

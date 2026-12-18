// Opening the product gallery also records a view in the demo store.
import { createHash } from 'node:crypto'
import { createRequire } from 'node:module'
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'

const require = createRequire(new URL('../../../viewer/package.json', import.meta.url))
const { chromium } = require('@playwright/test')
const root = new URL('../', import.meta.url)
const base = process.argv[2]
if (!base || !/^http:\/\/(127\.0\.0\.1|localhost):\d+$/.test(base)) throw new Error('Pass a local frontend origin, e.g. http://127.0.0.1:18126')
const manifest = JSON.parse(await readFile(new URL('normalized/products.json', root), 'utf8'))
const evidence = new URL('evidence/', root)
await mkdir(evidence, { recursive: true })
const files = new Map(manifest.products.flatMap(p => p.images.map(im => [im.file, im.sha256])))
for (const [file, hash] of files) {
  const response = await fetch(`${base}/catalog-demo/${file}`)
  if (!response.ok || !response.headers.get('content-type')?.includes('image/jpeg')) throw new Error(`Media response failed: ${file}`)
  if (createHash('sha256').update(Buffer.from(await response.arrayBuffer())).digest('hex') !== hash) throw new Error(`Served media differs: ${file}`)
}
const imported = []
for (let page = 1; ; page++) {
  const response = await fetch(`${base}/api/v1/products?page_size=100&page=${page}`)
  if (!response.ok) throw new Error('Public catalog API failed')
  const { data } = await response.json()
  imported.push(...data.items.filter(p => p.sku.startsWith('DEMO-ABO-')))
  if (page * data.page_size >= data.total) break
}
if (imported.length !== manifest.products.length) throw new Error(`Unexpected imported product count: ${imported.length}`)
for (const p of imported) {
  const expected = manifest.products.find(item => item.sku === p.sku)
  if (p.images.length !== expected.images.length || p.price_minor !== expected.price_minor) throw new Error('Product mapping mismatch')
  for (let i = 0; i < p.images.length; i++) if (p.images[i].url !== `${base}/catalog-demo/${expected.images[i].file}`) throw new Error('Image URL mismatch')
}
const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH || '/usr/bin/google-chrome', headless: true })
let desktopCards = 0
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 1000 } })
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto(base + '/#/', { waitUntil: 'networkidle' })
  await page.locator('.product-card').first().waitFor()
  desktopCards = await page.locator('.product-card').count()
  for (const image of await page.locator('.product-card img').all()) {
    await image.scrollIntoViewIfNeeded()
    await image.evaluate(img => img.decode())
  }
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.screenshot({ path: fileURLToPath(new URL('catalog-desktop.png', evidence)), fullPage: true })
  const product = imported.find(p => p.images.length === 2 && p.sku === manifest.products.find(p => p.category === 'demo-sofa' && p.images.length === 2).sku)
  await page.goto(`${base}/#/products/${product.id}`, { waitUntil: 'networkidle' })
  await page.locator('.gallery-main img').evaluate(img => img.decode())
  await page.getByRole('button', { name: 'Xem ảnh 2', exact: true }).click()
  await page.waitForFunction(url => document.querySelector('.gallery-main img')?.getAttribute('src') === url, product.images[1].url)
  await page.locator('.gallery-main img').evaluate(img => img.decode())
  await page.screenshot({ path: fileURLToPath(new URL('product-gallery.png', evidence)), fullPage: true })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(base + '/#/', { waitUntil: 'networkidle' })
  await page.locator('.product-card').first().waitFor()
  for (const image of await page.locator('.product-card img').all()) {
    await image.scrollIntoViewIfNeeded()
    await image.evaluate(img => img.decode())
  }
  if (await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)) throw new Error('Mobile horizontal overflow')
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.screenshot({ path: fileURLToPath(new URL('catalog-mobile.png', evidence)), fullPage: true })
  await page.goto(`${base}/catalog-demo/index.html`)
  if (!(await page.locator('main').textContent()).includes('CC BY 4.0')) throw new Error('Attribution page missing')
  if (errors.length) throw new Error(errors.join('\n'))
} finally {
  await browser.close()
}
const result = { status: 'PASS', products: imported.length, media_checksums_verified: files.size, desktop_cards: desktopCards, mobile_overflow: false, gallery_second_image: 'PASS', attribution: 'PASS', console_errors: 0 }
await writeFile(new URL('browser-results.json', evidence), JSON.stringify(result, null, 2) + '\n')
console.log(JSON.stringify(result))

// Run opt-in browser verification and a Prometheus fault only on an isolated monitor test project.
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const args = process.argv.slice(2)
const envPath = args[args.indexOf('--env-file') + 1]
const project = args[args.indexOf('--project') + 1]
if (!args.includes('--env-file') || !args.includes('--project') || !/^ecom-monitor-test(?:-[a-z0-9]+)?$/.test(project || '')) throw new Error('Require --env-file and an isolated --project ecom-monitor-test[-suffix]')
const root = fileURLToPath(new URL('../', import.meta.url))
const values = Object.fromEntries((await readFile(resolve(envPath), 'utf8')).split('\n').filter(line => line.includes('=') && !line.startsWith('#')).map(line => [line.slice(0, line.indexOf('=')), line.slice(line.indexOf('=') + 1)]))
if (!values.POSTGRES_DB?.endsWith('_test')) throw new Error('Require a *_test database')
const require = createRequire(new URL('../viewer/package.json', import.meta.url))
const { chromium } = require('@playwright/test')
const base = `http://127.0.0.1:${values.FRONTEND_PORT}`
const evidence = resolve(root, 'docs/evidence/monitoring')
await mkdir(evidence, { recursive: true })
const quote = value => `'${String(value).replaceAll("'", "'\"'\"'")}'`
const compose = (...command) => execFileSync('sg', ['docker', '-c', ['docker', 'compose', '--env-file', resolve(envPath), '-p', project, ...command].map(quote).join(' ')], { cwd: root, stdio: 'pipe' })
const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH || '/usr/bin/google-chrome', headless: true })
const results = {}
let prometheusStopped = false
try {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 } })
  const page = await context.newPage(), errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto(base + '/#/login?next=%2Fadmin%2Fmonitor')
  await page.getByLabel('Email', { exact: true }).fill(values.SEED_ADMIN_EMAIL)
  await page.getByLabel('Mật khẩu', { exact: true }).fill(values.SEED_ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Đăng nhập', exact: true }).click()
  await page.waitForURL('**/#/admin/monitor')
  await page.getByRole('heading', { name: 'Monitor dự án', exact: true }).waitFor()
  await page.locator('.monitor-health').first().waitFor()
  if (await page.getByText('Hoạt động', { exact: true }).count() !== 6) throw new Error('Healthy snapshot missing service statuses')
  if (await page.locator('.monitor-metric').count() !== 13) throw new Error('Metric cards missing')
  await page.screenshot({ path: resolve(evidence, 'monitor-desktop.png'), fullPage: true })
  results.admin_route_and_login_return = 'PASS'
  await page.setViewportSize({ width: 390, height: 844 })
  if (await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)) throw new Error('Mobile horizontal overflow')
  await page.screenshot({ path: resolve(evidence, 'monitor-mobile.png'), fullPage: true })
  results.mobile_overflow = 'PASS'
  await page.setViewportSize({ width: 1440, height: 1000 })
  compose('stop', 'prometheus'); prometheusStopped = true
  await page.waitForTimeout(6000)
  await page.getByRole('button', { name: 'Làm mới', exact: true }).click()
  await page.getByText(/Chưa lấy được đầy đủ metrics/).waitFor()
  if (await page.locator('.monitor-metric .monitor-value').filter({ hasText: /^—$/ }).count() !== 13) throw new Error('Missing metrics became zero')
  await page.screenshot({ path: resolve(evidence, 'monitor-degraded.png'), fullPage: true })
  results.prometheus_outage_visible_without_fake_zero = 'PASS'
  compose('start', 'prometheus'); prometheusStopped = false
  await page.waitForTimeout(6500)
  await page.getByRole('button', { name: 'Làm mới', exact: true }).click()
  await page.waitForFunction(() => document.querySelectorAll('.monitor-state-up').length === 6)
  results.prometheus_recovery = 'PASS'
  if (await page.getByRole('link', { name: /Grafana/i }).count() !== 0) throw new Error('Unexpected external dashboard')
  results.single_project_monitor_interface = 'PASS'
  if (errors.length) throw new Error(errors.join('\n'))
  results.browser_page_errors = 0
} finally {
  if (prometheusStopped) compose('start', 'prometheus')
  await browser.close()
}
await writeFile(resolve(evidence, 'browser-results.json'), JSON.stringify(results, null, 2) + '\n')
console.log(JSON.stringify(results))

import { test, expect } from '@playwright/test'

test('FE: menu mobile, bàn phím, mật khẩu và bố cục 320/375px', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto('/#/')
  await expect(page.getByRole('heading', { name: 'Đèn bàn Halo', exact: true })).toBeVisible()
  const nav = page.getByRole('navigation', { name: 'Điều hướng chính' })
  await expect(nav).toBeHidden()
  await page.getByRole('button', { name: 'Mở menu' }).click()
  await expect(nav).toBeVisible()
  await expect(nav.getByRole('link', { name: 'Cửa hàng', exact: true })).toHaveAttribute(
    'aria-current',
    'page',
  )
  await nav.getByRole('link', { name: 'Cửa hàng', exact: true }).focus()
  await page.keyboard.press('Escape')
  await expect(nav).toBeHidden()
  await expect(page.getByRole('button', { name: 'Mở menu' })).toBeFocused()
  await page.getByRole('button', { name: 'Mở menu' }).click()
  await nav.getByRole('link', { name: 'Đăng nhập', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Mở menu' })).toHaveAttribute(
    'aria-expanded',
    'false',
  )
  const password = page.getByLabel('Mật khẩu', { exact: true })
  await expect(password).toHaveAttribute('type', 'password')
  await page.getByLabel('Hiện mật khẩu', { exact: true }).check()
  await expect(password).toHaveAttribute('type', 'text')
  await page.getByLabel('Hiện mật khẩu', { exact: true }).uncheck()
  await expect(password).toHaveAttribute('type', 'password')
  await page.screenshot({
    path: process.env.E2E_EVIDENCE_DIR + '/login-mobile.png',
    fullPage: true,
  })
  for (const width of [320, 375]) {
    await page.setViewportSize({ width, height: 812 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  }
  await page.goto('/#/')
  const skip = page.getByRole('link', { name: 'Bỏ qua điều hướng' })
  await skip.focus()
  await page.keyboard.press('Enter')
  await expect(page.locator('#main-content')).toBeFocused()
  await expect(page).toHaveURL(/#\/$/)
  await expect(page.getByRole('heading', { name: 'Đèn bàn Halo', exact: true })).toBeVisible()
  await page.screenshot({
    path: process.env.E2E_EVIDENCE_DIR + '/store-mobile.png',
    fullPage: true,
  })
})

test('FE: bộ lọc URL, gallery, đăng nhập quay lại, checkout và quản trị mobile', async ({
  page,
  request,
}) => {
  test.setTimeout(120000)
  await page.setViewportSize({ width: 1440, height: 1000 })
  const output = process.env.E2E_EVIDENCE_DIR!
  const origin = 'http://127.0.0.1:5173'
  const response = await request.post('/api/v1/auth/login', {
    headers: { Origin: origin },
    data: { email: process.env.SEED_ADMIN_EMAIL, password: process.env.SEED_ADMIN_PASSWORD },
  })
  expect(response.ok()).toBe(true)
  const token = (await response.json()).data.access_token as string
  const headers = { Origin: origin, Authorization: `Bearer ${token}` }
  const suffix = crypto.randomUUID().slice(0, 8)
  const name = `Đèn gallery ${suffix}`
  const longCategory = 'B'.repeat(120)
  const categoryResponse = await request.post('/api/v1/admin/categories', {
    headers,
    data: { name: longCategory, slug: 'long-' + suffix },
  })
  expect(categoryResponse.status()).toBe(201)
  const categoryId = (await categoryResponse.json()).data.id as string
  const images = ['one', 'two', 'broken'].map((part, index) => ({
    url: `${origin}/gallery-test-${part}.svg`,
    alt: `Góc nhìn ${index + 1}`,
    sort_order: index,
  }))
  const created = await request.post('/api/v1/admin/products', {
    headers,
    data: {
      sku: `GALLERY-${suffix}`,
      name,
      description: 'Sản phẩm kiểm chứng gallery từ API thật.',
      status: 'Active',
      price_minor: 125000,
      original_price_minor: 150000,
      images,
      category_ids: [categoryId],
    },
  })
  expect(created.status()).toBe(201)
  const product = (await created.json()).data
  const adjusted = await request.post('/api/v1/admin/inventory/adjustments', {
    headers: { ...headers, 'Idempotency-Key': crypto.randomUUID() },
    data: { product_id: product.id, delta: 10, reason: 'FE gallery test fixture' },
  })
  expect(adjusted.ok()).toBe(true)
  await page.route('**/gallery-test-*.svg', async (route) => {
    if (route.request().url().includes('broken')) await route.abort()
    else
      await route.fulfill({
        contentType: 'image/svg+xml',
        body: `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="600"><rect width="600" height="600" fill="${route.request().url().includes('two') ? '#d9e4ce' : '#eadac2'}"/><circle cx="300" cy="300" r="130" fill="#6c8259"/></svg>`,
      })
  })
  await page.goto(`/#/?q=${encodeURIComponent(name)}&sort=price_asc`)
  await expect(page.getByLabel('Tìm sản phẩm', { exact: true })).toHaveValue(name)
  await page.getByRole('heading', { name, exact: true }).click()
  const mainImage = page.locator('.gallery-main')
  await expect(mainImage.getByRole('img', { name: 'Góc nhìn 1' })).toHaveAttribute(
    'src',
    images[0].url,
  )
  await page.getByRole('button', { name: 'Xem ảnh 2', exact: true }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Xem ảnh 2', exact: true })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await expect(mainImage.getByRole('img', { name: 'Góc nhìn 2' })).toHaveAttribute(
    'src',
    images[1].url,
  )
  await page.getByRole('button', { name: 'Xem ảnh 3', exact: true }).click()
  await expect(mainImage.getByRole('img', { name: 'Góc nhìn 3 · Chưa có ảnh' })).toBeVisible()
  await page.getByRole('button', { name: 'Xem ảnh 2', exact: true }).click()
  await page.screenshot({ path: `${output}/gallery-desktop.png`, fullPage: true })
  await page.getByRole('link', { name: '← Về danh mục', exact: true }).click()
  await expect(page.getByLabel('Tìm sản phẩm', { exact: true })).toHaveValue(name)
  await expect(page.getByLabel('Sắp xếp', { exact: true })).toHaveValue('price_asc')
  await page.reload()
  await expect(page.getByRole('heading', { name, exact: true })).toBeVisible()
  await page.getByLabel('Tìm sản phẩm', { exact: true }).fill('Không có kết quả ' + suffix)
  await page.getByRole('button', { name: 'Tìm kiếm', exact: true }).click()
  await expect(
    page.getByRole('heading', { name: 'Không tìm thấy sản phẩm', exact: true }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Xem tất cả sản phẩm', exact: true }).click()
  await expect(page.getByLabel('Tìm sản phẩm', { exact: true })).toHaveValue('')
  await page.goBack()
  await expect(
    page.getByRole('heading', { name: 'Không tìm thấy sản phẩm', exact: true }),
  ).toBeVisible()
  await page.goForward()
  await page.getByRole('heading', { name, exact: true }).click()
  await page.getByRole('link', { name: 'Đăng nhập để mua hàng', exact: true }).click()
  const login = async (admin: boolean) => {
    await page
      .getByLabel('Email', { exact: true })
      .fill(admin ? process.env.SEED_ADMIN_EMAIL! : process.env.SEED_CUSTOMER_EMAIL!)
    await page
      .getByLabel('Mật khẩu', { exact: true })
      .fill(admin ? process.env.SEED_ADMIN_PASSWORD! : process.env.SEED_CUSTOMER_PASSWORD!)
    await page.getByRole('button', { name: 'Đăng nhập', exact: true }).click()
    await expect(page.getByRole('button', { name: 'Đăng xuất', exact: true })).toBeVisible()
  }
  await login(false)
  await expect(page.getByRole('heading', { name, exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Thêm vào giỏ hàng', exact: true }).click()
  await expect(page.getByText('Đã thêm vào giỏ hàng.', { exact: false })).toBeVisible()
  await page.getByRole('link', { name: 'Tài khoản', exact: true }).click()
  await page.getByLabel('Họ và tên', { exact: true }).fill('A'.repeat(120))
  await page.getByRole('button', { name: 'Lưu hồ sơ', exact: true }).click()
  await expect(page.getByText('Đã cập nhật thông tin cá nhân.', { exact: true })).toBeVisible()
  await page.setViewportSize({ width: 375, height: 812 })
  await page.getByRole('button', { name: 'Mở menu' }).click()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: `${output}/menu-mobile.png`, fullPage: true })
  await page
    .getByRole('navigation', { name: 'Điều hướng chính' })
    .getByRole('link', { name: 'Cửa hàng', exact: true })
    .click()
  await expect(page.getByRole('button', { name: longCategory, exact: true })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: `${output}/long-text-mobile.png`, fullPage: true })
  await page.getByRole('button', { name: longCategory, exact: true }).click()
  await page.getByLabel('Tìm sản phẩm', { exact: true }).fill('Từ khóa chưa gửi')
  await page.getByRole('button', { name: 'Xóa bộ lọc', exact: true }).click()
  await expect(page.getByLabel('Tìm sản phẩm', { exact: true })).toHaveValue('')
  await expect(page).toHaveURL(/#\/$/)
  await page.setViewportSize({ width: 1440, height: 1000 })
  await page.getByRole('link', { name: 'Tài khoản', exact: true }).click()
  await page.getByRole('button', { name: 'Thêm địa chỉ', exact: true }).click()
  await page.getByLabel('Người nhận', { exact: true }).fill('Khách demo FE')
  await page.getByLabel('Số điện thoại', { exact: true }).fill('0901234567')
  await page.getByLabel('Địa chỉ', { exact: true }).fill('Địa chỉ kiểm chứng FE')
  await page.getByRole('button', { name: 'Lưu địa chỉ', exact: true }).click()
  await expect(page.getByText('Địa chỉ kiểm chứng FE', { exact: true })).toBeVisible()
  await page.getByRole('link', { name: 'Giỏ hàng', exact: true }).click()
  await page
    .getByRole('checkbox', {
      name: 'Tôi xác nhận giá, địa chỉ và phương thức thanh toán hiện tại.',
    })
    .check()
  await page.getByRole('button', { name: 'Đặt hàng', exact: true }).click()
  await expect(page).toHaveURL(/#\/orders\//)
  const orderId = page.url().split('/orders/')[1]
  await expect(
    page.getByRole('list', { name: 'Tiến trình đơn hàng' }).locator('[aria-current="step"]'),
  ).toContainText('Chờ xác nhận')
  await page.setViewportSize({ width: 375, height: 812 })
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: `${output}/order-mobile.png`, fullPage: true })
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: 'Hủy đơn hàng', exact: true }).click()
  await expect(page.getByText(/^Đã hủy ·/)).toBeVisible()
  await expect(page.getByRole('list', { name: 'Tiến trình đơn hàng' })).toHaveCount(0)
  await page.setViewportSize({ width: 1440, height: 1000 })
  await page.getByRole('button', { name: 'Đăng xuất', exact: true }).click()
  await page.goto('/#/login')
  await login(true)
  await page.screenshot({ path: `${output}/admin-desktop.png`, fullPage: true })
  await page.setViewportSize({ width: 375, height: 812 })
  const table = page.getByRole('region', { name: 'Bảng dữ liệu có thể cuộn' })
  await table.focus()
  await page.keyboard.press('ArrowRight')
  await expect.poll(() => table.evaluate((element) => element.scrollLeft)).toBeGreaterThan(0)
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await expect(table).toBeFocused()
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.screenshot({ path: `${output}/admin-mobile.png`, fullPage: true })
  const adminNav = page.getByRole('navigation', { name: 'Quản trị cửa hàng' })
  await adminNav.getByRole('link', { name: 'Đơn hàng', exact: true }).click()
  await page
    .getByRole('link')
    .filter({ hasText: `Đơn ${orderId}` })
    .click()
  await expect(adminNav.getByRole('link', { name: 'Đơn hàng', exact: true })).toHaveAttribute(
    'aria-current',
    'page',
  )
  await expect(adminNav.getByRole('link', { name: 'Đơn hàng', exact: true })).toBeInViewport()
})

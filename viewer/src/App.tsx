import { useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import SessionProvider from './SessionProvider'
import { errorMessage } from './api'
import { useSession } from './session'
import { useRoute } from './hooks'
import { Failure, Loading } from './ui'
import Icon from './components/Icon'
import AccountPage from './pages/AccountPage'
import NotificationsPage from './pages/NotificationsPage'
import CartPage from './pages/CartPage'
import OrdersPage from './pages/OrdersPage'
import AdminPage from './pages/AdminPage'
import AuthPage from './pages/AuthPage'
import CatalogPage from './pages/CatalogPage'
import FoundationPage from './pages/FoundationPage'
import ProductPage from './pages/ProductPage'

export default function App() {
  return (
    <SessionProvider>
      <Workspace />
    </SessionProvider>
  )
}
function Workspace() {
  const location = useRoute()
  const route = location.split('?')[0]
  const session = useSession()
  const [error, setError] = useState('')
  useEffect(() => {
    window.scrollTo(0, 0)
    document.getElementById('main-content')?.focus({ preventScroll: true })
  }, [route])
  const logout = async () => {
    setError('')
    try {
      const before = window.location.hash
      await session.logout()
      if (window.location.hash === before) window.location.hash = '/'
    } catch (error) {
      setError(errorMessage(error))
    }
  }
  let content: ReactNode
  if (route === '/') content = <CatalogPage key={session.user?.id ?? 'guest'} />
  else if (route === '/system') content = <FoundationPage />
  else if (route === '/login' || route === '/register')
    content = <AuthPage key={route} register={route === '/register'} />
  else if (route.startsWith('/products/'))
    content = <ProductPage key={route} id={route.slice('/products/'.length)} />
  else if (
    route === '/notifications' ||
    route === '/account' ||
    route === '/cart' ||
    route === '/orders' ||
    route.startsWith('/orders/') ||
    route.startsWith('/admin/')
  ) {
    if (!session.ready)
      content = (
        <main className="page">
          <Loading />
        </main>
      )
    else if (!session.user)
      content = (
        <main className="page">
          <section className="panel">
            <h1 className="text-2xl font-medium">Bạn cần đăng nhập</h1>
            <p className="mt-4 text-stone-600">Vui lòng đăng nhập để truy cập khu vực này.</p>
            <a
              className="button-primary mt-6 inline-block"
              href={`#/login?next=${encodeURIComponent(location)}`}
            >
              Đến trang đăng nhập
            </a>
          </section>
        </main>
      )
    else if (route.startsWith('/admin/') && session.user.role !== 'Admin')
      content = (
        <main className="page">
          <Failure message="Bạn không có quyền truy cập khu vực quản trị." />
        </main>
      )
    else if (route === '/notifications') content = <NotificationsPage key={session.user.id} />
    else if (route === '/account') content = <AccountPage key={session.user.id} />
    else if (route === '/cart') content = <CartPage key={session.user.id} />
    else if (route === '/orders' || route.startsWith('/orders/'))
      content = (
        <main className="page">
          <OrdersPage
            key={`${route}-${session.user.id}`}
            id={route === '/orders' ? undefined : route.slice('/orders/'.length)}
          />
        </main>
      )
    else
      content = (
        <AdminPage key={`${route}-${session.user.id}`} tab={route.slice('/admin/'.length)} />
      )
  } else
    content = (
      <main className="page">
        <Failure message="Không tìm thấy trang. Vui lòng quay về danh mục." />
      </main>
    )
  return (
    <div className="site-shell">
      <a
        className="skip-link"
        href="#main-content"
        onClick={(event) => {
          event.preventDefault()
          document.getElementById('main-content')?.focus()
        }}
      >
        Bỏ qua điều hướng
      </a>
      <SiteHeader key={location} route={route} logout={() => void logout()} />
      {(error || session.sessionError) && (
        <div className="page !py-4">
          <Failure message={error || session.sessionError || ''} />
        </div>
      )}
      <div id="main-content" tabIndex={-1} className="content-slot">
        {content}
      </div>
      <footer className="site-footer">
        <div>
          <a href="#/" className="footer-brand brand-wordmark">
            Daisy
          </a>
          <p>Chọn những điều giản dị cho không gian của bạn.</p>
        </div>
        <nav aria-label="Liên kết cuối trang">
          <a href="#/">Khám phá bộ sưu tập</a>
          <a href="#/system">Trạng thái hệ thống</a>
          <a href="/api-docs/index.html">Tài liệu API ↗</a>
          <a href="/catalog-demo/index.html">Nguồn ảnh và dữ liệu</a>
        </nav>
        <details className="footer-help">
          <summary>Hỗ trợ mua hàng</summary>
          <p>
            Đăng nhập để thêm sản phẩm vào giỏ. Chọn địa chỉ giao hàng, áp dụng một mã ưu đãi và
            kiểm tra tổng tiền trước khi xác nhận.
          </p>
          <p>
            Kiểm tra tiến độ và các thao tác còn khả dụng trong <a href="#/orders">Đơn hàng</a>.
            Danh sách yêu thích và lịch sử xem được lưu trên trình duyệt này.
          </p>
        </details>
        <p className="footer-note">Dự án thương mại điện tử · Phiên bản đồ án</p>
      </footer>
    </div>
  )
}
function SiteHeader({ route, logout }: { route: string; logout: () => void }) {
  const session = useSession()
  const [open, setOpen] = useState(false)
  const toggle = useRef<HTMLButtonElement>(null)
  const link = (path: string, label: string) => (
    <a
      href={`#${path}`}
      className="nav-link"
      aria-current={
        (
          path === '/'
            ? route === '/' || route.startsWith('/products/')
            : route === path || route.startsWith(path + '/')
        )
          ? 'page'
          : undefined
      }
    >
      {label}
    </a>
  )
  return (
    <header className="site-header">
      <div className="header-inner">
        <a href="#/" className="brand" aria-label="Daisy, trang chủ">
          <span className="brand-wordmark">Daisy</span>
        </a>
        <button
          ref={toggle}
          type="button"
          className="menu-toggle"
          aria-expanded={open}
          aria-controls="primary-navigation"
          aria-label={open ? 'Đóng menu' : 'Mở menu'}
          onClick={() => setOpen(!open)}
        >
          <Icon name={open ? 'close' : 'menu'} />
          Menu
        </button>
        <nav
          id="primary-navigation"
          className="main-nav"
          data-open={open}
          aria-label="Điều hướng chính"
          onKeyDown={(event) => {
            if (event.key === 'Escape') {
              setOpen(false)
              toggle.current?.focus()
            }
          }}
        >
          {link('/', 'Cửa hàng')}
          {link('/system', 'Trạng thái')}
          {!session.ready ? (
            <span className="nav-pending" role="status">
              Đang mở phiên…
            </span>
          ) : session.user ? (
            <>
              {link('/notifications', 'Thông báo')}
              {link('/cart', 'Giỏ hàng')}
              {link('/orders', 'Đơn hàng')}
              {link('/account', 'Tài khoản')}
              {session.user.role === 'Admin' && (
                <a
                  className="nav-link"
                  href="#/admin/products"
                  aria-current={route.startsWith('/admin/') ? 'page' : undefined}
                >
                  Quản trị
                </a>
              )}
              <button className="button-secondary" onClick={logout}>
                Đăng xuất
              </button>
              <span className="mobile-greeting">Xin chào, {session.user.name}</span>
            </>
          ) : (
            <>
              {link('/login', 'Đăng nhập')}
              <a href="#/register" className="button-primary">
                Đăng ký
              </a>
            </>
          )}
        </nav>
      </div>
    </header>
  )
}

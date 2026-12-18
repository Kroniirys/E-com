import { useEffect, useState, useRef } from 'react'
import type { ReactNode } from 'react'
import type { components } from '../api.generated'
import { money, errorMessage } from '../api'
import type { Product, Page } from '../api'
import { useLoad } from '../hooks'
import { useSession } from '../session'
import ProductImage from './ProductImage'
import ProductGallery from './ProductGallery'
import { Failure, Loading } from '../ui'

export function Sheet({
  title,
  close,
  children,
}: {
  title: string
  close: () => void
  children: ReactNode
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const el = ref.current!
    el.showModal()
    return () => el.close()
  }, [])
  return (
    <dialog ref={ref} className="shop-sheet" aria-label={title} onCancel={close}>
      <header>
        <h2>{title}</h2>
        <button onClick={close} aria-label="Đóng">
          ×
        </button>
      </header>
      {children}
    </dialog>
  )
}

export function MiniCart() {
  const state = useLoad<components['schemas']['Cart']>('/api/v1/cart')
  if (state.error) return <Failure message={state.error} retry={state.reload} />
  if (!state.data) return <Loading />
  return (
    <>
      <p role="status" className="my-5 text-emerald-800">
        Đã thêm vào giỏ hàng
      </p>
      {state.data.items.map((item) => (
        <div key={item.id} className="shop-row">
          <ProductImage src={item.image_url} alt={item.name} />
          <span>
            {item.name} × {item.quantity}
          </span>
          <strong>{money(item.line_total_minor)}</strong>
        </div>
      ))}
      <p className="my-6">
        Tạm tính <strong>{money(state.data.subtotal_minor)}</strong>
      </p>
      <a href="#/cart" className="button-primary block">
        Xem giỏ hàng và thanh toán
      </a>
    </>
  )
}

export function CardActions({
  product,
  saved,
  toggle,
  href,
}: {
  product: Product
  saved: boolean
  toggle: () => void
  href: string
}) {
  const { api, user } = useSession()
  const [sheet, setSheet] = useState<'quick' | 'cart' | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function add() {
    if (!user) {
      window.location.hash = '/login?next=' + encodeURIComponent(href.slice(1))
      return
    }
    setBusy(true)
    setError('')
    try {
      await api.request('POST', '/api/v1/cart/items', { product_id: product.id, quantity: 1 })
      setSheet('cart')
    } catch (e) {
      setError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }
  const buy = (
    <button className="button-primary" onClick={add} disabled={busy || product.out_of_stock}>
      {busy ? 'Đang thêm…' : 'Thêm vào giỏ'}
    </button>
  )
  return (
    <div className="shop-actions">
      <button
        className="heart"
        onClick={toggle}
        aria-label={'Yêu thích ' + product.name}
        aria-pressed={saved}
      >
        {saved ? '♥' : '♡'}
      </button>
      <button className="button-secondary" onClick={() => setSheet('quick')}>
        Xem nhanh
      </button>
      {buy}
      {error && !sheet && <p role="alert">{error}</p>}
      {sheet && (
        <Sheet title={sheet === 'cart' ? 'Giỏ hàng' : 'Xem nhanh'} close={() => setSheet(null)}>
          {sheet === 'cart' ? (
            <MiniCart />
          ) : (
            <>
              <ProductGallery images={product.images} name={product.name} />
              <h3 className="my-4">{product.name}</h3>
              <strong>{money(product.price_minor)}</strong>
              <p className="my-4 whitespace-pre-line">{product.description}</p>
              {error && <p role="alert">{error}</p>}
              {buy}{' '}
              <a href={href} className="underline">
                Xem chi tiết
              </a>
            </>
          )}
        </Sheet>
      )}
    </div>
  )
}

export function Suggestions({ query }: { query: string }) {
  const [term, setTerm] = useState('')
  useEffect(() => {
    const timer = setTimeout(() => setTerm(query), 300)
    return () => clearTimeout(timer)
  }, [query])
  return term.length >= 2 && term === query ? (
    <ProductLinks path={'q=' + encodeURIComponent(term)} title="Gợi ý tìm kiếm" />
  ) : null
}
export function ProductLinks({
  path,
  title,
  exclude,
}: {
  path: string
  title: string
  exclude?: string
}) {
  const state = useLoad<Page<Product>>('/api/v1/products?page_size=5&' + path, false)
  const items = state.data?.items.filter((p) => p.id !== exclude).slice(0, 4)
  if (!items?.length) return null
  return <Links items={items} title={title} />
}
function Links({ items, title }: { items: Product[]; title: string }) {
  return (
    <section className="product-links">
      <h3>{title}</h3>
      {items.map((p) => (
        <a className="shop-row" href={'#/products/' + p.id} key={p.id}>
          <ProductImage src={p.images[0]?.url} alt="" />
          <span>{p.name}</span>
          <strong>{money(p.price_minor)}</strong>
        </a>
      ))}
    </section>
  )
}

export function Discover({ recent }: { recent: string[] }) {
  const popular = useLoad<Product[]>('/api/v1/popular', false)
  const best = useLoad<Page<Product>>(
    '/api/v1/products?sort=best_seller&page_size=4&available=true',
    false,
  )
  return (
    <div className="discovery">
      {recent.length > 0 && <Personalized id={recent[0]} />}
      {Array.isArray(popular.data) && popular.data.length > 0 && (
        <Links items={popular.data} title="Xu hướng tuần này" />
      )}
      {!!best.data?.items.length && (
        <Links items={best.data.items} title="Bán chạy trong 30 ngày" />
      )}
    </div>
  )
}
function Personalized({ id }: { id: string }) {
  const product = useLoad<Product>('/api/v1/products/' + id, false)
  const category = product.data?.category_ids?.[0]
  return category ? (
    <ProductLinks
      title="Gợi ý từ lần xem gần nhất"
      exclude={id}
      path={'available=true&category_id=' + category}
    />
  ) : null
}
export function Offers({ select }: { select?: (code: string) => void }) {
  const state = useLoad<components['schemas']['Offer'][]>('/api/v1/offers', false)
  const [now, setNow] = useState(Date.now)
  const [copied, setCopied] = useState('')
  useEffect(() => {
    if (!state.data?.length) return
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [state.data])
  if (!state.data?.length) return null
  return (
    <div className="offers">
      {state.data.map((offer) => {
        const seconds = Math.ceil((Date.parse(offer.expires_at) - now) / 1000)
        if (seconds <= 0) return null
        const clock = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60]
          .map((n) => String(n).padStart(2, '0'))
          .join(':')
        return (
          <article key={offer.code}>
            <strong>
              {offer.campaign === 'combo' ? 'Combo từ 2 sản phẩm khác nhau' : 'Flash Sale'} · Giảm{' '}
              {offer.kind === 'Fixed' ? money(offer.value) : offer.value + '%'}
            </strong>
            <p>
              {offer.minimum_minor > 0 ? 'Đơn từ ' + money(offer.minimum_minor) + ' · ' : ''}Còn{' '}
              {clock}
            </p>
            <button
              type="button"
              onClick={async () => {
                if (select) {
                  select(offer.code)
                  return
                }
                try {
                  await navigator.clipboard.writeText(offer.code)
                  setCopied(offer.code)
                } catch {
                  setCopied('!' + offer.code)
                }
              }}
            >
              {select
                ? 'Chọn mã'
                : copied === offer.code
                  ? 'Đã sao chép'
                  : copied === '!' + offer.code
                    ? 'Sao chép thủ công'
                    : 'Sao chép mã'}{' '}
              · {offer.code}
            </button>
          </article>
        )
      })}
    </div>
  )
}

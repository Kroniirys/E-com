import { Discover, CardActions, Offers, Suggestions } from '../components/Shopping'
import { productIDs, remember } from '../shopping-history'
import { useSession } from '../session'
import { useRef, useState, useEffect } from 'react'
import type { FormEvent } from 'react'
import { money } from '../api'
import type { Page, Product } from '../api'
import { catalogHref, readCatalogFilters } from '../catalog-filters'
import type { CatalogFilters } from '../catalog-filters'
import { navigate, useCategoryOptions, useLoad, useRoute } from '../hooks'
import { EmptyState, Failure, Field, ListState, Pagination } from '../ui'
import Icon from '../components/Icon'
import ProductImage from '../components/ProductImage'

const categoryPhotos = new Map([
  ['demo-ghe', 'da7198819c3eb197b1b24aeb'],
  ['demo-sofa', '0dff8fe1234432eb2f9a83e4'],
  ['demo-ban', 'ad61d82ba0e4707c5c365442'],
  ['demo-den', '2e8a788c61ebcdf41fbba8a9'],
  ['demo-tu-ke', '70db1dda928b74743b192ea4'],
  ['demo-quat', 'aa756feebe232562adadc7c9'],
  ['demo-nha-bep', 'f10f08304c6b4bc2649b9851'],
  ['demo-giuong', '336d60d8ce180e9cc79a0743'],
  ['demo-tham', 'e6c608284200f1b231557661'],
  ['demo-tranh', 'b33b49e9f492b0dba14ff64e'],
  ['demo-goi', '41a06307a772613fafdbc36c'],
  ['demo-guong', '6bcca871788e35bf95db1217'],
  ['demo-chau', '78e0a2c52572cddc802a99ce'],
  ['demo-don', '212a8814f85b392257fda0b0'],
])

function collections(items: Product[], browsing: boolean) {
  if (!browsing) return [{ title: '', products: items }]
  const deals = items.filter(
    (item) => item.original_price_minor > item.price_minor && !item.out_of_stock,
  )
  const regular = items.filter((item) => !deals.includes(item))
  return [
    { title: 'Đang giảm giá', products: deals },
    { title: 'Hàng mới về', products: regular.slice(0, 4) },
    { title: 'Khám phá thêm', products: regular.slice(4) },
  ].filter((group) => group.products.length)
}

const banners = [
  ['Một chút bình yên,', 'cho từng góc nhỏ.', 'c391489f93e8608640a834ea'],
  ['Góc bếp ấm áp,', 'bữa cơm sum vầy.', 'fb272965e399c8ce33703ec1'],
  ['Đón nắng vào nhà,', 'thảnh thơi mỗi sáng.', 'a2515babdce12fd6f4f540ae'],
]
export default function CatalogPage() {
  const [slide, changeSlide] = useState(0)
  const [paused, pause] = useState(
    () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? true,
  )
  useEffect(() => {
    if (paused) return
    const timer = setInterval(() => changeSlide((i) => (i + 1) % banners.length), 7000)
    return () => clearInterval(timer)
  }, [paused])
  const { user } = useSession()
  const key = 'daisy.saved.' + (user?.id ?? 'guest')
  const [saved, setSaved] = useState(() => productIDs(key))
  const [term, setTerm] = useState('')

  const searchInput = useRef<HTMLInputElement>(null)
  const filters = readCatalogFilters(useRoute())
  const { query, category, sort, page } = filters
  const categories = useCategoryOptions()
  const parameters = new URLSearchParams({ q: query, sort, page: String(page), page_size: '12' })
  if (filters.room) parameters.set('room', filters.room)
  if (category) parameters.set('category_id', category)
  const recent = productIDs('daisy.recent.' + (user?.id ?? 'guest'))
  const ids = filters.shelf === 'saved' ? saved : recent
  if (filters.shelf) parameters.set('ids', ids.join(',') || '00000000-0000-0000-0000-000000000000')
  for (const field of ['min_price', 'max_price', 'rating', 'sale', 'available'] as const) {
    if (filters[field]) parameters.set(field, filters[field])
  }
  const state = useLoad<Page<Product>>(`/api/v1/products?${parameters}`, false)
  const update = (values: Partial<CatalogFilters>) => {
    setTerm('')
    navigate(catalogHref({ ...filters, page: 1, ...values }).slice(1))
  }
  const search = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    update({ query: String(new FormData(event.currentTarget).get('q') ?? '').trim() })
  }
  const filtered = catalogHref({ ...filters, page: 1 }) !== '#/'
  const reset = () => {
    if (searchInput.current) searchInput.current.value = ''
    setTerm('')
    navigate('/')
  }
  return (
    <main className="page catalog-page">
      <section className="store-hero">
        <img alt="" className="banner-shot" src={'/catalog-demo/' + banners[slide][2] + '.jpg'} />
        <div className="hero-copy">
          <p className="eyebrow">
            <span className="eyebrow-line" /> Nội thất và thiết bị gia dụng
          </p>
          <h1>
            {banners[slide][0]} <em>{banners[slide][1]}</em>
          </h1>
        </div>
        <button
          className="button-primary hero-cta"
          onClick={() => {
            const target = document.getElementById('catalog-title')
            target?.focus({ preventScroll: true })
            target?.scrollIntoView({
              behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches
                ? 'auto'
                : 'smooth',
              block: 'start',
            })
          }}
        >
          Khám phá bộ sưu tập <Icon name="arrow" />
        </button>
        <div className="banner-controls">
          {banners.map(([label], i) => (
            <button
              key={label}
              aria-label={'Ảnh ' + (i + 1)}
              aria-pressed={slide === i}
              onClick={() => {
                changeSlide(i)
                pause(true)
              }}
            />
          ))}
          <button
            aria-label={paused ? 'Tự chuyển ảnh' : 'Tạm dừng chuyển ảnh'}
            onClick={() => pause(!paused)}
          >
            {paused ? '▶' : 'Ⅱ'}
          </button>
        </div>
      </section>
      <Offers />
      <section aria-labelledby="catalog-title" className="catalog-section">
        <div className="section-heading">
          <div>
            <h2 id="catalog-title" tabIndex={-1}>
              Khám phá sản phẩm
            </h2>
          </div>
          <p>
            {state.data
              ? `${state.data.total} sản phẩm trong bộ sưu tập`
              : 'Tìm một món đồ bạn yêu thích'}
          </p>
        </div>
        <div className="category-strip" role="group" aria-label="Chọn nhanh danh mục">
          <button
            className="category-chip"
            aria-pressed={!category}
            onClick={() => update({ category: '' })}
          >
            <span className="category-art">
              <Icon name="bag" className="size-8" />
            </span>
            Tất cả
          </button>
          {categories.items.map((c) => {
            const photo = categoryPhotos.get(c.slug)
            return (
              <button
                key={c.id}
                className="category-chip"
                aria-pressed={category === c.id}
                onClick={() => update({ category: c.id })}
              >
                <span className="category-art">
                  {photo ? (
                    <img src={`/catalog-demo/${photo}.jpg`} alt="" loading="lazy" />
                  ) : (
                    <Icon name="box" className="size-8" />
                  )}
                </span>
                {c.name}
              </button>
            )
          })}
        </div>
        <div className="catalog-toolbar">
          <form onSubmit={search} className="catalog-search">
            <Field label="Tìm sản phẩm">
              <input
                key={query}
                ref={searchInput}
                type="search"
                className="input"
                name="q"
                placeholder="Tên sản phẩm hoặc SKU"
                defaultValue={query}
                onChange={(e) => setTerm(e.target.value.trim())}
                onKeyDown={(e) => {
                  if (e.key === 'Escape') setTerm('')
                }}
                maxLength={200}
              />
            </Field>
            <button className="button-primary" type="submit" aria-label="Tìm kiếm">
              <Icon name="search" />
              <span>Tìm kiếm</span>
            </button>
          </form>
          <Field label="Danh mục">
            <select
              className="input"
              value={category}
              onChange={(e) => update({ category: e.target.value })}
              disabled={categories.loading}
            >
              <option value="">Tất cả danh mục</option>
              {categories.items.map((item) => (
                <option value={item.id} key={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Sắp xếp">
            <select
              className="input"
              value={sort}
              onChange={(e) => update({ sort: e.target.value })}
            >
              <option value="created_at">Mới nhất</option>
              <option value="trending">Xu hướng · 7 ngày</option>
              <option value="best_seller">Bán chạy · 30 ngày</option>
              <option value="name">Tên sản phẩm</option>
              <option value="price_asc">Giá tăng dần</option>
              <option value="price_desc">Giá giảm dần</option>
            </select>
          </Field>
        </div>
        <Suggestions query={term} />
        <div className="browse-tools">
          <select
            aria-label="Mua theo phòng"
            value={filters.room ?? ''}
            onChange={(e) => update({ room: e.target.value, category: '' })}
          >
            <option value="">Mọi không gian</option>
            <option value="living">Phòng khách</option>
            <option value="bedroom">Phòng ngủ</option>
            <option value="kitchen">Phòng bếp</option>
            <option value="office">Góc làm việc</option>
          </select>
          {(
            [
              ['sale', 'Đang giảm giá'],
              ['available', 'Còn hàng'],
            ] as const
          ).map(([field, name]) => (
            <button
              key={field}
              aria-pressed={!!filters[field]}
              onClick={() => update({ [field]: filters[field] ? undefined : 'true' })}
            >
              {name}
            </button>
          ))}
          <button
            aria-pressed={filters.shelf === 'saved'}
            onClick={() => update({ shelf: filters.shelf === 'saved' ? undefined : 'saved' })}
          >
            ♥ Yêu thích ({saved.length})
          </button>
          <button
            aria-pressed={filters.shelf === 'recent'}
            onClick={() => update({ shelf: filters.shelf === 'recent' ? undefined : 'recent' })}
          >
            Đã xem
          </button>
          <details>
            <summary>Giá và đánh giá</summary>
            <form
              key={catalogHref(filters)}
              onSubmit={(event) => {
                event.preventDefault()
                const data = new FormData(event.currentTarget)
                update({
                  min_price: String(data.get('min')),
                  max_price: String(data.get('max')),
                  rating: String(data.get('rating')),
                })
              }}
            >
              <Field label="Từ (₫)">
                <input
                  name="min"
                  className="input"
                  type="number"
                  min="0"
                  max="9000000000000"
                  defaultValue={filters.min_price}
                />
              </Field>
              <Field label="Đến (₫)">
                <input
                  name="max"
                  className="input"
                  type="number"
                  min="1"
                  max="9000000000000"
                  defaultValue={filters.max_price}
                />
              </Field>
              <Field label="Đánh giá">
                <select className="input" name="rating" defaultValue={filters.rating ?? ''}>
                  <option value="">Tất cả</option>
                  {[5, 4, 3, 2, 1].map((n) => (
                    <option key={n} value={n}>
                      Từ {n} sao
                    </option>
                  ))}
                </select>
              </Field>
              <button className="button-primary">Áp dụng</button>
            </form>
          </details>
        </div>
        {filtered && (
          <button className="clear-filters" onClick={reset}>
            <Icon name="close" className="size-4" />
            Xóa bộ lọc
          </button>
        )}

        {categories.error && <Failure message={categories.error} retry={categories.reload} />}
        {query && (
          <p className="search-summary">
            Kết quả cho <strong>“{query}”</strong>
          </p>
        )}
        {state.loading ? (
          <div className="product-grid" role="status" aria-label="Đang tải sản phẩm">
            {[1, 2, 3, 4].map((i) => (
              <div key={i} className="catalog-skeleton" />
            ))}
          </div>
        ) : (
          <ListState state={state}>
            {(data) => (
              <>
                {data.items.length === 0 ? (
                  <EmptyState
                    title="Không tìm thấy sản phẩm"
                    description="Thử một từ khóa khác hoặc bỏ bớt bộ lọc để khám phá thêm."
                  >
                    <button className="button-secondary" onClick={filtered ? reset : state.reload}>
                      {filtered ? 'Xem tất cả sản phẩm' : 'Tải lại danh mục'}
                    </button>
                  </EmptyState>
                ) : (
                  collections(data.items, !filtered && page === 1).map(({ title, products }) => (
                    <div className="collection" key={title}>
                      {title && <h3 className="collection-title">{title}</h3>}
                      <div className="product-grid">
                        {products.map((product) => {
                          const from = catalogHref(filters).slice(1)
                          const discount =
                            product.original_price_minor > product.price_minor
                              ? Math.floor(
                                  ((product.original_price_minor - product.price_minor) * 100) /
                                    product.original_price_minor,
                                )
                              : 0
                          const href = `#/products/${product.id}${from !== '/' ? '?from=' + encodeURIComponent(from) : ''}`
                          return (
                            <article key={product.id} className="product-card">
                              <a href={href} className="product-link">
                                <div className="product-card-image">
                                  <ProductImage
                                    src={product.images[0]?.url}
                                    alt={product.images[0]?.alt || product.name}
                                  />
                                  {discount > 0 && (
                                    <span className="discount-badge">−{discount}%</span>
                                  )}
                                </div>
                                <div className="product-card-copy">
                                  <h3>{product.name}</h3>
                                  {!!product.review_count && (
                                    <span className="rating">
                                      ★ {product.rating} · {product.review_count} đánh giá
                                    </span>
                                  )}
                                  <div className="product-price">
                                    <strong>{money(product.price_minor)}</strong>
                                    {product.original_price_minor > product.price_minor && (
                                      <del>{money(product.original_price_minor)}</del>
                                    )}
                                    <span className="product-card-arrow">
                                      <Icon name="arrow" />
                                    </span>
                                  </div>
                                  <span
                                    className={`stock-badge ${product.out_of_stock ? 'stock-empty' : ''}`}
                                  >
                                    <span />
                                    {product.out_of_stock ? 'Hết hàng' : 'Còn hàng'}
                                  </span>
                                </div>
                              </a>
                              <CardActions
                                product={product}
                                href={href}
                                saved={saved.includes(product.id)}
                                toggle={() => {
                                  const next = saved.includes(product.id)
                                    ? saved.filter((id) => id !== product.id)
                                    : [product.id, ...saved].slice(0, 100)
                                  remember(key, next)
                                  setSaved(next)
                                }}
                              />
                            </article>
                          )
                        })}
                      </div>
                    </div>
                  ))
                )}
                <Pagination
                  page={page}
                  pageSize={12}
                  total={data.total}
                  change={(value) => update({ page: value })}
                />
              </>
            )}
          </ListState>
        )}
        {!filtered && page === 1 && <Discover recent={recent} />}
      </section>
    </main>
  )
}

import { useRef } from 'react'
import type { FormEvent } from 'react'
import { money } from '../api'
import type { Page, Product } from '../api'
import { catalogHref, readCatalogFilters } from '../catalog-filters'
import type { CatalogFilters } from '../catalog-filters'
import { useCategoryOptions, useLoad, useRoute } from '../hooks'
import { EmptyState, Failure, Field, ListState, Pagination } from '../ui'
import Icon from '../components/Icon'
import ProductImage from '../components/ProductImage'
import RoomIllustration from '../components/RoomIllustration'

export default function CatalogPage() {
  const searchInput = useRef<HTMLInputElement>(null)
  const filters = readCatalogFilters(useRoute())
  const { query, category, sort, page } = filters
  const categories = useCategoryOptions()
  const parameters = new URLSearchParams({ q: query, sort, page: String(page), page_size: '12' })
  if (category) parameters.set('category_id', category)
  const state = useLoad<Page<Product>>(`/api/v1/products?${parameters}`, false)
  const update = (values: Partial<CatalogFilters>) => {
    window.location.hash = catalogHref({ ...filters, page: 1, ...values }).slice(1)
  }
  const search = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    update({ query: String(new FormData(event.currentTarget).get('q') ?? '').trim() })
  }
  const filtered = !!(query || category || sort !== 'created_at')
  const reset = () => {
    if (searchInput.current) searchInput.current.value = ''
    window.location.hash = '/'
  }
  return (
    <main className="page catalog-page">
      <section className="store-hero">
        <div className="hero-copy">
          <p className="eyebrow">
            <span className="eyebrow-line" /> Dành cho những ngày ở nhà
          </p>
          <h1>
            Một chút bình yên,
            <br />
            <em>cho từng góc nhỏ.</em>
          </h1>
          <p className="hero-description">
            Những món đồ giản dị, một không gian thật riêng. Khám phá những lựa chọn cho tổ ấm của
            bạn.
          </p>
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
          <span className="hero-caption">Ít hơn một chút. Vừa vặn hơn mỗi ngày.</span>
        </div>
        <div className="hero-art">
          <span className="hero-art-label">GÓC NHỎ / CẢM HỨNG LỚN</span>
          <RoomIllustration />
          <span className="hero-art-note">Một không gian để trở về.</span>
        </div>
      </section>
      <div className="store-promises" aria-label="Trải nghiệm mua sắm">
        <div>
          <Icon name="search" />
          <span>
            Tìm món đồ phù hợp<small>Tìm kiếm, lọc theo danh mục</small>
          </span>
        </div>
        <div>
          <Icon name="box" />
          <span>
            Tồn kho rõ ràng<small>Xem số lượng trước khi mua</small>
          </span>
        </div>
        <div>
          <Icon name="truck" />
          <span>
            Theo dõi từng đơn<small>Cập nhật trạng thái trong tài khoản</small>
          </span>
        </div>
      </div>
      <section aria-labelledby="catalog-title" className="catalog-section">
        <div className="section-heading">
          <div>
            <p className="eyebrow">Những lựa chọn cho bạn</p>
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
              <option value="name">Tên sản phẩm</option>
              <option value="price_asc">Giá tăng dần</option>
              <option value="price_desc">Giá giảm dần</option>
            </select>
          </Field>
        </div>
        <div className="category-strip" role="group" aria-label="Chọn nhanh danh mục">
          <button
            className="category-chip"
            aria-pressed={!category}
            onClick={() => update({ category: '' })}
          >
            Tất cả
          </button>
          {categories.items.slice(0, 8).map((c) => (
            <button
              key={c.id}
              className="category-chip"
              aria-pressed={category === c.id}
              onClick={() => update({ category: c.id })}
            >
              {c.name}
            </button>
          ))}
          {filtered && (
            <button className="clear-filters" onClick={reset}>
              <Icon name="close" className="size-4" />
              Xóa bộ lọc
            </button>
          )}
        </div>
        {categories.error && <Failure message={categories.error} retry={categories.reload} />}
        {query && (
          <p className="search-summary">
            Kết quả cho <strong>“{query}”</strong>
          </p>
        )}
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
                <div className="product-grid">
                  {data.items.map((product) => {
                    const from = catalogHref(filters).slice(1)
                    const discount =
                      product.original_price_minor > product.price_minor
                        ? Math.floor((1 - product.price_minor / product.original_price_minor) * 100)
                        : 0
                    return (
                      <a
                        key={product.id}
                        href={`#/products/${product.id}${from !== '/' ? '?from=' + encodeURIComponent(from) : ''}`}
                        className="product-card"
                      >
                        <div className="product-card-image">
                          <ProductImage
                            src={product.images[0]?.url}
                            alt={product.images[0]?.alt || product.name}
                          />
                          <span
                            className={`stock-badge ${product.out_of_stock ? 'stock-empty' : ''}`}
                          >
                            <span />
                            {product.out_of_stock ? 'Hết hàng' : 'Còn hàng'}
                          </span>
                          {discount > 0 && <span className="discount-badge">−{discount}%</span>}
                        </div>
                        <div className="product-card-copy">
                          <p className="product-sku">{product.sku}</p>
                          <h3>{product.name}</h3>
                          <div className="product-price">
                            <strong>{money(product.price_minor)}</strong>
                            {product.original_price_minor > product.price_minor && (
                              <del>{money(product.original_price_minor)}</del>
                            )}
                            <span className="product-card-arrow">
                              <Icon name="arrow" />
                            </span>
                          </div>
                        </div>
                      </a>
                    )
                  })}
                </div>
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
      </section>
    </main>
  )
}

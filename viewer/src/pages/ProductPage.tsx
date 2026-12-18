import { ProductLinks } from '../components/Shopping'
import { remember, productIDs } from '../shopping-history'
import { useState, useEffect } from 'react'
import ProductReviews from './ProductReviews'
import { money, errorMessage } from '../api'
import { useSession } from '../session'
import type { Product } from '../api'
import { useCategoryOptions, useLoad, useRoute } from '../hooks'
import { catalogReturnHref } from '../catalog-filters'
import ProductGallery from '../components/ProductGallery'
import Icon from '../components/Icon'
import { Failure, Field, Loading, Notice } from '../ui'
export default function ProductPage({ id }: { id: string }) {
  const route = useRoute()
  const state = useLoad<Product>(`/api/v1/products/${encodeURIComponent(id)}?view=true`, false)
  const categories = useCategoryOptions()
  const { api, user } = useSession()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [added, setAdded] = useState(false)
  const recentKey = 'daisy.recent.' + (user?.id ?? 'guest')
  useEffect(() => {
    if (state.data)
      remember(
        recentKey,
        [id, ...productIDs(recentKey).filter((value) => value !== id)].slice(0, 24),
      )
  }, [state.data, id, recentKey])
  if (state.loading)
    return (
      <main className="page">
        <Loading />
      </main>
    )
  if (state.error || !state.data)
    return (
      <main className="page">
        <Failure message={state.error ?? 'Không tìm thấy sản phẩm.'} retry={state.reload} />
      </main>
    )
  const product = state.data
  return (
    <main className="page">
      <a href={catalogReturnHref(route)} className="breadcrumb-link">
        ← Về danh mục
      </a>
      <div className="mt-7 grid gap-10 lg:grid-cols-2">
        <ProductGallery images={product.images} name={product.name} />
        <section className="product-details">
          <p className="eyebrow">{product.sku}</p>
          <h1 className="mt-4 text-4xl font-medium tracking-tight">{product.name}</h1>
          <div className="my-6 flex items-center gap-4">
            <strong className="text-2xl">{money(product.price_minor)}</strong>
            {product.original_price_minor > product.price_minor && (
              <del className="text-stone-400">{money(product.original_price_minor)}</del>
            )}
          </div>
          <p className={`product-availability ${product.out_of_stock ? 'is-empty' : ''}`}>
            <Icon name="box" />
            {product.out_of_stock
              ? 'Sản phẩm hiện đã hết hàng.'
              : `Còn ${product.stock} sản phẩm trong kho.`}
          </p>
          <p className="mt-6 whitespace-pre-wrap leading-8 text-stone-600">
            {product.description || 'Chưa có mô tả cho sản phẩm này.'}
          </p>
          <div className="mt-6 flex flex-wrap gap-2">
            {categories.items
              .filter((item) => product.category_ids.includes(item.id))
              .map((item) => (
                <span key={item.id} className="rounded-full bg-[#fff1c6] px-3 py-1 text-xs">
                  {item.name}
                </span>
              ))}
          </div>
          <div className="product-purchase">
            {error && <Failure message={error} />}
            {added && (
              <Notice>
                Đã thêm vào giỏ hàng.{' '}
                <a href="#/cart" className="underline">
                  Xem giỏ hàng
                </a>
              </Notice>
            )}
            {user ? (
              <form
                className="mt-4 flex flex-wrap items-end gap-3"
                onSubmit={async (e) => {
                  e.preventDefault()
                  const quantity = Number(new FormData(e.currentTarget).get('quantity'))
                  setBusy(true)
                  setError('')
                  setAdded(false)
                  try {
                    await api.request('POST', '/api/v1/cart/items', {
                      product_id: product.id,
                      quantity,
                    })
                    setAdded(true)
                  } catch (error) {
                    setError(errorMessage(error))
                  } finally {
                    setBusy(false)
                  }
                }}
              >
                <Field label="Số lượng mua">
                  <input
                    name="quantity"
                    type="number"
                    className="input !w-24"
                    defaultValue={1}
                    min={1}
                    max={Math.min(1000, product.stock)}
                    required
                    disabled={busy || product.out_of_stock}
                  />
                </Field>
                <button className="button-primary" disabled={busy || product.out_of_stock}>
                  {busy ? 'Đang thêm…' : 'Thêm vào giỏ hàng'}
                </button>
              </form>
            ) : (
              <a
                href={`#/login?next=${encodeURIComponent(route)}`}
                className="button-primary inline-flex"
              >
                Đăng nhập để mua hàng
              </a>
            )}
          </div>
          <p className="purchase-note">
            <Icon name="check" className="size-4" /> Giá và tồn kho được kiểm tra lại trước khi đặt
            hàng.
          </p>
        </section>
      </div>
      {product.category_ids[0] && (
        <ProductLinks
          path={'category_id=' + product.category_ids[0]}
          title="Sản phẩm cùng danh mục"
          exclude={id}
        />
      )}
      <ProductReviews id={id} />
    </main>
  )
}

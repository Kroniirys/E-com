import { useState } from 'react'
import type { Product } from '../api'
import ProductImage from './ProductImage'
export default function ProductGallery({
  images,
  name,
}: {
  images: Product['images']
  name: string
}) {
  const [selected, setSelected] = useState(0)
  const [zoom, setZoom] = useState(false)
  const active = images[selected] ? selected : 0
  const current = images[active]
  return (
    <section className="product-gallery" aria-label="Hình ảnh sản phẩm">
      <div className={zoom ? 'gallery-main zoomed' : 'gallery-main'}>
        {current && (
          <button
            type="button"
            className="zoom-control"
            aria-pressed={zoom}
            onClick={() => setZoom(!zoom)}
          >
            {zoom ? 'Thu nhỏ' : 'Phóng to'}
          </button>
        )}
        <ProductImage src={current?.url} alt={current?.alt || name} loading="eager" />
      </div>
      {images.length > 1 && (
        <div className="gallery-thumbnails" role="group" aria-label="Chọn hình ảnh sản phẩm">
          {images.map((image, index) => (
            <button
              type="button"
              className="gallery-thumbnail"
              aria-label={`Xem ảnh ${index + 1}`}
              aria-pressed={index === active}
              onClick={() => {
                setZoom(false)
                setSelected(index)
              }}
              key={`${image.url}-${index}`}
            >
              <ProductImage src={image.url} alt={image.alt || `${name}, ảnh ${index + 1}`} />
            </button>
          ))}
        </div>
      )}
    </section>
  )
}

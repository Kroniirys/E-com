import { useState } from 'react'
import Icon from './Icon'
export default function ProductImage({
  src,
  alt,
  className = '',
  loading = 'lazy',
}: {
  src?: string
  alt: string
  className?: string
  loading?: 'lazy' | 'eager'
}) {
  const [failed, setFailed] = useState<string | undefined>()
  return src && failed !== src ? (
    <img
      src={src}
      alt={alt}
      loading={loading}
      referrerPolicy="no-referrer"
      className={`product-photo ${className}`}
      onError={() => setFailed(src)}
    />
  ) : (
    <div
      role="img"
      aria-label={`${alt} · Chưa có ảnh`}
      className={`product-placeholder ${className}`}
    >
      <div className="placeholder-orbit" aria-hidden="true">
        <Icon name="box" className="size-14" />
      </div>
      <span className="placeholder-initial" aria-hidden="true">
        {alt.charAt(0)}
      </span>
      <span className="placeholder-caption">Chưa có ảnh</span>
    </div>
  )
}

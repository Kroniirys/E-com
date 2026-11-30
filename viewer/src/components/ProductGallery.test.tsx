import { fireEvent, render, screen, within } from '@testing-library/react'
import { expect, it } from 'vitest'
import ProductGallery from './ProductGallery'
import ProductImage from './ProductImage'

it('lets the selected thumbnail change the primary product image', () => {
  const { container } = render(
    <ProductGallery
      name="Đèn"
      images={[
        { url: '/first.svg', alt: 'Ảnh trước', sort_order: 0 },
        { url: '/second.svg', alt: 'Ảnh sau', sort_order: 1 },
      ]}
    />,
  )
  const main = container.querySelector('.gallery-main') as HTMLElement
  expect(within(main).getByRole('img', { name: 'Ảnh trước' })).toHaveAttribute('src', '/first.svg')
  fireEvent.click(screen.getByRole('button', { name: 'Xem ảnh 2' }))
  expect(within(main).getByRole('img', { name: 'Ảnh sau' })).toHaveAttribute('src', '/second.svg')
  expect(screen.getByRole('button', { name: 'Xem ảnh 2' })).toHaveAttribute('aria-pressed', 'true')
  expect(screen.getByRole('button', { name: 'Xem ảnh 1' })).toHaveAttribute('aria-pressed', 'false')
})
it('recovers from broken image URLs and tries a newly selected source', () => {
  const { rerender } = render(<ProductImage src="/broken.svg" alt="Ghế" />)
  fireEvent.error(screen.getByRole('img', { name: 'Ghế' }))
  expect(screen.getByRole('img', { name: 'Ghế · Chưa có ảnh' })).toBeVisible()
  rerender(<ProductImage src="/available.svg" alt="Ghế" />)
  expect(screen.getByRole('img', { name: 'Ghế' })).toHaveAttribute('src', '/available.svg')
})

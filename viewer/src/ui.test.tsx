import { expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { Field, Pagination } from './ui'

it('keeps select labels independent of options and associates help text', () => {
  render(
    <Field label="Trạng thái" hint="Chọn trạng thái sản phẩm.">
      <select defaultValue="Draft">
        <option value="Draft">Bản nháp</option>
        <option value="Active">Đang hoạt động</option>
      </select>
    </Field>,
  )
  const control = screen.getByLabelText('Trạng thái', { exact: true })
  expect(control).toHaveAccessibleName('Trạng thái')
  expect(control).toHaveAccessibleDescription('Chọn trạng thái sản phẩm.')
})

it('lets users recover to an available page after a list shrinks', () => {
  let selected = 3
  render(
    <Pagination
      page={3}
      pageSize={10}
      total={5}
      change={(page) => {
        selected = page
      }}
    />,
  )
  expect(screen.getByText('0–0 trên 5 kết quả')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: 'Trang trước' }))
  expect(selected).toBe(1)
  expect(screen.getByRole('button', { name: 'Trang sau' })).toBeDisabled()
})

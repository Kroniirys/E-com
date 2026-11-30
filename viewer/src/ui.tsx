import { Children, cloneElement, useId } from 'react'
import type { ReactElement, ReactNode } from 'react'
import type { Page } from './api'
import Icon from './components/Icon'

export function Loading() {
  return (
    <div className="loading-state" role="status" aria-label="Đang tải dữ liệu">
      <span className="loading-spinner" aria-hidden="true" />
      <div>
        <p>Đang tải dữ liệu…</p>
        <span className="loading-line" aria-hidden="true" />
      </div>
    </div>
  )
}
export function EmptyState({
  title,
  description,
  children,
}: {
  title: string
  description: string
  children?: ReactNode
}) {
  return (
    <div className="empty-state">
      <span className="empty-state-icon">
        <Icon name="bag" className="size-7" />
      </span>
      <h2>{title}</h2>
      <p>{description}</p>
      {children && <div className="mt-5">{children}</div>}
    </div>
  )
}
export function Failure({ message, retry }: { message: string; retry?: () => void }) {
  return (
    <div
      role="alert"
      className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-800"
    >
      <p>{message}</p>
      {retry && (
        <button type="button" className="mt-3 underline" onClick={retry}>
          Thử lại
        </button>
      )}
    </div>
  )
}
export function Notice({ children }: { children: ReactNode }) {
  return (
    <p
      role="status"
      className="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-900"
    >
      {children}
    </p>
  )
}
export function Pagination({
  page,
  pageSize,
  total,
  change,
}: {
  page: number
  pageSize: number
  total: number
  change: (page: number) => void
}) {
  const pages = Math.max(1, Math.ceil(total / pageSize))
  return (
    <nav aria-label="Phân trang" className="pagination">
      <span>
        {total
          ? `${page <= pages ? (page - 1) * pageSize + 1 : 0}–${page <= pages ? Math.min(page * pageSize, total) : 0}`
          : '0'}{' '}
        trên {total} kết quả
      </span>
      <div className="flex gap-2">
        <button
          className="button-secondary"
          disabled={page <= 1}
          onClick={() => change(Math.min(page - 1, pages))}
        >
          Trang trước
        </button>
        <span className="pagination-current" aria-live="polite">
          Trang {page}
          {page <= pages ? `/${pages}` : ' (đã thay đổi)'}
        </span>
        <button
          className="button-secondary"
          disabled={page >= pages}
          onClick={() => change(page + 1)}
        >
          Trang sau
        </button>
      </div>
    </nav>
  )
}
export function ListState<T>({
  state,
  children,
}: {
  state: { loading: boolean; error?: string; data?: Page<T>; reload: () => void }
  children: (data: Page<T>) => ReactNode
}) {
  if (state.loading) return <Loading />
  if (state.error) return <Failure message={state.error} retry={state.reload} />
  if (!state.data) return null
  return children(state.data)
}
export function Field({
  label,
  children,
  hint,
}: {
  label: string
  children: ReactNode
  hint?: string
}) {
  const generated = useId()
  const control = Children.only(children) as ReactElement<{
    id?: string
    'aria-describedby'?: string
  }>
  const id = control.props.id ?? generated
  const description =
    [control.props['aria-describedby'], hint ? `${id}-hint` : undefined]
      .filter(Boolean)
      .join(' ') || undefined
  return (
    <div className="grid gap-2 text-sm font-medium text-[#365347]">
      <label htmlFor={id}>{label}</label>
      {cloneElement(control, { id, 'aria-describedby': description })}
      {hint && (
        <span id={`${id}-hint`} className="text-xs font-normal text-stone-500">
          {hint}
        </span>
      )}
    </div>
  )
}
export function Status({ value }: { value: string }) {
  const labels: Record<string, string> = {
    Active: 'Đang hoạt động',
    Disabled: 'Đã khóa',
    Draft: 'Bản nháp',
    Inactive: 'Ngừng bán',
    Admin: 'Quản trị viên',
    Customer: 'Khách hàng',
    PaymentPending: 'Chưa thanh toán',
    Pending: 'Chờ xác nhận',
    Confirmed: 'Đã xác nhận',
    Processing: 'Đang xử lý',
    Shipped: 'Đang giao',
    Delivered: 'Đã giao',
    Paid: 'Đã thanh toán',
    Failed: 'Thất bại',
    Cancelled: 'Đã hủy',
  }
  return (
    <span
      className={`status-badge ${['Active', 'Paid', 'Delivered'].includes(value) ? 'status-positive' : ['Pending', 'PaymentPending', 'Confirmed', 'Processing', 'Shipped'].includes(value) ? 'status-pending' : value === 'Failed' ? 'status-negative' : ''}`}
    >
      {labels[value] ?? value}
    </span>
  )
}

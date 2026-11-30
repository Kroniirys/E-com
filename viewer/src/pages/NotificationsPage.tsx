import { useState } from 'react'
import type { components } from '../api.generated'
import type { Page } from '../api'
import { errorMessage } from '../api'
import { useLoad } from '../hooks'
import { useSession } from '../session'
import { EmptyState, Failure, ListState, Pagination } from '../ui'
import Icon from '../components/Icon'
type Notification = components['schemas']['Notification']
export default function NotificationsPage() {
  const { api } = useSession()
  const [page, setPage] = useState(1)
  const state = useLoad<Page<Notification> & { unread_count: number }>(
    `/api/v1/notifications?page=${page}`,
  )
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  return (
    <main className="page space-y-5">
      <div className="flex flex-wrap justify-between gap-3">
        <div className="notifications-intro">
          <span className="notifications-symbol">
            <Icon name="bell" className="size-6" />
          </span>
          <div>
            <p className="eyebrow">Cập nhật dành cho bạn</p>
            <h1 className="mt-2 text-3xl font-medium">Thông báo</h1>
          </div>
        </div>
        <button className="button-secondary" onClick={state.reload}>
          Làm mới thông báo
        </button>
      </div>
      <p className="text-sm text-stone-500">
        Theo dõi các cập nhật về đơn hàng và thanh toán tại đây. Nhấn làm mới nếu bạn vừa đặt hàng.
      </p>
      {error && <Failure message={error} />}
      <ListState state={state}>
        {(data) => (
          <>
            <p>{state.data?.unread_count ?? 0} thông báo chưa đọc</p>
            {data.items.length === 0 && (
              <EmptyState
                title="Bạn chưa có thông báo"
                description="Các cập nhật sẽ xuất hiện tại đây khi bạn đặt hàng hoặc đơn hàng thay đổi trạng thái."
              >
                <a href="#/" className="button-primary">
                  Khám phá cửa hàng
                </a>
              </EmptyState>
            )}
            {data.items.map((n) => (
              <article className="notification-card space-y-3" data-unread={!n.read_at} key={n.id}>
                <h2 className="text-lg font-semibold">
                  {!n.read_at && <span className="notification-dot" aria-hidden="true" />}
                  {n.title}
                </h2>
                <p className="break-words">{n.body}</p>
                <p className="text-sm text-stone-500">
                  {new Date(n.occurred_at).toLocaleString('vi-VN')}
                </p>
                <div className="flex flex-wrap gap-4">
                  <a className="underline" href={`#/orders/${n.order_id}`}>
                    Xem đơn hàng
                  </a>
                  {!n.read_at && (
                    <button
                      className="underline"
                      disabled={busy}
                      onClick={async () => {
                        setBusy(true)
                        setError('')
                        try {
                          await api.request('POST', `/api/v1/notifications/${n.id}/read`)
                          state.reload()
                        } catch (e) {
                          setError(errorMessage(e))
                        } finally {
                          setBusy(false)
                        }
                      }}
                    >
                      Đánh dấu đã đọc
                    </button>
                  )}
                </div>
              </article>
            ))}
            <Pagination page={page} pageSize={data.page_size} total={data.total} change={setPage} />
          </>
        )}
      </ListState>
    </main>
  )
}

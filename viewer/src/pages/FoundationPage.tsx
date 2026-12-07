import { useEffect, useState } from 'react'
import { getFoundation } from '../client'
import type { Foundation } from '../client'

type State =
  | { status: 'loading' }
  | { status: 'ready'; data: Foundation }
  | { status: 'error'; message: string }

export default function FoundationPage() {
  const [state, setState] = useState<State>({ status: 'loading' })
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    getFoundation(controller.signal).then(
      (data) => {
        if (!controller.signal.aborted) setState({ status: 'ready', data })
      },
      (error: unknown) => {
        if (!controller.signal.aborted)
          setState({
            status: 'error',
            message: error instanceof Error ? error.message : 'Kết nối bị gián đoạn.',
          })
      },
    )
    return () => controller.abort()
  }, [attempt])
  const retry = () => {
    setState({ status: 'loading' })
    setAttempt((value) => value + 1)
  }
  const ready = state.status === 'ready'
  return (
    <div className="min-h-screen bg-[#fffaf0] text-[#241e15]">
      <main className="mx-auto max-w-6xl px-6 pb-12 pt-12 lg:px-10 lg:pt-20">
        <div className="grid gap-10 lg:grid-cols-[1.35fr_1fr] lg:gap-16">
          <section>
            <h1 className="max-w-2xl text-4xl font-medium leading-[1.12] tracking-[-0.045em] sm:text-6xl">
              Trạng thái Daisy
            </h1>
            <p className="mt-6 max-w-lg text-base leading-7 text-[#685c4a]">
              Kiểm tra kết nối API, cơ sở dữ liệu và thông tin cấu hình cửa hàng.
            </p>
          </section>
          <section
            id="status"
            aria-labelledby="status-title"
            className="rounded-3xl border border-[#e8ddc4] bg-white p-7 shadow-[0_12px_36px_-24px_#241e1533]"
          >
            <div className="mb-7 flex items-center justify-between gap-3">
              <h2 id="status-title" className="font-medium">
                Kết nối cửa hàng
              </h2>
              <span
                className={`rounded-full px-3 py-1 text-xs font-medium ${ready ? 'bg-[#fff1c6] text-[#876006]' : state.status === 'error' ? 'bg-red-50 text-red-700' : 'bg-stone-100 text-stone-600'}`}
                role="status"
              >
                {ready ? 'Đã kết nối' : state.status === 'error' ? 'Chưa kết nối' : 'Đang kết nối…'}
              </span>
            </div>
            {state.status === 'loading' && (
              <div
                className="min-h-40 animate-pulse space-y-4"
                aria-label="Đang tải cấu hình cửa hàng"
              >
                <div className="h-5 w-2/3 rounded bg-stone-100" />
                <div className="h-4 rounded bg-stone-100" />
                <div className="h-4 w-3/4 rounded bg-stone-100" />
              </div>
            )}
            {state.status === 'error' && (
              <div role="alert" className="min-h-40">
                <p className="text-lg font-medium">Chưa thể tải cấu hình</p>
                <p className="mt-3 text-sm leading-6 text-[#685c4a]">{state.message}</p>
              </div>
            )}
            {state.status === 'ready' && (
              <dl className="space-y-4 text-sm">
                <div className="flex justify-between gap-4">
                  <dt className="text-[#685c4a]">Tên cửa hàng</dt>
                  <dd className="text-right font-medium" data-testid="store-name">
                    {state.data.store.name}
                  </dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-[#685c4a]">Tiền tệ</dt>
                  <dd>{state.data.store.currency}</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-[#685c4a]">Phí vận chuyển</dt>
                  <dd>
                    {new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(
                      state.data.store.shipping_fee_minor,
                    )}
                  </dd>
                </div>
                <div className="flex justify-between border-t border-[#e8ddc4] pt-4">
                  <dt className="text-[#685c4a]">Cơ sở dữ liệu</dt>
                  <dd className="flex items-center gap-2">
                    <span aria-hidden="true" className="size-1.5 rounded-full bg-[#916506]" /> Đang
                    hoạt động
                  </dd>
                </div>
              </dl>
            )}
            <button
              onClick={retry}
              disabled={state.status === 'loading'}
              className="button-primary mt-7 w-full"
            >
              {state.status === 'loading' ? 'Đang kiểm tra…' : 'Kiểm tra lại kết nối'}
            </button>
          </section>
        </div>
      </main>
    </div>
  )
}

import { useEffect, useId, useState } from 'react'
import type { components } from '../api.generated'
import { errorMessage } from '../api'
import { useSession } from '../session'
import { Failure, Loading } from '../ui'
import { historySegments, metricValue } from '../monitoring'

type Snapshot = components['schemas']['MonitorSnapshot']
type Metric = components['schemas']['MonitorMetric']
const labels: Record<string, string> = {
  api: 'API',
  postgres: 'PostgreSQL',
  redis: 'Redis',
  worker: 'Worker',
  prometheus: 'Prometheus',
  rabbitmq: 'RabbitMQ',
  requests: 'Request mỗi giây',
  latency_mean: 'Phản hồi trung bình',
  latency_p95: 'Phản hồi p95',
  errors: 'Tỷ lệ lỗi 5xx',
  cache_hit: 'Cache hit',
  db_open: 'DB connection đang mở',
  db_busy: 'DB connection đang dùng',
  outbox: 'Outbox đang chờ',
  outbox_age: 'Tuổi outbox lâu nhất',
  heap: 'Go heap · API',
  goroutines: 'Goroutine · API',
  retries: 'Lượt retry · Worker',
  dlq: 'Đã chuyển DLQ · Worker',
  pprof_api: 'pprof · API',
  pprof_worker: 'pprof · Worker',
}
function History({ metric }: { metric: Metric }) {
  const id = useId(),
    lines = historySegments(metric.history)
  return lines.length ? (
    <svg className="monitor-chart" viewBox="0 0 240 80" role="img" aria-labelledby={id}>
      <title id={id}>
        {labels[metric.id] || metric.id} · lịch sử 15 phút; khoảng trống là thiếu mẫu
      </title>
      <path d="M4 72 H236" stroke="#d5decc" />
      {lines.map((points, i) => (
        <polyline
          key={i}
          points={points}
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          vectorEffect="non-scaling-stroke"
        />
      ))}
    </svg>
  ) : (
    <p className="monitor-no-data">Chưa đủ mẫu để vẽ biểu đồ</p>
  )
}
export default function MonitorPage() {
  const { api } = useSession()
  const [snapshot, setSnapshot] = useState<Snapshot>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout> | undefined
    let running = false
    const load = async () => {
      if (running || controller.signal.aborted || document.hidden) return
      running = true
      setBusy(true)
      try {
        const data = await api.request<Snapshot>('GET', '/api/v1/admin/monitor', undefined, {
          signal: controller.signal,
        })
        if (!controller.signal.aborted) {
          setSnapshot(data)
          setError('')
        }
      } catch (e: unknown) {
        if (!controller.signal.aborted) setError(errorMessage(e))
      } finally {
        running = false
        if (!controller.signal.aborted) {
          setBusy(false)
          timer = setTimeout(() => void load(), 15000)
        }
      }
    }
    const visibility = () => {
      clearTimeout(timer)
      if (!document.hidden) void load()
    }
    document.addEventListener('visibilitychange', visibility)
    void load()
    return () => {
      controller.abort()
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', visibility)
    }
  }, [api, attempt])
  return (
    <section className="monitor-page space-y-6" aria-labelledby="monitor-title">
      <div className="monitor-heading">
        <div>
          <p className="eyebrow">Sức khỏe hệ thống</p>
          <h2 id="monitor-title" className="mt-2 text-2xl">
            Monitor dự án
          </h2>
        </div>
        <button
          className="button-secondary"
          disabled={busy}
          onClick={() => setAttempt((n) => n + 1)}
        >
          {busy ? 'Đang cập nhật…' : 'Làm mới'}
        </button>
      </div>
      <p className="text-sm text-stone-600">
        Lịch sử 15 phút · tự cập nhật mỗi 15 giây khi tab đang mở. Request/latency chỉ tính API
        nghiệp vụ, không gồm lượt thăm dò monitor.
      </p>
      {error && (
        <Failure
          message={`${snapshot ? 'Không làm mới được; đang giữ dữ liệu cũ. ' : ''}${error}`}
          retry={() => setAttempt((n) => n + 1)}
        />
      )}
      {!snapshot && !error && <Loading />}
      {snapshot && (
        <>
          <p className="text-sm text-stone-600" role="status">
            {error ? 'Dữ liệu cũ' : 'Lần lấy dữ liệu'}:{' '}
            <time dateTime={snapshot.collected_at}>
              {new Date(snapshot.collected_at).toLocaleString('vi-VN')}
            </time>
          </p>
          {!snapshot.enabled ? (
            <div className="panel">Monitor chưa được bật trong cấu hình WAS.</div>
          ) : (
            <>
              {snapshot.warnings.length > 0 && (
                <div className="panel border-amber-300 bg-amber-50" role="alert">
                  Chưa lấy được đầy đủ metrics. Kiểm tra Prometheus; dấu — là thiếu dữ liệu, không
                  phải giá trị 0.
                </div>
              )}
              <div className="monitor-health-grid">
                {snapshot.services.map((service) => (
                  <article className="panel monitor-health" key={service.id}>
                    <h3 className="font-medium">{labels[service.id] || service.id}</h3>
                    <p className={`monitor-state monitor-state-${service.status}`}>
                      {service.status === 'up'
                        ? 'Hoạt động'
                        : service.status === 'down'
                          ? 'Chưa sẵn sàng'
                          : 'Chưa xác định'}
                    </p>
                    {service.source === 'worker_metric' && (
                      <p className="text-xs text-stone-500">Quan sát qua kết nối của Worker</p>
                    )}
                  </article>
                ))}
              </div>
              <div className="monitor-metric-grid">
                {snapshot.metrics
                  .filter((metric) => metric.id !== 'broker')
                  .map((metric) => (
                    <article className="panel monitor-metric" key={metric.id}>
                      <h3 className="text-sm text-stone-600">{labels[metric.id] || metric.id}</h3>
                      <p className="monitor-value">{metricValue(metric)}</p>
                      <History metric={metric} />
                      <p className="text-xs text-stone-500">
                        {metric.status === 'unavailable'
                          ? 'Không lấy được dữ liệu'
                          : metric.status === 'no_data'
                            ? 'Chưa có mẫu phù hợp'
                            : ['retries', 'dlq'].includes(metric.id)
                              ? 'Bộ đếm từ lần Worker khởi động, không phải số message trong queue'
                              : 'Cửa sổ gần nhất: 15 phút'}
                      </p>
                    </article>
                  ))}
              </div>
              <details className="panel space-y-4">
                <summary className="cursor-pointer text-lg font-medium">
                  Chẩn đoán Go (tùy chọn)
                </summary>
                <div className="flex flex-wrap gap-3">
                  {snapshot.tools.map((tool) => (
                    <a
                      key={tool.id}
                      className="button-secondary"
                      href={tool.url}
                      target="_blank"
                      rel="noreferrer"
                    >
                      {labels[tool.id] || tool.id} ↗
                    </a>
                  ))}
                </div>
                <p className="text-sm text-stone-600">
                  pprof chỉ có khi bật profiling.enabled; cổng debug chỉ truy cập local, không đi
                  qua Viewer.
                </p>
                <p className="text-sm text-stone-600">
                  Dùng go tool pprof với URL /debug/pprof/heap hoặc /debug/pprof/profile?seconds=10
                  để phân tích bộ nhớ và CPU. Dữ liệu profile có thể chứa thông tin chẩn đoán nội
                  bộ.
                </p>
              </details>
            </>
          )}
        </>
      )}
    </section>
  )
}

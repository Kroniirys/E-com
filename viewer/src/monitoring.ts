import type { components } from './api.generated'
type Metric = components['schemas']['MonitorMetric']

export function metricValue(metric: Pick<Metric, 'value' | 'unit'>): string {
  const n = metric.value
  if (n === null || !Number.isFinite(n)) return '—'
  if (metric.unit === 'bytes')
    return `${(n / 1024 / 1024).toLocaleString('vi-VN', { maximumFractionDigits: 1 })} MiB`
  if (metric.unit === 'seconds')
    return n < 1
      ? `${(n * 1000).toLocaleString('vi-VN', { maximumFractionDigits: 1 })} ms`
      : `${n.toLocaleString('vi-VN', { maximumFractionDigits: 2 })} s`
  return `${n.toLocaleString('vi-VN', { maximumFractionDigits: 2 })}${metric.unit === 'percent' ? '%' : metric.unit === 'req/s' ? ' req/s' : ''}`
}
export function historySegments(history: Metric['history']): string[] {
  const valid = history.filter((p) => p.value !== null && Number.isFinite(p.value))
  if (valid.length < 2) return []
  const low = Math.min(0, ...valid.map((p) => p.value ?? 0))
  const high = Math.max(low + 1, ...valid.map((p) => p.value ?? 0))
  const start = history[0].timestamp,
    end = history[history.length - 1].timestamp
  const segments: string[] = []
  let line: string[] = [],
    previous: number | undefined
  for (const point of history) {
    if (point.value === null || !Number.isFinite(point.value)) {
      if (line.length > 1) segments.push(line.join(' '))
      line = []
      previous = undefined
      continue
    }
    if (previous !== undefined && point.timestamp - previous > 22) {
      if (line.length > 1) segments.push(line.join(' '))
      line = []
    }
    line.push(
      `${4 + ((point.timestamp - start) / Math.max(1, end - start)) * 232},${70 - ((point.value - low) / (high - low)) * 60}`,
    )
    previous = point.timestamp
  }
  if (line.length > 1) segments.push(line.join(' '))
  return segments
}

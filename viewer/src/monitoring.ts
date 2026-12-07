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
export function historyRange(history: Metric['history']) {
  const values = history.flatMap(({ value }) =>
    value !== null && Number.isFinite(value) ? [value] : [],
  )
  const low = Math.min(0, ...values)
  const high = Math.max(0, ...values)
  return { low, high: high === low ? low + 1 : high }
}

export function historySegments(
  history: Metric['history'],
  { low, high } = historyRange(history),
): string[] {
  if (history.length < 2) return []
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

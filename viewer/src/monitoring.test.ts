import { expect, it } from 'vitest'
import { historySegments, metricValue } from './monitoring'

it('distinguishes real zero from missing/nonfinite measurements', () => {
  expect(metricValue({ value: 0, unit: 'percent' })).toBe('0%')
  expect(metricValue({ value: null, unit: 'req/s' })).toBe('—')
  expect(metricValue({ value: Number.NaN, unit: 'seconds' })).toBe('—')
  expect(metricValue({ value: 1048576, unit: 'bytes' })).toBe('1 MiB')
})
it('does not draw continuous lines through missing history', () => {
  expect(
    historySegments([
      { timestamp: 0, value: 0 },
      { timestamp: 15, value: 2 },
      { timestamp: 30, value: null },
      { timestamp: 45, value: 1 },
      { timestamp: 60, value: 2 },
    ]),
  ).toHaveLength(2)
  expect(
    historySegments([
      { timestamp: 0, value: 0 },
      { timestamp: 60, value: 2 },
    ]),
  ).toHaveLength(0)
})

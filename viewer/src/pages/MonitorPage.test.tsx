import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import type { components } from '../api.generated'
import MonitorPage from './MonitorPage'

const { request, api } = vi.hoisted(() => {
  const request = vi.fn()
  return { request, api: { request } }
})
vi.mock('../session', () => ({ useSession: () => ({ api }) }))
const data: components['schemas']['MonitorSnapshot'] = {
  enabled: true,
  collected_at: '2026-12-01T00:00:00Z',
  range_seconds: 900,
  refresh_seconds: 15,
  services: [{ id: 'postgres', status: 'unknown', source: 'direct' }],
  metrics: [{ id: 'requests', unit: 'req/s', value: null, status: 'unavailable', history: [] }],
  tools: [],
  warnings: ['metrics_unavailable'],
}
beforeEach(() => {
  request.mockReset()
  Object.defineProperty(document, 'hidden', { configurable: true, value: false })
})
it('shows missing measurements and retains explicitly stale data after refresh failure', async () => {
  // Keep the mocked API reference stable, as SessionProvider does in the application.
  request.mockResolvedValueOnce(data).mockRejectedValueOnce(new Error('offline'))
  render(<MonitorPage />)
  await screen.findByText('Chưa xác định')
  expect(screen.getByText('—')).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: 'Làm mới' }))
  await waitFor(() =>
    expect(screen.getByText(/Không làm mới được; đang giữ dữ liệu cũ/)).toBeVisible(),
  )
  expect(api.request).toHaveBeenCalledTimes(2)
})

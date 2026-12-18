const extras = ['room', 'min_price', 'max_price', 'rating', 'available', 'sale', 'shelf'] as const
type Extra = (typeof extras)[number]
export type CatalogFilters = Partial<Record<Extra, string>> & {
  query: string
  category: string
  sort: string
  page: number
}
export function readCatalogFilters(route: string): CatalogFilters {
  const p = new URLSearchParams(route.split('?')[1] ?? '')
  const page = Number(p.get('page') || 1)
  const sort = p.get('sort') || 'created_at'
  const category = p.get('category_id') || ''
  const options: Partial<Record<Extra, string>> = {}
  for (const key of extras) {
    const raw = p.get(key)
    if (!raw) continue
    if (key === 'room') {
      if (['living', 'bedroom', 'kitchen', 'office'].includes(raw)) options.room = raw
      continue
    }
    if (
      key === 'shelf'
        ? ['saved', 'recent'].includes(raw)
        : key === 'rating'
          ? /^[1-5]$/.test(raw)
          : key === 'sale' || key === 'available'
            ? raw === 'true'
            : /^[0-9]{1,13}$/.test(raw) && Number(raw) <= 9000000000000
    )
      options[key] = raw
  }
  return {
    ...options,
    query: [...(p.get('q') || '').trim()].slice(0, 200).join(''),
    category: /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(category)
      ? category
      : '',
    sort: ['created_at', 'name', 'price_asc', 'price_desc', 'trending', 'best_seller'].includes(
      sort,
    )
      ? sort
      : 'created_at',
    page: Number.isInteger(page) && page > 0 && page <= 100000 ? page : 1,
  }
}
export function catalogHref(filters: CatalogFilters): string {
  const p = new URLSearchParams()
  for (const key of extras) if (filters[key]) p.set(key, filters[key])
  if (filters.query) p.set('q', filters.query)
  if (filters.category) p.set('category_id', filters.category)
  if (filters.sort !== 'created_at') p.set('sort', filters.sort)
  if (filters.page > 1) p.set('page', String(filters.page))
  return '#/' + (p.size ? '?' + p : '')
}
export function catalogReturnHref(route: string): string {
  const from = new URLSearchParams(route.split('?')[1] ?? '').get('from')
  return from === '/' || from?.startsWith('/?') ? catalogHref(readCatalogFilters(from)) : '#/'
}
export function authReturnRoute(route: string, admin: boolean): string | undefined {
  const next = new URLSearchParams(route.split('?')[1] ?? '').get('next')
  if (!next) return undefined
  const path = next.split('?')[0]
  if (
    ['/', '/cart', '/orders', '/account', '/notifications'].includes(path) ||
    /^\/products\/[0-9a-f-]{36}$/i.test(path) ||
    /^\/orders\/[0-9a-f-]{36}$/i.test(path) ||
    (admin &&
      /^\/admin\/(products|categories|inventory|users|orders|coupons|reviews|dashboard|monitor)(\/[0-9a-f-]{36})?$/i.test(
        path,
      ))
  )
    return next
  return undefined
}

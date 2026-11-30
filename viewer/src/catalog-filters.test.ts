import { describe, expect, it } from 'vitest'
import {
  authReturnRoute,
  catalogHref,
  catalogReturnHref,
  readCatalogFilters,
} from './catalog-filters'

describe('catalog navigation', () => {
  it('preserves search, category, ordering and page through a shareable URL', () => {
    const filters = {
      query: 'Đèn & gỗ',
      category: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee',
      sort: 'price_asc',
      page: 3,
    }
    const href = catalogHref(filters)
    expect(readCatalogFilters(href.slice(1))).toEqual(filters)
    expect(catalogReturnHref('/products/id?from=' + encodeURIComponent(href.slice(1)))).toBe(href)
  })
  it('normalizes invalid paging and sort values without passing them to the API', () => {
    expect(readCatalogFilters('/?page=-3&sort=unknown&category_id=bad')).toEqual({
      query: '',
      category: '',
      sort: 'created_at',
      page: 1,
    })
    expect(readCatalogFilters('/?page=Infinity').page).toBe(1)
    expect(catalogHref(readCatalogFilters('/'))).toBe('#/')
  })
  it('never creates a return link to an external or unrelated route', () => {
    for (const from of ['https://example.test', '//example.test', '/admin/users'])
      expect(catalogReturnHref('/products/id?from=' + encodeURIComponent(from))).toBe('#/')
  })
  it('keeps sign-in destinations inside the app and respects the resulting role', () => {
    expect(authReturnRoute('/login?next=%2Fcart', false)).toBe('/cart')
    expect(authReturnRoute('/login?next=%2Fadmin%2Fproducts', false)).toBeUndefined()
    expect(authReturnRoute('/login?next=%2Fadmin%2Fproducts', true)).toBe('/admin/products')
    expect(authReturnRoute('/login?next=https%3A%2F%2Fexample.test', true)).toBeUndefined()
  })
})

export function productIDs(key: string): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(key) ?? '[]')
    if (Array.isArray(stored))
      return stored
        .filter((id): id is string => typeof id === 'string' && /^[a-f0-9-]{36}$/i.test(id))
        .slice(0, 100)
  } catch {
    /* Storage may be disabled. */
  }
  return []
}
export function remember(key: string, items: string[]) {
  try {
    localStorage.setItem(key, JSON.stringify(items))
  } catch {
    /* Browsing still works without storage. */
  }
}

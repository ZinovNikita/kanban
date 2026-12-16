export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
	if (options.body instanceof FormData)
		headers.delete('Content-Type')
	else if (options.body && !headers.has('Content-Type'))
		headers.set('Content-Type', 'application/json')

  const res = await fetch(`/api${path}`, {
    ...options,
    credentials: 'include',
    headers,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `Ошибка ${res.status}`)
  }
  if (res.status === 204) {
    return undefined as T
  }
  return res.json() as Promise<T>
}

// Базовый клиент для запросов к бэкенду.
// Все пути указываются без префикса /api — он добавляется здесь.

export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(`/api${path}`, {
    credentials: 'include', // отправляет куки сессии с каждым запросом
    headers: {
      'Content-Type': 'application/json',
    },
    ...options,
  })

  if (!res.ok) {
    // бэкенд возвращает ошибки в формате { "error": "..." }
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `Ошибка ${res.status}`)
  }

  // 204 No Content — тела нет, вернуть нечего
  if (res.status === 204) {
    return undefined as T
  }

  return res.json() as Promise<T>
}

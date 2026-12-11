const handlers = new Map<string, Set<WsHandler>>()

export const wsBus = {
  on(type: string, fn: WsHandler) {
    if (!handlers.has(type)) handlers.set(type, new Set())
    handlers.get(type)!.add(fn)
    return () => handlers.get(type)?.delete(fn)
  },
  emit<T>(type: string, payload: T) {
    handlers.get(type)?.forEach(fn => fn(payload))
  },
}

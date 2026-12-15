const handlers = new Map<string, Set<WsHandler>>()

let ws: WebSocket | null = null
let retry = 0
let reconnectTimer: ReturnType<typeof setTimeout> | null = null

export function onWs(type: string, fn: WsHandler): () => void {
	if (!handlers.has(type)) handlers.set(type, new Set())
	handlers.get(type)!.add(fn)
	// отписка — вызови в onUnmounted
	return () => handlers.get(type)!.delete(fn)
}

export function startWs() {
	if (ws || reconnectTimer) return
	connect()
}

export function stopWs() {
	if (reconnectTimer) clearTimeout(reconnectTimer)
	reconnectTimer = null
	if (ws) {
		ws.onclose = null // чтобы не зациклилось при осознанном закрытии
		ws.close()
		ws = null
	}
}

function connect() {
	const proto = location.protocol === 'https:' ? 'wss' : 'ws'
	ws = new WebSocket(`${proto}://${location.host}/ws`)

	ws.onopen = () => {
		console.log('[WS] connected')
		retry = 0
	}

	ws.onmessage = (e) => {
		let msg: { type?: string; payload?: any }
		try {
			msg = JSON.parse(e.data)
		} catch {
			console.warn('[WS] некорректный JSON:', e.data)
			return
		}
		if (!msg.type || msg.type === 'ping') return
		handlers.get(msg.type)?.forEach((fn) => fn(msg.payload))
	}

	ws.onclose = (e) => {
		console.log('[WS] closed', e.code)
		ws = null
		if (reconnectTimer) return // уже запланировано
		const delay = Math.min(1000 * 2 ** retry, 15000)
		retry++
		reconnectTimer = setTimeout(() => {
			reconnectTimer = null
			connect()
		}, delay)
	}

	ws.onerror = () => ws?.close()
}

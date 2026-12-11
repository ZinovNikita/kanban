import { wsBus } from '../src/api/wsBus'

export function initServiceWorker() {
	if (!('serviceWorker' in navigator)) return

	window.addEventListener('load', () => {
		navigator.serviceWorker
			.register('/sw.js', { scope: '/' })
			.then((reg) => console.log('[SW] registered, scope:', reg.scope))
			.catch((err) => console.error('[SW] registration failed:', err))

		// мост: события из SW → шина для компонентов
		navigator.serviceWorker.addEventListener('message', (event) => {
			const { type, payload } = event.data ?? {}
			wsBus.emit(type, payload)
		})
	})
}

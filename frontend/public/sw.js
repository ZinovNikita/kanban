let ws = null
let retry = 0

function connect() {
  if (ws) return

  const proto = self.location.protocol === 'https:' ? 'wss' : 'ws'
  ws = new WebSocket(`${proto}://${self.location.host}/ws`)

  ws.onopen = () => {
    retry = 0
    // пингуем каждые 20 секунд — без трафика браузер может усыпить SW и убить сокет
    ws.pingTimer = setInterval(() => {
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: 'ping' }))
    }, 20_000)
  }

  ws.onmessage = (event) => {
    let msg
    try { msg = JSON.parse(event.data) } catch { return }

    // 1. Разослать всем открытым окнам — для тостов в активной вкладке
    self.clients.matchAll({ includeUncontrolled: true }).then(clients => {
      for (const client of clients) client.postMessage(msg)
    })

    // 2. Если активных видимых окон нет — системное уведомление
    self.clients.matchAll({ type: 'window', visible: true }).then(visible => {
      if (visible.length > 0) return
      if (msg.type === 'comment_created') {
        self.registration.showNotification('Новый комментарий', {
          body: `${msg.payload.author}: ${msg.payload.taskTitle}`,
          tag: 'comment-' + msg.payload.taskId, // дедуп: не сыпать пачкой
          icon: '/favicon.ico',
        })
      }
    })
  }
  ws.onerror = (e) => {
    console.error('onerror',e)
  }
  ws.onclose = (e) => {
    console.error('onclose',e)
  }

  ws.onclose = () => {
    clearInterval(ws.pingTimer)
    ws = null
    const delay = Math.min(1000 * 2 ** retry, 30_000)
    retry++
    setTimeout(connect, delay)
  }
}

connect()

// страницы могут просить статус и отправлять что-то на сервер
self.addEventListener('message', (event) => {
  if (event.data === 'status') {
    event.source.postMessage({ type: 'ws_status', payload: !!ws && ws.readyState === WebSocket.OPEN })
  }
  if (ws && ws.readyState === WebSocket.OPEN && event.data?.type) {
    ws.send(JSON.stringify(event.data))
  }
})
self.addEventListener("error", (e) => {
  console.error('self.onerror', e)
})
self.addEventListener("close", (e) => {
  console.error('self.onclose', e)
})

import type { ProgressMsg } from './types'

/** Verbindet sich mit /api/progress und meldet jede Nachricht; bei Abbruch nach 1 s erneut. Liefert die Abmeldung. */
export function connectProgress(onMsg: (m: ProgressMsg) => void): () => void {
  let ws: WebSocket | null = null
  let timer: ReturnType<typeof setTimeout> | undefined
  let stopped = false

  const open = () => {
    const scheme = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${scheme}://${location.host}/api/progress`)
    ws.onmessage = (e) => onMsg(JSON.parse(e.data as string) as ProgressMsg)
    ws.onclose = () => {
      if (!stopped) timer = setTimeout(open, 1000)
    }
  }
  open()
  return () => {
    stopped = true
    clearTimeout(timer)
    ws?.close()
  }
}

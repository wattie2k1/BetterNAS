// Der Kiosk-Browser (cog 0.18 mit WPE WebKit 2.48) meldet mousedown und mouseup, löst aber nie click aus.
// Bleibt der echte click aus, wird er hier nachgereicht; in anderen Browsern passiert nichts.
export function installClickFallback(doc: Document): () => void {
  let pressed: Element | null = null
  let clicked = false

  const down = (e: MouseEvent) => {
    pressed = e.button === 0 ? (e.target as Element) : null
  }
  const up = (e: MouseEvent) => {
    const target = pressed
    pressed = null
    if (e.button !== 0 || !target || target !== e.target || target.closest(':disabled')) return
    clicked = false
    setTimeout(() => {
      if (!clicked) target.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, composed: true }))
    }, 0)
  }
  const click = () => {
    clicked = true
  }

  doc.addEventListener('mousedown', down, true)
  doc.addEventListener('mouseup', up, true)
  doc.addEventListener('click', click, true)
  return () => {
    doc.removeEventListener('mousedown', down, true)
    doc.removeEventListener('mouseup', up, true)
    doc.removeEventListener('click', click, true)
  }
}

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { installClickFallback } from '../installer/clickFallback'

// cog/WPE im Kiosk liefert mousedown und mouseup, aber nie click.
const fire = (el: Element, type: string, button = 0) => el.dispatchEvent(new MouseEvent(type, { bubbles: true, button }))

describe('Klick-Ersatz für den Kiosk-Browser', () => {
  let remove: () => void
  let clicks: number
  let button: HTMLButtonElement
  let label: HTMLSpanElement

  beforeEach(() => {
    vi.useFakeTimers()
    document.body.innerHTML = '<button><span>Weiter</span></button><p>daneben</p>'
    button = document.querySelector('button')!
    label = document.querySelector('span')!
    clicks = 0
    button.addEventListener('click', () => clicks++)
    remove = installClickFallback(document)
  })
  afterEach(() => {
    remove()
    vi.useRealTimers()
  })

  it('erzeugt den fehlenden click', () => {
    fire(label, 'mousedown')
    fire(label, 'mouseup')
    vi.runAllTimers()
    expect(clicks).toBe(1)
  })

  it('verdoppelt einen echten click nicht', () => {
    fire(label, 'mousedown')
    fire(label, 'mouseup')
    fire(label, 'click')
    vi.runAllTimers()
    expect(clicks).toBe(1)
  })

  it('klickt nicht, wenn woanders losgelassen wird', () => {
    fire(label, 'mousedown')
    fire(document.querySelector('p')!, 'mouseup')
    vi.runAllTimers()
    expect(clicks).toBe(0)
  })

  it('nur die linke Taste zählt', () => {
    fire(label, 'mousedown', 2)
    fire(label, 'mouseup', 2)
    vi.runAllTimers()
    expect(clicks).toBe(0)
  })

  it('gesperrte Knöpfe bleiben gesperrt', () => {
    button.disabled = true
    fire(label, 'mousedown')
    fire(label, 'mouseup')
    vi.runAllTimers()
    expect(clicks).toBe(0)
  })
})

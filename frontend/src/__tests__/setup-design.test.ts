import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

// jsdom rechnet die PrimeVue-Styles nicht mit, deshalb werden die Regeln im Quelltext geprüft.
const read = (p: string) => readFileSync(resolve(__dirname, '..', p), 'utf8')

describe('Design des Einrichtungsassistenten', () => {
  it('lässt die Schrittinhalte durchsichtig, damit Hintergrund und Glas-Karten wirken', () => {
    expect(read('style.css')).toMatch(/html \.p-steppanels,\s*html \.p-steppanel \{[^}]*background: transparent;/)
  })

  it('gibt den Schrittnummern eine Glas-Fläche statt der deckenden Theme-Farbe', () => {
    expect(read('style.css')).toMatch(/html \.p-step-number \{[^}]*background: var\(--bn-glass\);/)
  })

  it('setzt den Weiter-Knopf nach rechts, auch wenn es kein Zurück gibt', () => {
    expect(read('views/SetupView.vue')).toMatch(/\.nav > :last-child \{[^}]*margin-left: auto;/)
  })
})

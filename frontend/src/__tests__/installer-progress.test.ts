import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PrimeVue from 'primevue/config'
import * as api from '@/installer/api'
import { useInstaller } from '@/installer/store'
import InstallerApp from '@/installer/InstallerApp.vue'
import ProgressView from '@/installer/ProgressView.vue'
import CodeGate from '@/installer/CodeGate.vue'
import { connectProgress } from '@/installer/progress'

vi.mock('@/installer/api')

class FakeWS {
  static all: FakeWS[] = []
  onmessage: ((e: { data: string }) => void) | null = null
  onclose: (() => void) | null = null
  closed = false
  constructor(public url: string) {
    FakeWS.all.push(this)
  }
  close() {
    this.closed = true
  }
  push(m: object) {
    this.onmessage?.({ data: JSON.stringify(m) })
  }
}

const global = { plugins: [PrimeVue] }
const state = {
  version: '1', targets: [], interfaces: ['enp1s0'], languages: ['de', 'en'], keymaps: ['de'],
  defaults: { language: 'de', hostname: 'nas', net: { interface: '', dhcp: true } }, minRootSizeGiB: 16,
}

beforeEach(() => {
  FakeWS.all = []
  sessionStorage.clear()
  vi.clearAllMocks()
  vi.stubGlobal('WebSocket', FakeWS)
  vi.mocked(api.getState).mockResolvedValue(state as never)
  vi.mocked(api.access).mockResolvedValue({ required: false, unlocked: true })
  setActivePinia(createPinia())
})
afterEach(() => vi.unstubAllGlobals())

describe('ProgressView', () => {
  it('zeigt Fortschrittsbalken mit Prozent aus der Nachricht', () => {
    const w = mount(ProgressView, { props: { msg: { state: 'running', step: 'Formatieren', percent: 40 } }, global })
    expect(w.find('[role=progressbar] > div').attributes('style')).toContain('width: 40%')
    expect(w.find('[data-test=step]').text()).toContain('Formatieren')
  })

  it('Balken nutzt keine CSS-Animation', () => {
    const w = mount(ProgressView, { props: { msg: { state: 'running', step: 'x', percent: 10 } }, global })
    expect(w.html()).not.toMatch(/transition|animation/)
  })

  it('Fehler zeigt Text und Zurück-Knopf', async () => {
    const w = mount(ProgressView, { props: { msg: { state: 'failed', step: 'x', percent: 10, error: 'mkfs fehlgeschlagen' } }, global })
    expect(w.find('[data-test=error]').text()).toBe('mkfs fehlgeschlagen')
    await w.find('[data-test=back]').trigger('click')
    expect(w.emitted('back')).toHaveLength(1)
  })

  it('Fertig bietet Neustart an', async () => {
    const s = useInstaller()
    s.answers.hostname = 'meinnas'
    const w = mount(ProgressView, { props: { msg: { state: 'done', step: 'x', percent: 100 } }, global })
    expect(w.text()).toContain('meinnas.local')
    await w.find('[data-test=reboot]').trigger('click')
    expect(api.reboot).toHaveBeenCalled()
  })
})

describe('CodeGate', () => {
  it("'wrong' zeigt Fehlermeldung, 'locked' den Sperrhinweis", async () => {
    const w = mount(CodeGate, { global })
    vi.mocked(api.unlock).mockResolvedValueOnce('wrong')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test=code-error]').text()).toContain('falsch')
    vi.mocked(api.unlock).mockResolvedValueOnce('locked')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.find('[data-test=code-error]').text()).toContain('Zu viele')
  })

  it("'ok' meldet unlocked", async () => {
    const w = mount(CodeGate, { global })
    vi.mocked(api.unlock).mockResolvedValue('ok')
    await w.find('form').trigger('submit')
    await flushPromises()
    expect(w.emitted('unlocked')).toHaveLength(1)
  })

  it('abgeschalteter Netzzugriff zeigt nur den Hinweis', () => {
    const w = mount(CodeGate, { props: { disabled: true }, global })
    expect(w.find('[data-test=disabled]').exists()).toBe(true)
    expect(w.find('form').exists()).toBe(false)
  })
})

describe('InstallerApp', () => {
  it('zeigt bei state=running direkt den Fortschritt ohne Assistent', async () => {
    const app = mount(InstallerApp, { global })
    await flushPromises()
    expect(app.find('form').exists()).toBe(true)
    FakeWS.all[0].push({ state: 'running', step: 'Kopieren', percent: 55 })
    await flushPromises()
    expect(app.find('[data-test=progress]').exists()).toBe(true)
    expect(app.find('form').exists()).toBe(false)
  })

  it('verbindet sich nach dem Neuladen und zeigt den laufenden Stand sofort', async () => {
    const app = mount(InstallerApp, { global })
    await flushPromises()
    FakeWS.all[0].push({ state: 'running', step: 'Kopieren', percent: 55 })
    await flushPromises()
    expect(app.find('[data-test=step]').text()).toContain('55')
  })

  it('Fehler: Zurück zeigt wieder den Assistenten', async () => {
    const app = mount(InstallerApp, { global })
    await flushPromises()
    FakeWS.all[0].push({ state: 'failed', step: 'x', percent: 5, error: 'kaputt' })
    await flushPromises()
    await app.find('[data-test=back]').trigger('click')
    expect(app.find('form').exists()).toBe(true)
  })

  it('zeigt die Codeeingabe, solange ein Code nötig ist, und lädt danach den Zustand', async () => {
    vi.mocked(api.access).mockResolvedValue({ required: true, unlocked: false })
    const app = mount(InstallerApp, { global })
    await flushPromises()
    expect(app.find('[data-test=code-gate]').exists()).toBe(true)
    expect(api.getState).not.toHaveBeenCalled()
    vi.mocked(api.unlock).mockResolvedValue('ok')
    await app.find('[data-test=code-gate] form').trigger('submit')
    await flushPromises()
    expect(api.getState).toHaveBeenCalled()
    expect(app.find('form').exists()).toBe(true)
  })

  it('abgeschalteter Netzzugriff: nur Hinweis', async () => {
    vi.mocked(api.access).mockResolvedValue({ required: true, unlocked: false, disabled: true })
    const app = mount(InstallerApp, { global })
    await flushPromises()
    expect(app.find('[data-test=disabled]').exists()).toBe(true)
  })
})

describe('connectProgress', () => {
  it('verbindet nach Abbruch nach 1 s erneut und meldet sich ab', () => {
    vi.useFakeTimers()
    const got: unknown[] = []
    const stop = connectProgress((m) => got.push(m))
    FakeWS.all[0].push({ state: 'idle', step: '', percent: 0 })
    FakeWS.all[0].onclose?.()
    vi.advanceTimersByTime(1000)
    expect(FakeWS.all).toHaveLength(2)
    stop()
    FakeWS.all[1].onclose?.()
    vi.advanceTimersByTime(5000)
    expect(FakeWS.all).toHaveLength(2)
    expect(got).toHaveLength(1)
    vi.useRealTimers()
  })
})

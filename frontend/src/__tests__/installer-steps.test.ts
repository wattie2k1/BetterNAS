import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PrimeVue from 'primevue/config'
import * as api from '@/installer/api'
import { useInstaller } from '@/installer/store'
import InstallerApp from '@/installer/InstallerApp.vue'
import Disk from '@/installer/steps/Disk.vue'
import Keymap from '@/installer/steps/Keymap.vue'
import ChoiceList from '@/installer/ChoiceList.vue'

vi.mock('@/installer/api')

const base = {
  version: '1', interfaces: ['enp1s0'], languages: ['de', 'en'], keymaps: ['de', 'de-nodeadkeys', 'us'],
  defaults: { language: 'de', keymap: 'de', hostname: 'betternas', net: { interface: '', dhcp: true } }, minRootSizeGiB: 16,
}
const disk = { device: '/dev/vda', model: 'QEMU', sizeBytes: 64 * 2 ** 30, rotational: false, hasData: true }

async function setup(targets = [disk]) {
  sessionStorage.clear()
  vi.clearAllMocks()
  vi.mocked(api.getState).mockResolvedValue({ ...base, targets } as never)
  vi.mocked(api.validate).mockResolvedValue([])
  vi.mocked(api.access).mockResolvedValue({ required: false, unlocked: true })
  vi.stubGlobal('WebSocket', class { onmessage = null; onclose = null; close() {} })
  vi.mocked(api.setKeymap).mockResolvedValue(undefined)
  setActivePinia(createPinia())
  const store = useInstaller()
  await store.load()
  return store
}
const global = { plugins: [PrimeVue] }

describe('ChoiceList', () => {
  const options = [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }, { value: 'c', label: 'C' }]
  it('wechselt die Auswahl mit den Pfeiltasten und springt am Ende herum', async () => {
    const w = mount(ChoiceList, { props: { options, modelValue: 'a' } })
    await w.trigger('keydown', { key: 'ArrowDown' })
    expect(w.emitted('update:modelValue')![0]).toEqual(['b'])
    await w.setProps({ modelValue: 'c' })
    await w.trigger('keydown', { key: 'ArrowDown' })
    expect(w.emitted('update:modelValue')![1]).toEqual(['a'])
    await w.trigger('keydown', { key: 'ArrowUp' })
    expect(w.emitted('update:modelValue')![2]).toEqual(['b'])
  })
  it('wählt per Klick', async () => {
    const w = mount(ChoiceList, { props: { options, modelValue: 'a' } })
    await w.findAll('[role=option]')[2].trigger('click')
    expect(w.emitted('update:modelValue')![0]).toEqual(['c'])
  })
})

describe('Schritte', () => {
  it('Keymap: Wechsel ruft setKeymap am Server', async () => {
    await setup()
    const w = mount(Keymap, { global })
    await w.findAll('[role=option]')[2].trigger('click')
    expect(api.setKeymap).toHaveBeenCalledWith('us')
  })

  it('Disk ohne Datenträger zeigt den Hinweis; die App erlaubt kein Weiter', async () => {
    const s = await setup([])
    s.step = 3
    const w = mount(Disk, { global })
    expect(w.find('[data-test=disk-none]').text()).toContain('Kein geeigneter Datenträger')
    const app = mount(InstallerApp, { global })
    await flushPromises()
    s.step = 3
    await flushPromises()
    expect(app.find('button[type=submit]').attributes('disabled')).toBeDefined()
  })

  it('Zusammenfassung warnt vor dem Löschen und installiert mit confirmWipe', async () => {
    const s = await setup()
    vi.mocked(api.install).mockResolvedValue(undefined)
    Object.assign(s.answers, { targetDevice: '/dev/vda', adminUser: 'andre', hostname: 'nas' })
    s.step = 8
    const app = mount(InstallerApp, { global })
    await flushPromises()
    expect(app.find('[data-test=wipe-warning]').text()).toContain('Alle Daten')
    await app.find('form').trigger('submit')
    await flushPromises()
    expect(api.install).toHaveBeenCalledWith(expect.objectContaining({ confirmWipe: '/dev/vda' }))
  })

  it('Esc geht einen Schritt zurück', async () => {
    const s = await setup()
    s.step = 2
    const app = mount(InstallerApp, { global })
    await flushPromises()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(s.step).toBe(1)
    app.unmount()
  })
})

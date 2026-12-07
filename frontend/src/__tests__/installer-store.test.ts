import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import * as api from '@/installer/api'
import { useInstaller } from '@/installer/store'

vi.mock('@/installer/api')

const state = {
  version: '1',
  targets: [{ device: '/dev/vda', model: 'QEMU', sizeBytes: 64 << 30, rotational: false, hasData: true }],
  interfaces: ['enp1s0'],
  languages: ['de', 'en'],
  keymaps: ['de', 'us'],
  defaults: { language: 'de', keymap: 'de', timezone: 'Europe/Berlin', rootSizeGiB: 32, createAppdata: true, hostname: 'betternas', net: { interface: '', dhcp: true } },
  minRootSizeGiB: 16,
}

async function fresh() {
  setActivePinia(createPinia())
  const s = useInstaller()
  await s.load()
  return s
}

beforeEach(() => {
  sessionStorage.clear()
  vi.clearAllMocks()
  vi.mocked(api.getState).mockResolvedValue(state)
  vi.mocked(api.validate).mockResolvedValue([])
  vi.mocked(api.setKeymap).mockResolvedValue(undefined)
  vi.mocked(api.saveDraft).mockResolvedValue(undefined)
  vi.mocked(api.install).mockResolvedValue(undefined)
})

describe('Installer-Store', () => {
  it('blockiert bei Validierungsfehlern und zeigt sie', async () => {
    const s = await fresh()
    vi.mocked(api.validate).mockResolvedValue([{ field: 'language', message: 'Unbekannte Sprache' }])
    await s.next()
    expect(s.step).toBe(0)
    expect(s.errors).toEqual([{ field: 'language', message: 'Unbekannte Sprache' }])
  })

  it('geht bei leerer Fehlerliste weiter und fragt den Schritt beim Server', async () => {
    const s = await fresh()
    await s.next()
    expect(s.step).toBe(1)
    expect(api.validate).toHaveBeenCalledWith('language', expect.objectContaining({ language: 'de' }))
  })

  it('back() ändert Antworten nicht', async () => {
    const s = await fresh()
    await s.next()
    s.answers.timezone = 'Europe/Wien'
    s.back()
    expect(s.step).toBe(0)
    expect(s.answers.timezone).toBe('Europe/Wien')
  })

  it('Datenträgerschritt verlangt eine Auswahl und fragt den Server nicht', async () => {
    const s = await fresh()
    s.step = 3
    await s.next()
    expect(s.step).toBe(3)
    expect(s.errors[0].field).toBe('targetDevice')
    s.answers.targetDevice = '/dev/vda'
    await s.next()
    expect(s.step).toBe(4)
    expect(api.validate).not.toHaveBeenCalled()
  })

  it('Administratorschritt prüft die Wiederholung des Passworts lokal', async () => {
    const s = await fresh()
    s.step = 7
    s.answers.adminUser = 'andre'
    s.answers.adminPassword = 'abcdefgh'
    s.password2 = 'abcdefgX'
    await s.next()
    expect(s.step).toBe(7)
    expect(s.errors[0].field).toBe('adminPassword2')
    s.password2 = 'abcdefgh'
    await s.next()
    expect(s.step).toBe(8)
  })

  it('Passwort steht nach einem Neuladen nicht mehr da, übrige Eingaben schon', async () => {
    const s = await fresh()
    s.answers.hostname = 'meinnas'
    s.answers.adminPassword = 'geheim-123'
    await s.next()
    expect(JSON.stringify(Object.entries(sessionStorage))).not.toContain('geheim-123')
    const again = await fresh()
    expect(again.answers.adminPassword).toBe('')
    expect(again.answers.hostname).toBe('meinnas')
    expect(again.step).toBe(1)
  })

  it('Layoutwahl übernimmt nur die Auswahl: der Kiosk wird nicht bei jedem Pfeiltastendruck neu gestartet', async () => {
    const s = await fresh()
    s.chooseKeymap('us')
    expect(s.answers.keymap).toBe('us')
    expect(api.setKeymap).not.toHaveBeenCalled()
  })

  it('Weiter auf dem Tastaturschritt speichert erst den Entwurf und wendet dann das Layout an', async () => {
    const s = await fresh()
    const order: string[] = []
    vi.mocked(api.saveDraft).mockImplementation(async () => { order.push('draft') })
    vi.mocked(api.setKeymap).mockImplementation(async () => { order.push('keymap') })
    s.step = 1
    s.chooseKeymap('us')
    await s.next()
    expect(s.step).toBe(2)
    expect(order).toEqual(['draft', 'keymap'])
    expect(api.setKeymap).toHaveBeenCalledWith('us')
  })

  it('bleibt auf dem Tastaturschritt und zeigt den Fehler, wenn das Layout nicht gesetzt werden kann', async () => {
    const s = await fresh()
    vi.mocked(api.setKeymap).mockRejectedValue(new Error('Tastaturlayout konnte nicht gesetzt werden'))
    s.step = 1
    await s.next()
    expect(s.step).toBe(1)
    expect(s.errors[0].message).toContain('Tastaturlayout')
  })

  it('ohne sessionStorage (Kiosk-Neustart) kommt der Stand vom Server, ohne Passwort', async () => {
    vi.mocked(api.getState).mockResolvedValue({
      ...state,
      draft: { step: 2, answers: { ...state.defaults, language: 'en', keymap: 'us', adminPassword: 'geheim' } },
    } as never)
    const s = await fresh()
    expect(s.step).toBe(2)
    expect(s.answers.language).toBe('en')
    expect(s.answers.keymap).toBe('us')
    expect(s.answers.adminPassword).toBe('')
  })

  it('confirmAndInstall setzt confirmWipe auf das Zielgerät', async () => {
    const s = await fresh()
    s.answers.targetDevice = '/dev/vda'
    await s.confirmAndInstall()
    expect(api.install).toHaveBeenCalledWith(expect.objectContaining({ targetDevice: '/dev/vda', confirmWipe: '/dev/vda' }))
  })

  it('t() nutzt die gewählte Sprache und fällt auf Deutsch zurück', async () => {
    const s = await fresh()
    expect(s.t('step.disk')).toBe('Systemdatenträger')
    s.answers.language = 'en'
    expect(s.t('step.disk')).toBe('System disk')
  })
})

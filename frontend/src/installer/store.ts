import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as api from './api'
import { translate } from './i18n'
import type { Answers, FieldError, ServerState } from './types'

/** Schritte des Assistenten; die ersten sieben und „admin“ prüft der Server. */
export const STEPS = ['language', 'keymap', 'timezone', 'disk', 'layout', 'hostname', 'network', 'admin', 'summary'] as const
export type StepName = (typeof STEPS)[number]

const STORAGE_KEY = 'bnas-installer'
const SERVER_VALIDATED: StepName[] = ['language', 'keymap', 'timezone', 'layout', 'hostname', 'network', 'admin']

const emptyAnswers = (): Answers => ({
  language: 'de',
  keymap: 'de',
  timezone: 'Europe/Berlin',
  targetDevice: '',
  rootSizeGiB: 32,
  createAppdata: true,
  hostname: 'betternas',
  net: { interface: '', dhcp: true },
  adminUser: '',
  adminPassword: '',
  confirmWipe: '',
})

export const useInstaller = defineStore('installer', () => {
  const state = ref<ServerState | null>(null)
  const step = ref(0)
  const answers = ref<Answers>(emptyAnswers())
  const password2 = ref('')
  const errors = ref<FieldError[]>([])
  const busy = ref(false)
  const installError = ref('')

  const t = (key: string, ...args: (string | number)[]) => translate(answers.value.language, key, ...args)

  /** Eingaben außer Passwörtern überleben ein Neuladen der Seite (z. B. nach dem Neustart des Kiosks). */
  function persist() {
    const safe = { ...answers.value, adminPassword: '', confirmWipe: '' }
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ step: step.value, answers: safe }))
    // Der Browser kann mit dem Kiosk neu starten (Tastaturwechsel); der Server hält den Stand ohne Passwörter.
    return api.saveDraft(step.value, safe as Answers).catch(() => {})
  }

  async function load() {
    state.value = await api.getState()
    answers.value = { ...emptyAnswers(), ...state.value.defaults } as Answers
    step.value = 0
    const raw = sessionStorage.getItem(STORAGE_KEY)
    const serverDraft = state.value.draft ? JSON.stringify(state.value.draft) : null
    if (raw || serverDraft) {
      try {
        const saved = JSON.parse((raw ?? serverDraft) as string)
        answers.value = { ...answers.value, ...saved.answers, adminPassword: '', confirmWipe: '' }
        step.value = Math.min(Math.max(Number(saved.step) || 0, 0), STEPS.length - 1)
      } catch {
        sessionStorage.removeItem(STORAGE_KEY)
      }
    }
    if (!answers.value.net.interface && state.value.interfaces.length > 0) {
      answers.value.net = { ...answers.value.net, interface: state.value.interfaces[0] }
    }
  }

  async function next() {
    errors.value = []
    const name = STEPS[step.value]
    if (name === 'disk') {
      if (!state.value?.targets.some((x) => x.device === answers.value.targetDevice)) {
        errors.value = [{ field: 'targetDevice', message: t('disk.choose') }]
        return
      }
    } else if (name === 'admin' && answers.value.adminPassword !== password2.value) {
      errors.value = [{ field: 'adminPassword2', message: t('admin.mismatch') }]
      return
    }
    if (SERVER_VALIDATED.includes(name)) {
      busy.value = true
      try {
        const errs = await api.validate(name, answers.value)
        if (errs.length > 0) {
          errors.value = errs
          return
        }
      } finally {
        busy.value = false
      }
    }
    if (step.value < STEPS.length - 1) step.value++
    await persist()
    // Das Layout erst jetzt anwenden: cage startet dafür den Kiosk neu, die Seite lädt dann den gespeicherten Stand.
    if (name === 'keymap') {
      try {
        await api.setKeymap(answers.value.keymap)
      } catch (e) {
        step.value = STEPS.indexOf('keymap')
        errors.value = [{ field: 'keymap', message: e instanceof Error ? e.message : String(e) }]
        await persist()
      }
    }
  }

  function back() {
    errors.value = []
    if (step.value > 0) step.value--
    persist()
  }

  function chooseKeymap(keymap: string) {
    answers.value.keymap = keymap
  }

  async function confirmAndInstall() {
    installError.value = ''
    answers.value.confirmWipe = answers.value.targetDevice
    busy.value = true
    try {
      await api.install(answers.value)
    } catch (e) {
      installError.value = e instanceof Error ? e.message : String(e)
      throw e
    } finally {
      busy.value = false
    }
  }

  return { state, step, answers, password2, errors, busy, installError, t, load, next, back, chooseKeymap, confirmAndInstall }
})

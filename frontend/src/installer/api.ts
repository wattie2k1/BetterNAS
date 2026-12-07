import type { Answers, FieldError, ServerState } from './types'

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public errors: FieldError[] = [],
  ) {
    super(message)
  }
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(data.error ?? `Fehler ${res.status}`, res.status, data.errors ?? [])
  return data as T
}

export const getState = () => call<ServerState>('GET', '/api/state')
export const validate = async (step: string, answers: Answers): Promise<FieldError[]> =>
  (await call<{ errors: FieldError[] }>('POST', '/api/validate', { step, answers })).errors
/** Speichert den Stand des Assistenten (ohne Passwörter) am Server, damit er einen Neustart des Kiosks übersteht. */
export const saveDraft = (step: number, answers: Answers) => call<void>('PUT', '/api/draft', { step, answers })
export const setKeymap = (keymap: string) => call<void>('POST', '/api/keymap', { keymap })
export const install = (answers: Answers) => call<void>('POST', '/api/install', { answers })
export const reboot = () => call<void>('POST', '/api/reboot')

export interface AccessInfo {
  required: boolean
  unlocked: boolean
  disabled?: boolean
  /** Nur für die Kiosk-Sitzung: Code und Adressen für den Zugriff aus dem Netz. */
  code?: string
  addresses?: string[]
}

/** Zugriffsstatus: lokal frei, aus dem Netz mit Code, oder (403) abgeschaltet. */
export async function access(): Promise<AccessInfo> {
  const res = await fetch('/api/access')
  if (res.status === 403) return { required: true, unlocked: false, disabled: true }
  if (!res.ok) throw new ApiError(`Fehler ${res.status}`, res.status)
  return (await res.json()) as AccessInfo
}

export async function unlock(code: string): Promise<'ok' | 'wrong' | 'locked'> {
  const res = await fetch('/api/unlock', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ code }),
  })
  if (res.status === 204) return 'ok'
  return res.status === 429 ? 'locked' : 'wrong'
}

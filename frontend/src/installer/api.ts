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
export const setKeymap = (keymap: string) => call<void>('POST', '/api/keymap', { keymap })
export const install = (answers: Answers) => call<void>('POST', '/api/install', { answers })
export const reboot = () => call<void>('POST', '/api/reboot')

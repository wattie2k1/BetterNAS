// Typen der Installer-API (siehe backend/internal/installer/web/server.go)
export interface NetConfig {
  interface: string
  dhcp: boolean
  address?: string
  gateway?: string
  dns?: string[]
}

export interface Answers {
  language: string
  keymap: string
  timezone: string
  targetDevice: string
  rootSizeGiB: number
  createAppdata: boolean
  hostname: string
  net: NetConfig
  adminUser: string
  adminPassword: string
  confirmWipe: string
}

export interface Target {
  device: string
  model: string
  sizeBytes: number
  rotational: boolean
  hasData: boolean
  warning?: string
}

export interface ServerState {
  version: string
  targets: Target[]
  interfaces: string[]
  languages: string[]
  keymaps: string[]
  defaults: Partial<Answers>
  minRootSizeGiB: number
  /** Letzter Stand des Assistenten (ohne Passwörter), falls die Seite neu geladen wurde. */
  draft?: { step: number; answers: Partial<Answers> } | null
}

export interface FieldError {
  field: string
  message: string
}

export interface ProgressMsg {
  state: 'idle' | 'running' | 'done' | 'failed'
  step: string
  percent: number
  error?: string
}

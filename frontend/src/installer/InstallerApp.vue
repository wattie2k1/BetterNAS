<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import Button from 'primevue/button'
import * as api from './api'
import { connectProgress } from './progress'
import type { ProgressMsg } from './types'
import CodeGate from './CodeGate.vue'
import ProgressView from './ProgressView.vue'
import { STEPS, useInstaller } from './store'
import Welcome from './steps/Welcome.vue'
import Keymap from './steps/Keymap.vue'
import Timezone from './steps/Timezone.vue'
import Disk from './steps/Disk.vue'
import Layout from './steps/Layout.vue'
import Hostname from './steps/Hostname.vue'
import Network from './steps/Network.vue'
import Admin from './steps/Admin.vue'
import Summary from './steps/Summary.vue'
import './installer.css'

const s = useInstaller()
const views: Record<string, Component> = {
  language: Welcome, keymap: Keymap, timezone: Timezone, disk: Disk, layout: Layout,
  hostname: Hostname, network: Network, admin: Admin, summary: Summary,
}
const name = computed(() => STEPS[s.step])
const isSummary = computed(() => name.value === 'summary')
const canContinue = computed(() => !(name.value === 'disk' && (s.state?.targets.length ?? 0) === 0))

async function submit() {
  if (s.busy) return
  if (isSummary.value) await s.confirmAndInstall().catch(() => {})
  else await s.next()
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && s.step > 0) s.back()
}

/** checking → code | disabled | open; erst „open“ lädt den Zustand und verbindet den Fortschritt. */
const gate = ref<'checking' | 'code' | 'disabled' | 'open'>('checking')
const msg = ref<ProgressMsg | null>(null)
const remote = ref<{ code: string; addresses: string[] } | null>(null) // nur auf dem Gerät selbst sichtbar
const dismissed = ref(false) // Fehlerseite weggeklickt: wieder den Assistenten zeigen
let stopProgress: (() => void) | undefined

const showProgress = computed(() => gate.value === 'open' && msg.value !== null && msg.value.state !== 'idle' && !dismissed.value)

async function open() {
  gate.value = 'open'
  if (!s.state) await s.load()
  stopProgress = connectProgress((m) => {
    msg.value = m
    if (m.state === 'running') dismissed.value = false
  })
}

async function init() {
  const a = await api.access()
  if (a.disabled) gate.value = 'disabled'
  else if (a.required && !a.unlocked) gate.value = 'code'
  else {
    if (a.code) remote.value = { code: a.code, addresses: a.addresses ?? [] }
    await open()
  }
}

onMounted(() => {
  void init()
  window.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  stopProgress?.()
})
</script>

<template>
  <main class="installer">
    <CodeGate v-if="gate === 'code' || gate === 'disabled'" :disabled="gate === 'disabled'" :lang="s.answers.language" @unlocked="open" />
    <ProgressView v-else-if="showProgress && msg" :msg="msg" @back="dismissed = true" />
    <form v-else-if="gate === 'open' && s.state" class="installer-card" @submit.prevent="submit">
      <div class="installer-head">
        <div class="installer-logo"><i class="pi pi-server" /></div>
        <div>
          <h1>BetterNAS</h1>
          <small>{{ s.t('title').replace('BetterNAS ', '') }} · {{ s.state.version }}</small>
        </div>
      </div>
      <div class="dots" aria-hidden="true">
        <span v-for="(_, i) in STEPS" :key="i" :class="{ on: i <= s.step }">{{ i < s.step ? '●' : i === s.step ? '◉' : '○' }}</span>
      </div>
      <h2>{{ s.t('step.' + name) }}</h2>
      <component :is="views[name]" :key="name" />
      <p v-for="e in s.errors" :key="e.field + e.message" class="error">{{ e.message }}</p>
      <p v-if="s.installError" class="error">{{ s.installError }}</p>
      <div class="installer-nav">
        <Button v-if="s.step > 0" type="button" severity="secondary" :label="s.t('btn.back')" @click="s.back()" />
        <span v-else />
        <Button type="submit" :disabled="s.busy || !canContinue" :label="isSummary ? s.t('sum.install') : s.t('btn.next')" />
      </div>
    </form>
    <p v-if="remote && gate === 'open'" class="remote-hint" data-test="remote-hint">
      {{ s.t('remote.hint', remote.addresses.join(', ') || '—', remote.code) }}
    </p>
  </main>
</template>

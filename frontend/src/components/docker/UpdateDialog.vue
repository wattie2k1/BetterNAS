<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import Tag from 'primevue/tag'
import { formatBytes } from '@/utils/format'
import type { BackupPlan } from '@/api/docker'
import type { Job } from '@/stores/jobs'

const props = defineProps<{
  visible: boolean
  stack: string
  plan: BackupPlan | null
  busy?: boolean
  /** Das Update läuft (oder ist beendet): statt der Rückfrage das Protokoll zeigen. */
  started?: boolean
  job?: Job | null
  error?: string
}>()
const emit = defineEmits<{ 'update:visible': [boolean]; confirm: [backup: boolean] }>()

const backup = ref(true)
// Standard: sichern, sobald es möglich ist.
watch(
  () => [props.visible, props.plan] as const,
  () => (backup.value = !!props.plan?.possible),
  { immediate: true },
)

const state = computed(() => {
  if (props.error || props.job?.status === 'failed') return { key: 'failed', label: 'Fehlgeschlagen', severity: 'danger' }
  if (props.job?.status === 'succeeded') return { key: 'succeeded', label: 'Erledigt', severity: 'success' }
  return { key: 'running', label: 'Läuft', severity: 'info' }
})
// Scheitert schon der Start, gibt es weder Auftrag noch Protokoll.
const showLog = computed(() => !!props.job || !props.error)

const view = ref<HTMLElement>()
// Neue Zeilen mitlaufen lassen, außer es wurde nach oben geblättert.
watch(
  () => props.job?.log,
  () => {
    const el = view.value
    if (el && el.scrollHeight - el.scrollTop - el.clientHeight >= 40) return
    void nextTick(() => {
      if (view.value) view.value.scrollTop = view.value.scrollHeight
    })
  },
  { immediate: true },
)
</script>

<template>
  <Dialog
    :visible="visible"
    modal
    append-to="self"
    header="Stack aktualisieren"
    :style="{ width: started ? 'min(860px, 96vw)' : 'min(560px, 96vw)' }"
    @update:visible="emit('update:visible', $event)"
  >
    <template v-if="started">
      <div class="state">
        <span>Stack „{{ stack }}“</span>
        <Tag :value="state.label" :severity="state.severity" :icon="state.key === 'running' ? 'pi pi-spin pi-spinner' : undefined" data-test="update-state" />
      </div>
      <pre v-if="showLog" ref="view" class="log" data-test="update-log" aria-live="off">{{ job?.log || 'Warte auf Ausgabe …' }}</pre>
      <p v-if="error" class="err" data-test="update-error">{{ error }}</p>
      <small v-if="state.key === 'running'" class="hint">Das Update läuft weiter, wenn du den Dialog schließt. Das Protokoll findest du dann unter „Aufträge“.</small>
    </template>
    <template v-else>
      <p>Für den Stack „{{ stack }}“ werden neue Images geladen und die Dienste neu erstellt.</p>
      <template v-if="plan?.sources.length">
        <label class="check">
          <input v-model="backup" type="checkbox" :disabled="!plan.possible" data-test="update-backup" />
          <span><strong>Vorher die Daten sichern</strong> ({{ formatBytes(plan.totalBytes) }})</span>
        </label>
        <ul class="sources" data-test="update-sources">
          <li v-for="s in plan.sources" :key="s.path">
            <i :class="s.kind === 'volume' ? 'pi pi-database' : 'pi pi-folder'" />
            <span>{{ s.name }}</span>
            <small>{{ formatBytes(s.bytes) }}</small>
          </li>
        </ul>
        <p v-if="!plan.possible" class="err" data-test="update-reason">{{ plan.reason }}</p>
        <small class="hint">
          Dafür wird der Stack kurz angehalten (je nach Datenmenge Sekunden bis Minuten), damit die Daten in sich stimmig sind. Die Sicherung liegt unter /srv/appdata/backups,
          bleibt bis zum nächsten Update oder Rollback erhalten und lässt sich beim Zurückrollen einspielen. Gesichert werden nur App-Daten, keine Ordner auf den Pools.
        </small>
      </template>
    </template>
    <template #footer>
      <Button v-if="started" data-test="update-close" label="Schließen" text @click="emit('update:visible', false)" />
      <template v-else>
        <Button label="Abbrechen" text @click="emit('update:visible', false)" />
        <Button data-test="update-submit" label="Aktualisieren" icon="pi pi-download" :loading="busy" @click="emit('confirm', backup && !!plan?.possible)" />
      </template>
    </template>
  </Dialog>
</template>

<style scoped>
.check {
  display: flex;
  align-items: flex-start;
  gap: 0.6rem;
  margin: 0.75rem 0 0.5rem;
  cursor: pointer;
}
.sources {
  list-style: none;
  margin: 0 0 0.75rem;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--bn-radius-xs);
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}
.sources li {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.sources span {
  flex: 1;
  overflow-wrap: anywhere;
}
.sources small,
.hint {
  color: var(--bn-text-soft);
}
.err {
  color: var(--bn-danger);
}
.state {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}
.log {
  margin: 0 0 0.5rem;
  height: min(420px, 50vh);
  overflow: auto;
  padding: 0.75rem;
  border-radius: var(--bn-radius-xs);
  background: var(--bn-terminal-bg);
  color: var(--bn-terminal-fg);
  font: 12.5px/1.45 ui-monospace, SFMono-Regular, Menlo, monospace;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>

<script setup lang="ts">
import { useInstaller } from './store'
import * as api from './api'
import type { ProgressMsg } from './types'

defineProps<{ msg: ProgressMsg }>()
defineEmits<{ back: [] }>()
const s = useInstaller()
</script>

<template>
  <section class="installer-card" data-test="progress">
    <div class="installer-head">
      <div class="installer-logo"><i class="pi pi-server" /></div>
      <h1>BetterNAS</h1>
    </div>
    <template v-if="msg.state === 'running'">
      <h2>{{ s.t('step.install') }}</h2>
      <div class="progress-bar" role="progressbar" :aria-valuenow="msg.percent" aria-valuemin="0" aria-valuemax="100">
        <div :style="{ width: msg.percent + '%' }" />
      </div>
      <p class="hint" data-test="step">{{ msg.step || s.t('progress.waiting') }} · {{ msg.percent }} %</p>
    </template>
    <template v-else-if="msg.state === 'done'">
      <h2>{{ s.t('step.done') }}</h2>
      <p>{{ s.t('done.text', s.answers.hostname) }}</p>
      <button type="button" class="p-button p-component" data-test="reboot" @click="api.reboot()">{{ s.t('done.reboot') }}</button>
    </template>
    <template v-else>
      <h2>{{ s.t('step.failed') }}</h2>
      <p class="error" data-test="error">{{ msg.error }}</p>
      <p class="hint">{{ s.t('failed.text', '/tmp/betternas-install.log') }}</p>
      <button type="button" class="p-button p-component" data-test="back" @click="$emit('back')">{{ s.t('failed.back') }}</button>
    </template>
  </section>
</template>

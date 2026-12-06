<script setup lang="ts">
import InputText from 'primevue/inputtext'
import { useInstaller } from '../store'

const s = useInstaller()
</script>

<template>
  <label for="host">{{ s.t('hostname.label') }}</label>
  <InputText id="host" v-model="s.answers.hostname" autocomplete="off" autofocus fluid />
  <p class="hint">{{ s.answers.hostname }}.local</p>
</template>

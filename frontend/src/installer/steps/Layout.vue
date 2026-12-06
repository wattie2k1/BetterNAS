<script setup lang="ts">
import Checkbox from 'primevue/checkbox'
import InputNumber from 'primevue/inputnumber'
import { useInstaller } from '../store'

const s = useInstaller()
</script>

<template>
  <label for="root">{{ s.t('layout.root') }}</label>
  <InputNumber v-model="s.answers.rootSizeGiB" input-id="root" :min="s.state?.minRootSizeGiB ?? 16" :use-grouping="false" autofocus fluid />
  <label class="check"><Checkbox v-model="s.answers.createAppdata" binary input-id="appdata" /> {{ s.t('layout.appdata') }}</label>
</template>

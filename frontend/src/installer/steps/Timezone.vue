<script setup lang="ts">
import InputText from 'primevue/inputtext'
import { useInstaller } from '../store'

const s = useInstaller()
</script>

<template>
  <label for="tz">{{ s.t('step.timezone') }}</label>
  <InputText id="tz" v-model="s.answers.timezone" autofocus fluid />
</template>

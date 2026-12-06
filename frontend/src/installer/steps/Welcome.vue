<script setup lang="ts">
import ChoiceList from '../ChoiceList.vue'
import { useInstaller } from '../store'

const s = useInstaller()
const options = [
  { value: 'de', label: 'Deutsch' },
  { value: 'en', label: 'English' },
]
</script>

<template>
  <ChoiceList v-model="s.answers.language" :options="options" :label="s.t('step.language')" />
</template>

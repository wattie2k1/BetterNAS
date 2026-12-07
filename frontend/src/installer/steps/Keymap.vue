<script setup lang="ts">
import { computed } from 'vue'
import ChoiceList from '../ChoiceList.vue'
import { useInstaller } from '../store'

const s = useInstaller()
const names: Record<string, string> = {
  de: 'Deutsch',
  'de-nodeadkeys': 'Deutsch (ohne Akzenttasten)',
  ch: 'Schweiz',
  at: 'Österreich',
  us: 'US-Englisch',
}
const options = computed(() => (s.state?.keymaps ?? []).map((k) => ({ value: k, label: names[k] ?? k })))
</script>

<template>
  <ChoiceList :model-value="s.answers.keymap" :options="options" :label="s.t('step.keymap')" @update:model-value="s.chooseKeymap" />
</template>

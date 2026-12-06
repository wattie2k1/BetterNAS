<script setup lang="ts">
import { computed } from 'vue'
import ChoiceList from '../ChoiceList.vue'
import { useInstaller } from '../store'

const s = useInstaller()
const gib = (b: number) => `${Math.round(b / 2 ** 30)} GiB`
const options = computed(() =>
  (s.state?.targets ?? []).map((x) => {
    const notes = [x.hasData ? s.t('disk.hasdata') : '', x.warning ?? ''].filter(Boolean)
    return { value: x.device, label: `${x.model || x.device} · ${gib(x.sizeBytes)} · ${x.device}`, note: notes.join('; '), warn: notes.length > 0 }
  }),
)
</script>

<template>
  <p v-if="options.length === 0" class="error" data-test="disk-none">{{ s.t('disk.none') }}</p>
  <template v-else>
    <p class="hint">{{ s.t('disk.hint') }}</p>
    <ChoiceList v-model="s.answers.targetDevice" :options="options" :label="s.t('step.disk')" />
  </template>
</template>

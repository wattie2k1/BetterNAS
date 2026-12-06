<script setup lang="ts">
import { ref } from 'vue'
import InputText from 'primevue/inputtext'
import Button from 'primevue/button'
import * as api from './api'
import { translate } from './i18n'

const props = defineProps<{ disabled?: boolean; lang?: string }>()
const emit = defineEmits<{ unlocked: [] }>()
const code = ref('')
const error = ref('')
const t = (k: string) => translate(props.lang ?? 'de', k)

async function submit() {
  error.value = ''
  const r = await api.unlock(code.value.trim())
  if (r === 'ok') emit('unlocked')
  else error.value = t(r === 'locked' ? 'code.locked' : 'code.wrong')
  code.value = ''
}
</script>

<template>
  <section class="installer-card" data-test="code-gate">
    <div class="installer-head">
      <div class="installer-logo"><i class="pi pi-lock" /></div>
      <h1>BetterNAS</h1>
    </div>
    <p v-if="disabled" class="error" data-test="disabled">{{ t('code.disabled') }}</p>
    <form v-else @submit.prevent="submit">
      <h2>{{ t('code.title') }}</h2>
      <p class="hint">{{ t('code.hint') }}</p>
      <label for="code">{{ t('code.label') }}</label>
      <InputText id="code" v-model="code" inputmode="numeric" maxlength="6" autocomplete="off" autofocus fluid />
      <p v-if="error" class="error" data-test="code-error">{{ error }}</p>
      <div class="installer-nav"><span /><Button type="submit" :label="t('code.submit')" /></div>
    </form>
  </section>
</template>

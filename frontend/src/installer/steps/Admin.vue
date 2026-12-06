<script setup lang="ts">
import InputText from 'primevue/inputtext'
import Password from 'primevue/password'
import { useInstaller } from '../store'

const s = useInstaller()
</script>

<template>
  <p class="hint">{{ s.t('admin.hint') }}</p>
  <label for="user">{{ s.t('admin.user') }}</label>
  <InputText id="user" v-model="s.answers.adminUser" autocomplete="off" autofocus fluid />
  <label for="pw">{{ s.t('admin.pass') }}</label>
  <Password v-model="s.answers.adminPassword" input-id="pw" :feedback="false" toggle-mask autocomplete="new-password" fluid />
  <label for="pw2">{{ s.t('admin.pass2') }}</label>
  <Password v-model="s.password2" input-id="pw2" :feedback="false" toggle-mask autocomplete="new-password" fluid />
</template>

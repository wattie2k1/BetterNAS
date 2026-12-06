<script setup lang="ts">
import { computed } from 'vue'
import InputText from 'primevue/inputtext'
import ChoiceList from '../ChoiceList.vue'
import { useInstaller } from '../store'

const s = useInstaller()
const mode = computed({
  get: () => (s.answers.net.dhcp ? 'dhcp' : 'static'),
  set: (v: string) => (s.answers.net.dhcp = v === 'dhcp'),
})
const dns = computed({
  get: () => (s.answers.net.dns ?? []).join(', '),
  set: (v: string) =>
    (s.answers.net.dns = v
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean)),
})
const modes = computed(() => [
  { value: 'dhcp', label: s.t('net.dhcp') },
  { value: 'static', label: s.t('net.static') },
])
</script>

<template>
  <p v-if="!s.state?.interfaces.length" class="error">{{ s.t('net.none') }}</p>
  <template v-else>
    <label for="iface">{{ s.t('net.iface') }}</label>
    <select id="iface" v-model="s.answers.net.interface" class="native-select">
      <option v-for="i in s.state.interfaces" :key="i" :value="i">{{ i }}</option>
    </select>
    <label>{{ s.t('net.mode') }}</label>
    <ChoiceList v-model="mode" :options="modes" :label="s.t('net.mode')" />
    <template v-if="!s.answers.net.dhcp">
      <label for="addr">{{ s.t('net.address') }}</label>
      <InputText id="addr" v-model="s.answers.net.address" placeholder="192.168.1.20/24" fluid />
      <label for="gw">{{ s.t('net.gateway') }}</label>
      <InputText id="gw" v-model="s.answers.net.gateway" fluid />
      <label for="dns">{{ s.t('net.dns') }}</label>
      <InputText id="dns" v-model="dns" fluid />
    </template>
  </template>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useInstaller } from '../store'

const s = useInstaller()
const target = computed(() => s.state?.targets.find((x) => x.device === s.answers.targetDevice))
const gib = (b: number) => `${Math.round(b / 2 ** 30)} GiB`
const net = computed(() => {
  const n = s.answers.net
  return n.dhcp ? `${n.interface}, ${s.t('net.dhcp')}` : `${n.interface}, ${n.address}, GW ${n.gateway}, DNS ${(n.dns ?? []).join(', ')}`
})
const parts = computed(() => `EFI 512 MiB, System ${s.answers.rootSizeGiB} GiB${s.answers.createAppdata ? ', /srv/appdata: Rest' : ''}`)
</script>

<template>
  <dl class="rows">
    <dt>{{ s.t('sum.disk') }}</dt>
    <dd>{{ target?.model || s.answers.targetDevice }} · {{ target ? gib(target.sizeBytes) : '' }} · {{ s.answers.targetDevice }}</dd>
    <dt>{{ s.t('sum.parts') }}</dt>
    <dd>{{ parts }}</dd>
    <dt>{{ s.t('sum.host') }}</dt>
    <dd>{{ s.answers.hostname }} ({{ s.answers.hostname }}.local)</dd>
    <dt>{{ s.t('sum.net') }}</dt>
    <dd>{{ net }}</dd>
    <dt>{{ s.t('sum.user') }}</dt>
    <dd>{{ s.answers.adminUser }}</dd>
  </dl>
  <p v-if="target?.hasData" class="error" data-test="wipe-warning">
    {{ s.t('sum.wipe', target.model || target.device, gib(target.sizeBytes)) }}
  </p>
</template>

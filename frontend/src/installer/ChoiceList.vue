<script setup lang="ts">
import { onMounted, ref } from 'vue'

export interface Choice {
  value: string
  label: string
  note?: string
  warn?: boolean
}

const props = defineProps<{ options: Choice[]; modelValue: string; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const root = ref<HTMLElement | null>(null)

onMounted(() => root.value?.focus())

function move(delta: number) {
  if (props.options.length === 0) return
  const i = props.options.findIndex((o) => o.value === props.modelValue)
  const n = i < 0 ? (delta > 0 ? 0 : props.options.length - 1) : (i + delta + props.options.length) % props.options.length
  emit('update:modelValue', props.options[n].value)
}
</script>

<template>
  <div
    ref="root"
    class="choice-list"
    role="listbox"
    tabindex="0"
    :aria-label="label"
    @keydown.down.prevent="move(1)"
    @keydown.up.prevent="move(-1)"
  >
    <div
      v-for="o in options"
      :key="o.value"
      class="choice"
      :class="{ selected: o.value === modelValue }"
      role="option"
      :aria-selected="o.value === modelValue"
      @click="emit('update:modelValue', o.value)"
    >
      <span class="mark">{{ o.value === modelValue ? '◉' : '○' }}</span>
      <span class="text">{{ o.label }}</span>
      <span v-if="o.note" class="note" :class="{ warn: o.warn }">{{ o.note }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { cn } from '../../../../lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
  defaultValue?: string | number
  modelValue?: string | number
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <textarea
    v-model="modelValue"
    data-slot="textarea"
    :class="cn(
      'flex field-sizing-content min-h-[68px] w-full min-w-0 rounded-[var(--radius-control,6px)] border border-[var(--border-input,var(--border-default))] bg-[var(--surface-input)] px-3 py-2 text-[13px] leading-[1.5] text-[var(--text-primary)] transition-[border-color,background-color,box-shadow] duration-150 ease-out motion-reduce:transition-none placeholder:text-[var(--text-muted)] hover:border-[var(--border-input-focus)] focus-visible:border-[var(--border-input-focus)] focus-visible:outline-none focus-visible:shadow-[var(--focus-ring)] disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-[var(--accent-danger)]',
      props.class,
    )"
  />
</template>

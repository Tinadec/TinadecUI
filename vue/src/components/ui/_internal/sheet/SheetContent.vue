<script setup lang="ts">
import type { DialogContentEmits, DialogContentProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { X } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, useForwardPropsEmits } from 'reka-ui'
import { cn } from '../../../../lib/utils'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<DialogContentProps & {
  class?: HTMLAttributes['class']
  side?: 'top' | 'right' | 'bottom' | 'left'
}>(), { side: 'right' })

const emits = defineEmits<DialogContentEmits>()
const delegatedProps = reactiveOmit(props, 'class', 'side')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <DialogPortal>
    <DialogOverlay
      data-slot="sheet-overlay"
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-[2px]"
    />
    <DialogContent
      data-slot="sheet-content"
      :class="cn(
        'fixed z-50 flex flex-col gap-4 bg-[var(--surface-raised)] text-[var(--text-primary)] shadow-[var(--shadow-elevated)] transition ease-in-out',
        side === 'right' && 'inset-y-0 right-0 h-full w-3/4 border-l border-[var(--border-default)] sm:max-w-sm',
        side === 'left' && 'inset-y-0 left-0 h-full w-3/4 border-r border-[var(--border-default)] sm:max-w-sm',
        side === 'top' && 'inset-x-0 top-0 h-auto border-b border-[var(--border-default)]',
        side === 'bottom' && 'inset-x-0 bottom-0 h-auto border-t border-[var(--border-default)]',
        props.class,
      )"
      v-bind="{ ...$attrs, ...forwarded }"
    >
      <slot />
      <DialogClose
        class="absolute top-4 right-4 inline-flex size-7 items-center justify-center rounded-[var(--radius-control,6px)] text-[var(--text-secondary)] transition-[background-color,color] hover:bg-[var(--surface-hover)] hover:text-[var(--text-primary)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--focus-ring-color,var(--accent-primary))] disabled:pointer-events-none"
      >
        <X class="size-4" />
        <span class="sr-only">Close</span>
      </DialogClose>
    </DialogContent>
  </DialogPortal>
</template>

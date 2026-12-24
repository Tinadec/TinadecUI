<script lang="ts" setup>
import type { ToasterProps } from 'vue-sonner'
import { CircleCheckIcon, InfoIcon, Loader2Icon, OctagonXIcon, TriangleAlertIcon, XIcon } from '@lucide/vue'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Toaster as Sonner } from 'vue-sonner'
import 'vue-sonner/style.css'
import { cn } from '../../../lib/utils'

const props = defineProps<ToasterProps>()

const isDark = ref(false)
let observer: MutationObserver | null = null

function syncTheme() {
  if (typeof document === 'undefined') return
  const root = document.documentElement
  isDark.value = root.classList.contains('dark') || root.getAttribute('data-theme') === 'dark'
}

onMounted(() => {
  syncTheme()
  observer = new MutationObserver(syncTheme)
  observer.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class', 'data-theme'],
  })
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})

const resolvedTheme = computed(() => props.theme ?? (isDark.value ? 'dark' : 'light'))
</script>

<template>
  <Sonner
    v-bind="props"
    :class="cn('toaster group', props.class)"
    :style="{
      '--normal-bg': 'var(--surface-raised, var(--popover))',
      '--normal-text': 'var(--text-primary, var(--popover-foreground))',
      '--normal-border': 'var(--border-default, var(--border))',
      '--border-radius': 'var(--radius-control-md, 8px)',
    }"
    :toast-options="{
      style: {
        background: 'var(--surface-raised, var(--popover))',
        color: 'var(--text-primary, var(--popover-foreground))',
        border: '1px solid var(--border-default, var(--border))',
        borderRadius: 'var(--radius-control-md, 8px)',
        boxShadow: 'var(--shadow-panel)',
      },
      ...props.toastOptions,
    }"
    :theme="resolvedTheme"
  >
    <template #success-icon>
      <CircleCheckIcon class="size-4 text-[var(--accent-success)]" />
    </template>
    <template #info-icon>
      <InfoIcon class="size-4 text-[var(--accent-info)]" />
    </template>
    <template #warning-icon>
      <TriangleAlertIcon class="size-4 text-[var(--accent-warning)]" />
    </template>
    <template #error-icon>
      <OctagonXIcon class="size-4 text-[var(--accent-danger)]" />
    </template>
    <template #loading-icon>
      <div>
        <Loader2Icon class="size-4 animate-spin text-[var(--text-secondary)]" />
      </div>
    </template>
    <template #close-icon>
      <XIcon class="size-4" />
    </template>
  </Sonner>
</template>

<style>
[data-sonner-toaster] {
  --normal-bg: var(--surface-raised, var(--popover));
  --normal-text: var(--text-primary, var(--popover-foreground));
  --normal-border: var(--border-default, var(--border));
  --border-radius: var(--radius-control-md, 8px);
}

[data-sonner-toast][data-styled='true'] {
  background: var(--surface-raised, var(--popover)) !important;
  color: var(--text-primary, var(--popover-foreground)) !important;
  border: 1px solid var(--border-default, var(--border)) !important;
  border-radius: var(--radius-control-md, 8px) !important;
  box-shadow: var(--shadow-panel) !important;
}
</style>

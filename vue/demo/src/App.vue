<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Bold,
  Check,
  ChevronRight,
  FolderOpen,
  Italic,
  Layers,
  LayoutGrid,
  Menu,
  MessageSquare,
  Moon,
  Palette,
  Search,
  SlidersHorizontal,
  Sparkles,
  Sun,
  Terminal,
  Underline,
  X,
} from '@lucide/vue'
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
  AspectRatio,
  Avatar,
  AvatarFallback,
  AvatarImage,
  Bubble,
  BubbleContent,
  ButtonGroup,
  CodeBlock,
  CodeBlockContent,
  CodeBlockCopyButton,
  CodeBlockHeader,
  CodeBlockTitle,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
  Kbd,
  KbdGroup,
  Marker,
  MarkerContent,
  Message,
  MessageContent,
  MessageHeader,
  NativeSelect,
  NativeSelectOption,
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
  PinInput,
  PinInputGroup,
  PinInputSlot,
  RadioGroup,
  RadioGroupItem,
  Slider,
  Spinner,
  Stepper,
  StepperDescription,
  StepperIndicator,
  StepperItem,
  StepperSeparator,
  StepperTitle,
  StepperTrigger,
  TagsInput,
  TagsInputInput,
  TagsInputItem,
  TagsInputItemDelete,
  TagsInputItemText,
  toast,
  Toaster,
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceDescription,
  TraceIcon,
  TraceLine,
  TraceTitle,
  UiAlert,
  UiAvatar,
  UiBackgroundPreview,
  UiBadge,
  UiBreadcrumb,
  UiButton,
  UiCalendar,
  UiCard,
  UiChart,
  UiCheckbox,
  UiCollapsible,
  UiColorField,
  UiCommand,
  UiDropdownMenu,
  UiInput,
  UiIslandCard,
  UiLabel,
  UiMenubar,
  UiPagination,
  UiPopover,
  UiProgress,
  UiScrollArea,
  UiSelect,
  UiSelectField,
  UiSeparator,
  UiSheet,
  UiSkeleton,
  UiSwitch,
  UiTable,
  UiTabs,
  UiTextarea,
  UiToggle,
  UiToggleGroup,
  UiTooltip,
} from '@tinadec/ui'

// ---------------------------------------------------------------------------
// Theme (tokens.css: .dark / [data-theme="dark"])
// ---------------------------------------------------------------------------
const isDark = ref(true)
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  refreshSwatches()
}

// ---------------------------------------------------------------------------
// Categories (Floating Island Sidebar Navigation)
// ---------------------------------------------------------------------------
type CategoryId =
  | 'overview'
  | 'actions'
  | 'forms'
  | 'overlays'
  | 'navigation'
  | 'display'
  | 'ai'

interface NavCategory {
  id: CategoryId
  label: string
  en: string
  count: number
  icon: unknown
  keywords: string[]
}

const CATEGORIES: NavCategory[] = [
  {
    id: 'overview',
    label: '概览与规范',
    en: 'Foundation',
    count: 6,
    icon: Palette,
    keywords: ['token', 'color', 'palette', 'typography', 'radius', 'shadow', 'island', 'card', 'background', 'zinc'],
  },
  {
    id: 'actions',
    label: '基础操作',
    en: 'Actions',
    count: 4,
    icon: Layers,
    keywords: ['button', 'button-group', 'toggle', 'toggle-group', 'btn'],
  },
  {
    id: 'forms',
    label: '表单与输入',
    en: 'Forms',
    count: 15,
    icon: SlidersHorizontal,
    keywords: ['input', 'textarea', 'label', 'select', 'select-field', 'native-select', 'checkbox', 'switch', 'radio', 'slider', 'number', 'pin', 'otp', 'tags', 'input-group', 'color', 'field', 'form', 'combobox'],
  },
  {
    id: 'overlays',
    label: '弹层与反馈',
    en: 'Overlays & Feedback',
    count: 14,
    icon: Sparkles,
    keywords: ['dialog', 'alert-dialog', 'drawer', 'sheet', 'popover', 'hover-card', 'tooltip', 'dropdown', 'context-menu', 'alert', 'sonner', 'toast', 'progress', 'skeleton', 'spinner'],
  },
  {
    id: 'navigation',
    label: '导航与布局',
    en: 'Navigation & Layout',
    count: 11,
    icon: LayoutGrid,
    keywords: ['tabs', 'accordion', 'collapsible', 'breadcrumb', 'pagination', 'menubar', 'navigation-menu', 'stepper', 'resizable', 'scroll-area', 'separator', 'command'],
  },
  {
    id: 'display',
    label: '数据与展示',
    en: 'Display & Media',
    count: 9,
    icon: FolderOpen,
    keywords: ['avatar', 'badge', 'kbd', 'item', 'empty', 'table', 'calendar', 'range-calendar', 'chart', 'carousel', 'aspect-ratio'],
  },
  {
    id: 'ai',
    label: '代码与对话',
    en: 'AI & Code',
    count: 6,
    icon: MessageSquare,
    keywords: ['code-block', 'trace', 'message', 'bubble', 'marker', 'attachment', 'questionnaire', 'ai', 'chat'],
  },
]

const activeCategory = ref<CategoryId>('overview')
const sidebarSearch = ref('')
const mobileNavOpen = ref(false)

const filteredCategories = computed(() => {
  const q = sidebarSearch.value.trim().toLowerCase()
  if (!q) return CATEGORIES
  return CATEGORIES.filter(
    c =>
      c.label.toLowerCase().includes(q)
      || c.en.toLowerCase().includes(q)
      || c.keywords.some(k => k.includes(q)),
  )
})

const currentCategory = computed(
  () => CATEGORIES.find(c => c.id === activeCategory.value) ?? CATEGORIES[0],
)

function selectCategory(id: CategoryId) {
  activeCategory.value = id
  mobileNavOpen.value = false
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

// ---------------------------------------------------------------------------
// Palette — runtime-resolved design tokens
// ---------------------------------------------------------------------------
const PALETTE: Array<[label: string, varName: string]> = [
  ['bg-primary', '--bg-primary'],
  ['bg-secondary', '--bg-secondary'],
  ['bg-tertiary', '--bg-tertiary'],
  ['bg-hover', '--bg-hover'],
  ['bg-selected', '--bg-selected'],
  ['bg-input', '--bg-input'],
  ['surface-section', '--surface-section'],
  ['surface-raised', '--surface-raised'],
  ['surface-button', '--surface-button'],
  ['surface-input', '--surface-input'],
  ['text-primary', '--text-primary'],
  ['text-secondary', '--text-secondary'],
  ['text-muted', '--text-muted'],
  ['border-default', '--border-default'],
  ['border-muted', '--border-muted'],
  ['border-card', '--border-card'],
  ['accent-primary', '--accent-primary'],
  ['accent-success', '--accent-success'],
  ['accent-warning', '--accent-warning'],
  ['accent-danger', '--accent-danger'],
]

const swatchValues = ref<Record<string, string>>({})
function refreshSwatches() {
  const cs = getComputedStyle(document.documentElement)
  for (const [, varName] of PALETTE) {
    swatchValues.value[varName] = cs.getPropertyValue(varName).trim() || '—'
  }
}
onMounted(refreshSwatches)

// ---------------------------------------------------------------------------
// Demo interaction state
// ---------------------------------------------------------------------------
const checkboxVal = ref(true)
const switchVal = ref(true)
const inputVal = ref('')
const areaVal = ref('')
const progressVal = ref(68)
const tabVal = ref('workbench')
const toggleVal = ref('bold')
const selectVal = ref('')
const sheetOpen = ref(false)
const ddOpen = ref(false)
const popOpen = ref(false)
const collapsibleOpen = ref(true)
const tooltipVal = ref('')
const selectFieldVal = ref('monochrome')
const colorSat = ref(4)
const colorLight = ref(10)
const radioVal = ref('zinc')
const sliderVal = ref([56])
const numberVal = ref(8)
const pinVal = ref<string[]>([])
const tagsVal = ref(['Monochrome', 'Zinc', 'reka-ui'])
const nativeSelectVal = ref('vue')
const traceOpen = ref(true)
const demoCode = `import { Dialog, DialogContent, Slider, Toaster } from '@tinadec/ui'\n\nconst volume = ref([56])\n`
</script>

<template>
  <div class="min-h-screen bg-[var(--bg-primary)] text-[var(--text-primary)] transition-colors">
    <!-- Floating Island Shell -->
    <div class="mx-auto flex min-h-screen max-w-[1440px] gap-3 p-3 md:gap-4 md:p-4">
      <!-- Mobile drawer backdrop -->
      <div
        v-if="mobileNavOpen"
        class="fixed inset-0 z-40 bg-black/50 backdrop-blur-[2px] lg:hidden"
        @click="mobileNavOpen = false"
      />

      <!-- Left Switchable Sidebar Island -->
      <aside
        class="fixed inset-y-3 left-3 z-50 flex w-[248px] shrink-0 flex-col rounded-[var(--radius-island,12px)] border border-[var(--border-card)] bg-[var(--surface-section)] shadow-[var(--shadow-card-subtle)] transition-transform duration-200 lg:sticky lg:top-4 lg:h-[calc(100vh-2rem)] lg:translate-x-0"
        :class="mobileNavOpen ? 'translate-x-0' : '-translate-x-[calc(100%+24px)]'"
      >
        <!-- Brand Header -->
        <div class="flex items-center justify-between border-b border-[var(--border-muted)] px-4 py-3.5">
          <div class="flex items-center gap-2">
            <span class="h-2.5 w-2.5 rounded-full bg-[var(--accent-brand)]" />
            <span class="text-sm font-semibold tracking-tight">@tinadec/ui</span>
            <span class="rounded-full border border-[var(--border-muted)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--text-muted)]">
              v0.2
            </span>
          </div>
          <button
            type="button"
            class="inline-flex size-7 items-center justify-center rounded-[var(--radius-control,6px)] text-[var(--text-secondary)] hover:bg-[var(--surface-hover)] lg:hidden"
            @click="mobileNavOpen = false"
          >
            <X class="size-4" />
          </button>
        </div>

        <!-- Search Filter -->
        <div class="px-3 pt-3 pb-2">
          <InputGroup>
            <InputGroupAddon>
              <Search class="size-3.5 text-[var(--text-muted)]" />
            </InputGroupAddon>
            <InputGroupInput
              v-model="sidebarSearch"
              placeholder="搜索分类或组件…"
              class="h-8 text-xs"
            />
          </InputGroup>
        </div>

        <!-- Category Navigation -->
        <nav class="flex-1 space-y-0.5 overflow-y-auto px-2.5 py-1.5">
          <div class="px-2 pb-1.5 pt-1 text-[10px] font-medium tracking-wider text-[var(--text-muted)] uppercase">
            组件分类
          </div>
          <button
            v-for="cat in filteredCategories"
            :key="cat.id"
            type="button"
            class="group flex w-full items-center justify-between rounded-[var(--radius-control,6px)] px-2.5 py-2 text-left text-[13px] transition-colors"
            :class="activeCategory === cat.id
              ? 'bg-[var(--surface-selected)] font-medium text-[var(--text-primary)] shadow-[0_1px_2px_rgba(0,0,0,0.06)]'
              : 'text-[var(--text-secondary)] hover:bg-[var(--surface-hover)] hover:text-[var(--text-primary)]'"
            @click="selectCategory(cat.id)"
          >
            <span class="flex min-w-0 items-center gap-2.5">
              <component :is="cat.icon" class="size-4 shrink-0 opacity-80" />
              <span class="truncate">{{ cat.label }}</span>
            </span>
            <span
              class="ml-2 shrink-0 rounded-full px-1.5 py-0.5 text-[10px] tabular-nums"
              :class="activeCategory === cat.id
                ? 'bg-[var(--surface-raised)] text-[var(--text-primary)]'
                : 'text-[var(--text-muted)]'"
            >
              {{ cat.count }}
            </span>
          </button>

          <div
            v-if="filteredCategories.length === 0"
            class="px-3 py-6 text-center text-xs text-[var(--text-muted)]"
          >
            没有匹配的分类
          </div>
        </nav>

        <!-- Sidebar Footer -->
        <div class="border-t border-[var(--border-muted)] p-3">
          <div class="mb-2 flex items-center justify-between px-1 text-[11px] text-[var(--text-muted)]">
            <span>Monochrome Zinc</span>
            <span class="tabular-nums">35 Ui* + 40 族</span>
          </div>
          <UiButton variant="outline" size="sm" class="w-full justify-center" @click="toggleTheme">
            <Sun v-if="isDark" class="size-3.5" />
            <Moon v-else class="size-3.5" />
            {{ isDark ? '切换到亮色' : '切换到暗色' }}
          </UiButton>
        </div>
      </aside>

      <!-- Right Immersive Canvas -->
      <main class="min-w-0 flex-1 pb-16">
        <!-- Compact Top Bar for Active Category -->
        <header class="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-[var(--radius-island,12px)] border border-[var(--border-card)] bg-[var(--surface-section)] px-4 py-3 shadow-[var(--shadow-card-subtle)]">
          <div class="flex items-center gap-2.5">
            <button
              type="button"
              class="inline-flex size-8 items-center justify-center rounded-[var(--radius-control,6px)] border border-[var(--border-default)] bg-[var(--surface-button)] text-[var(--text-primary)] lg:hidden"
              @click="mobileNavOpen = true"
            >
              <Menu class="size-4" />
            </button>
            <div>
              <div class="flex items-center gap-1.5 text-[11px] text-[var(--text-muted)]">
                <span>TinadecUI Gallery</span>
                <ChevronRight class="size-3" />
                <span>{{ currentCategory.en }}</span>
              </div>
              <h1 class="text-base font-semibold tracking-tight">{{ currentCategory.label }}</h1>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <UiBadge variant="secondary">Vue 3.6</UiBadge>
            <UiBadge variant="outline">{{ currentCategory.count }} 组</UiBadge>
          </div>
        </header>

        <!-- =================== 1. Overview & Foundation =================== -->
        <div v-if="activeCategory === 'overview'" class="space-y-4">
          <UiIslandCard variant="section" class="p-6">
            <div class="text-2xl font-semibold tracking-tight md:text-3xl">
              TinadecUI
              <span class="chat-shimmer">Shadcn-style primitives</span>
            </div>
            <p class="mt-2.5 max-w-2xl text-[13px] leading-relaxed text-[var(--text-secondary)]">
              纯黑白单色（Monochrome Zinc）组件设计体系，采用悬浮岛卡片与沉浸式画布分离结构。左侧可按分类切换或搜索全部组件，右侧以卡片网格隔离展示。
            </p>
            <div class="mt-4 flex flex-wrap gap-2">
              <UiBadge variant="default">Monochrome Zinc</UiBadge>
              <UiBadge variant="secondary">35 Ui* 原语</UiBadge>
              <UiBadge variant="secondary">40 复合组件族</UiBadge>
              <UiBadge variant="outline">Tailwind v4 + reka-ui</UiBadge>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Design Tokens（实时变量值）</template>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5">
              <div
                v-for="[label, varName] in PALETTE"
                :key="varName"
                class="rounded-[var(--radius-card,10px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] p-2.5"
              >
                <div
                  class="h-10 rounded-[var(--radius-control,6px)] border border-[var(--border-card)]"
                  :style="{ background: `var(${varName})` }"
                />
                <div class="mt-2 text-xs font-medium">{{ label }}</div>
                <div class="mono text-[10px] text-[var(--text-muted)]">{{ swatchValues[varName] }}</div>
              </div>
            </div>
          </UiIslandCard>

          <div class="grid gap-4 md:grid-cols-2">
            <UiIslandCard variant="section" divided>
              <template #header>Typography — Geist Variable</template>
              <div class="space-y-2.5">
                <div><div class="text-[11px] text-[var(--text-muted)]">Display · 24px / 600</div><div class="text-2xl font-semibold tracking-tight">Agentic Workbench</div></div>
                <div><div class="text-[11px] text-[var(--text-muted)]">Section · 15px / 600</div><div class="text-[15px] font-semibold">让模型做其擅长的工作</div></div>
                <div><div class="text-[11px] text-[var(--text-muted)]">Body · 13px / 400</div><div class="text-[13px] text-[var(--text-secondary)]">多智能体协作、授权治理、可解释运行、受控演化。</div></div>
                <div><div class="text-[11px] text-[var(--text-muted)]">Mono</div><div class="mono text-xs text-[var(--text-secondary)]">@tinadec/ui — resolveDockDrop(pane, drop)</div></div>
              </div>
            </UiIslandCard>

            <UiIslandCard variant="section" divided>
              <template #header>Radius, Elevation &amp; Surfaces</template>
              <div class="space-y-4">
                <div class="flex flex-wrap items-center gap-3">
                  <div class="flex flex-col items-center gap-1">
                    <div class="size-10 rounded-[6px] border border-[var(--border-default)] bg-[var(--surface-raised)]" />
                    <span class="text-[10px] text-[var(--text-muted)]">6px 控件</span>
                  </div>
                  <div class="flex flex-col items-center gap-1">
                    <div class="size-10 rounded-[8px] border border-[var(--border-default)] bg-[var(--surface-raised)]" />
                    <span class="text-[10px] text-[var(--text-muted)]">8px 弹层</span>
                  </div>
                  <div class="flex flex-col items-center gap-1">
                    <div class="size-10 rounded-[10px] border border-[var(--border-default)] bg-[var(--surface-raised)]" />
                    <span class="text-[10px] text-[var(--text-muted)]">10px 卡片</span>
                  </div>
                  <div class="flex flex-col items-center gap-1">
                    <div class="size-10 rounded-[12px] border border-[var(--border-default)] bg-[var(--surface-raised)]" />
                    <span class="text-[10px] text-[var(--text-muted)]">12px 岛屿</span>
                  </div>
                </div>
                <div class="grid grid-cols-3 gap-2">
                  <div class="rounded-[var(--radius-control-md,8px)] bg-[var(--surface-raised)] p-2.5 text-center text-[11px] text-[var(--text-muted)]" style="box-shadow: var(--shadow-subtle)">subtle</div>
                  <div class="rounded-[var(--radius-control-md,8px)] bg-[var(--surface-raised)] p-2.5 text-center text-[11px] text-[var(--text-muted)]" style="box-shadow: var(--shadow-panel)">panel</div>
                  <div class="rounded-[var(--radius-control-md,8px)] bg-[var(--surface-raised)] p-2.5 text-center text-[11px] text-[var(--text-muted)]" style="box-shadow: var(--shadow-elevated)">elevated</div>
                </div>
              </div>
            </UiIslandCard>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <UiCard>
              <template #header><span class="text-sm font-semibold">UiCard</span></template>
              <p class="text-[13px] text-[var(--text-secondary)]">通用内容卡片容器，带 header / content / footer 插槽与发丝分割线。</p>
              <template #footer>
                <div class="flex justify-end gap-2">
                  <UiButton size="xs" variant="ghost">取消</UiButton>
                  <UiButton size="xs">确认</UiButton>
                </div>
              </template>
            </UiCard>
            <UiIslandCard variant="section" divided>
              <template #header>UiBackgroundPreview</template>
              <UiBackgroundPreview
                :settings="{
                  type: 'html',
                  source: '<div style=&quot;display:grid;grid-template-columns:1fr 1fr;gap:8px;padding:12px&quot;><div style=&quot;height:36px;border-radius:8px;background:var(--accent-soft);border:1px solid var(--border-muted)&quot;></div><div style=&quot;height:36px;border-radius:8px;background:var(--surface-section);border:1px solid var(--border-muted)&quot;></div></div>',
                  opacity: 45,
                  blur: 6,
                  size: 'cover',
                  position: 'center',
                  repeat: 'no-repeat',
                }"
                :height="92"
                class="rounded-[var(--radius-control-md,8px)] border border-[var(--border-muted)]"
              />
            </UiIslandCard>
          </div>
        </div>

        <!-- =================== 2. Actions =================== -->
        <div v-else-if="activeCategory === 'actions'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided class="md:col-span-2">
            <template #header>Button — Variants &amp; Sizes</template>
            <div class="space-y-4">
              <div class="flex flex-wrap items-center gap-2.5">
                <UiButton>Primary</UiButton>
                <UiButton variant="secondary">Secondary</UiButton>
                <UiButton variant="outline">Outline</UiButton>
                <UiButton variant="ghost">Ghost</UiButton>
                <UiButton variant="destructive">Destructive</UiButton>
                <UiButton variant="link">Link</UiButton>
                <UiButton disabled>Disabled</UiButton>
              </div>
              <div class="flex flex-wrap items-center gap-2.5">
                <UiButton variant="outline" size="xs">xs (26px)</UiButton>
                <UiButton variant="outline" size="sm">sm (30px)</UiButton>
                <UiButton variant="outline">default (34px)</UiButton>
                <UiButton variant="outline" size="lg">lg (40px)</UiButton>
                <UiButton size="icon" variant="outline" aria-label="check"><Check class="size-4" /></UiButton>
              </div>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>ButtonGroup</template>
            <div class="flex flex-wrap gap-3">
              <ButtonGroup>
                <UiButton size="sm" variant="outline">日</UiButton>
                <UiButton size="sm" variant="outline">周</UiButton>
                <UiButton size="sm" variant="outline">月</UiButton>
              </ButtonGroup>
              <ButtonGroup>
                <UiButton size="xs" variant="secondary">编辑</UiButton>
                <UiButton size="xs" variant="secondary">预览</UiButton>
              </ButtonGroup>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Toggle &amp; ToggleGroup</template>
            <div class="space-y-3">
              <div class="flex flex-wrap gap-2">
                <UiToggle :pressed="toggleVal === 'bold'" variant="outline" @update:pressed="toggleVal = 'bold'">
                  <Bold class="size-3.5" /> 粗体
                </UiToggle>
                <UiToggle :pressed="toggleVal === 'italic'" variant="outline" @update:pressed="toggleVal = 'italic'">
                  <Italic class="size-3.5" /> 斜体
                </UiToggle>
                <UiToggle :pressed="toggleVal === 'underline'" variant="outline" @update:pressed="toggleVal = 'underline'">
                  <Underline class="size-3.5" /> 下划线
                </UiToggle>
              </div>
              <UiToggleGroup v-model="toggleVal" class="flex">
                <template #default="{ toggle, activeValue }">
                  <UiButton
                    v-for="o in ['bold', 'italic', 'underline']"
                    :key="o"
                    size="xs"
                    :variant="activeValue === o ? 'default' : 'ghost'"
                    @click="toggle(o)"
                  >
                    {{ { bold: '粗体', italic: '斜体', underline: '下划线' }[o] }}
                  </UiButton>
                </template>
              </UiToggleGroup>
            </div>
          </UiIslandCard>
        </div>

        <!-- =================== 3. Forms =================== -->
        <div v-else-if="activeCategory === 'forms'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided>
            <template #header>Input / Textarea / InputGroup</template>
            <div class="space-y-3">
              <div>
                <UiLabel for="f-name">工作区名称</UiLabel>
                <UiInput id="f-name" v-model="inputVal" placeholder="例如：Agentic Research" class="mt-1.5" />
              </div>
              <div>
                <UiLabel for="f-desc">描述</UiLabel>
                <UiTextarea id="f-desc" v-model="areaVal" :rows="3" placeholder="写下任务说明…" class="mt-1.5" />
              </div>
              <InputGroup>
                <InputGroupAddon><Search class="size-3.5 text-[var(--text-muted)]" /></InputGroupAddon>
                <InputGroupInput placeholder="带前置图标的 InputGroup…" />
              </InputGroup>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Select / SelectField / NativeSelect</template>
            <div class="space-y-3">
              <div>
                <UiLabel>UiSelect</UiLabel>
                <UiSelect v-model="selectVal" placeholder="选择一个框架…" class="mt-1.5">
                  <template #default="{ select, selectedValue }">
                    <div
                      v-for="o in ['Vue 3.6', 'Vite', 'Tailwind v4', 'Vapor']"
                      :key="o"
                      class="flex cursor-pointer items-center justify-between rounded px-3 py-1.5 text-xs hover:bg-[var(--surface-hover)]"
                      @click="select(o)"
                    >
                      <span>{{ o }}</span>
                      <span v-if="selectedValue === o">✓</span>
                    </div>
                  </template>
                </UiSelect>
              </div>
              <div>
                <UiLabel>UiSelectField（带视口翻转定位）</UiLabel>
                <UiSelectField
                  v-model="selectFieldVal"
                  class="mt-1.5"
                  aria-label="Theme preset"
                  :options="[
                    { value: 'monochrome', label: 'Monochrome Zinc' },
                    { value: 'island', label: 'Island Surface' },
                    { value: 'immersive', label: 'Immersive Canvas' },
                  ]"
                />
              </div>
              <div>
                <UiLabel>NativeSelect</UiLabel>
                <NativeSelect v-model="nativeSelectVal" class="mt-1.5 w-full">
                  <NativeSelectOption value="vue">Vue 3.6</NativeSelectOption>
                  <NativeSelectOption value="mygo">MyGo Native</NativeSelectOption>
                </NativeSelect>
              </div>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Checkbox / Switch / RadioGroup</template>
            <div class="space-y-4">
              <div class="flex items-center justify-between rounded-[var(--radius-control,6px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] px-3 py-2.5">
                <div>
                  <div class="text-xs font-medium">启用 Vapor 运行时</div>
                  <div class="text-[11px] text-[var(--text-muted)]">双运行时兼容模式</div>
                </div>
                <UiSwitch v-model="switchVal" />
              </div>
              <div class="flex items-center gap-2.5">
                <UiCheckbox v-model="checkboxVal" />
                <span class="text-xs">{{ checkboxVal ? '已勾选：AI 记忆持久化' : '未勾选：AI 记忆持久化' }}</span>
              </div>
              <RadioGroup v-model="radioVal" class="flex gap-5">
                <div class="flex items-center gap-2">
                  <RadioGroupItem id="r-zinc" value="zinc" />
                  <label for="r-zinc" class="text-xs">Zinc</label>
                </div>
                <div class="flex items-center gap-2">
                  <RadioGroupItem id="r-island" value="island" />
                  <label for="r-island" class="text-xs">Island</label>
                </div>
              </RadioGroup>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Slider &amp; NumberField</template>
            <div class="space-y-5">
              <div class="space-y-2">
                <div class="flex justify-between text-xs text-[var(--text-muted)]">
                  <span>输出温度 / 滑块</span>
                  <span class="tabular-nums text-[var(--text-primary)]">{{ sliderVal[0] }}%</span>
                </div>
                <Slider v-model="sliderVal" :max="100" :step="1" />
              </div>
              <div>
                <UiLabel class="mb-1.5 block">并发代理数量</UiLabel>
                <NumberField v-model="numberVal" :min="0" :max="99">
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>PinInput &amp; TagsInput</template>
            <div class="space-y-4">
              <div>
                <UiLabel class="mb-2 block">验证码（PinInput）</UiLabel>
                <PinInput v-model="pinVal" placeholder="○">
                  <PinInputGroup>
                    <PinInputSlot v-for="(id, index) in 4" :key="id" :index="index" />
                  </PinInputGroup>
                </PinInput>
              </div>
              <div>
                <UiLabel class="mb-2 block">标签（TagsInput）</UiLabel>
                <TagsInput v-model="tagsVal">
                  <TagsInputItem v-for="item in tagsVal" :key="item" :value="item">
                    <TagsInputItemText />
                    <TagsInputItemDelete />
                  </TagsInputItem>
                  <TagsInputInput placeholder="输入后回车添加…" />
                </TagsInput>
              </div>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>ColorField</template>
            <UiColorField
              :hue="240"
              :saturation="colorSat"
              :lightness="colorLight"
              label="Accent color"
              saturation-label="Saturation"
              lightness-label="Lightness"
              @update:saturation="colorSat = $event"
              @update:lightness="colorLight = $event"
            />
          </UiIslandCard>
        </div>

        <!-- =================== 4. Overlays & Feedback =================== -->
        <div v-else-if="activeCategory === 'overlays'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided>
            <template #header>Dialog / AlertDialog / Drawer / Sheet</template>
            <div class="flex flex-wrap gap-2.5">
              <Dialog>
                <DialogTrigger as-child>
                  <UiButton size="sm" variant="outline">Dialog</UiButton>
                </DialogTrigger>
                <DialogContent class="sm:max-w-[420px]">
                  <DialogHeader>
                    <DialogTitle>Dialog 标题</DialogTitle>
                    <DialogDescription>基于 reka-ui 的单色模态对话框。</DialogDescription>
                  </DialogHeader>
                  <div class="py-2 text-xs text-[var(--text-secondary)]">按 Esc 或点击遮罩关闭。</div>
                  <DialogFooter><UiButton size="sm">确认</UiButton></DialogFooter>
                </DialogContent>
              </Dialog>

              <AlertDialog>
                <AlertDialogTrigger as-child>
                  <UiButton size="sm" variant="outline">AlertDialog</UiButton>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>确认删除？</AlertDialogTitle>
                    <AlertDialogDescription>此操作不可撤销。</AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>取消</AlertDialogCancel>
                    <AlertDialogAction>继续</AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>

              <Drawer>
                <DrawerTrigger as-child>
                  <UiButton size="sm" variant="outline">Drawer</UiButton>
                </DrawerTrigger>
                <DrawerContent>
                  <div class="mx-auto w-full max-w-sm">
                    <DrawerHeader>
                      <DrawerTitle>Drawer 抽屉</DrawerTitle>
                      <DrawerDescription>基于 reka-ui DrawerRoot 的底部面板。</DrawerDescription>
                    </DrawerHeader>
                    <DrawerFooter>
                      <DrawerClose as-child>
                        <UiButton size="sm" variant="outline">关闭</UiButton>
                      </DrawerClose>
                    </DrawerFooter>
                  </div>
                </DrawerContent>
              </Drawer>

              <UiButton size="sm" variant="outline" @click="sheetOpen = true">UiSheet（右侧）</UiButton>
              <UiSheet v-model:open="sheetOpen">
                <div class="space-y-3">
                  <h4 class="text-base font-semibold">面板属性</h4>
                  <p class="text-xs text-[var(--text-secondary)]">现有单文件 UiSheet 原语，保持向后兼容。</p>
                </div>
              </UiSheet>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Popover / HoverCard / Tooltip / DropdownMenu</template>
            <div class="flex flex-wrap gap-2.5">
              <UiPopover v-model:open="popOpen" class="w-60">
                <template #trigger>
                  <UiButton size="sm" variant="outline">Popover</UiButton>
                </template>
                <div class="space-y-2 text-xs">
                  <div class="font-medium">画布设置</div>
                  <div class="flex items-center justify-between text-[var(--text-muted)]">
                    <span>网格吸附</span><UiSwitch v-model="checkboxVal" />
                  </div>
                </div>
              </UiPopover>

              <HoverCard>
                <HoverCardTrigger as-child>
                  <UiButton size="sm" variant="ghost">HoverCard</UiButton>
                </HoverCardTrigger>
                <HoverCardContent class="w-64">
                  <div class="flex items-center gap-3">
                    <Avatar>
                      <AvatarImage src="https://github.com/shadcn.png" alt="Avatar" />
                      <AvatarFallback>TD</AvatarFallback>
                    </Avatar>
                    <div>
                      <div class="text-xs font-semibold">TinadecUI</div>
                      <div class="text-[11px] text-[var(--text-muted)]">Monochrome Zinc</div>
                    </div>
                  </div>
                </HoverCardContent>
              </HoverCard>

              <UiTooltip :content="tooltipVal || '悬停提示文案'">
                <UiButton size="sm" variant="outline" @click="tooltipVal = '文案已更新'">Tooltip</UiButton>
              </UiTooltip>

              <UiDropdownMenu v-model:open="ddOpen">
                <template #trigger>
                  <UiButton size="sm" variant="secondary">DropdownMenu</UiButton>
                </template>
                <div class="flex flex-col p-1">
                  <button class="rounded px-2.5 py-1.5 text-left text-xs hover:bg-[var(--surface-hover)]">重命名</button>
                  <button class="rounded px-2.5 py-1.5 text-left text-xs hover:bg-[var(--surface-hover)]">复制链接</button>
                  <UiSeparator class="my-1" />
                  <button class="rounded px-2.5 py-1.5 text-left text-xs text-[var(--text-error)] hover:bg-[var(--surface-hover)]">删除</button>
                </div>
              </UiDropdownMenu>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Alert &amp; Sonner Toast</template>
            <div class="space-y-3">
              <div class="flex flex-wrap gap-2">
                <UiButton size="xs" variant="outline" @click="toast.success('操作成功', { description: 'Monochrome Zinc Sonner 实色提示条' })">成功 Toast</UiButton>
                <UiButton size="xs" variant="outline" @click="toast.error('配额不足', { description: '请检查令牌余额后重试' })">错误 Toast</UiButton>
              </div>
              <UiAlert variant="default">
                <div class="text-xs">
                  <div class="font-medium">Agentic Research</div>
                  <div class="text-[var(--text-secondary)]">有 3 个子代理正在协作运行。</div>
                </div>
              </UiAlert>
              <UiAlert variant="destructive">
                <div class="text-xs">
                  <div class="font-medium">令牌配额不足</div>
                  <div class="text-[var(--text-error)]">请前往设置扩容后再试。</div>
                </div>
              </UiAlert>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Progress / Skeleton / Spinner</template>
            <div class="space-y-4">
              <div>
                <div class="mb-1.5 flex justify-between text-xs text-[var(--text-muted)]">
                  <span>任务执行进度</span><span class="tabular-nums">{{ progressVal }}%</span>
                </div>
                <UiProgress :model-value="progressVal" />
              </div>
              <div class="flex items-center gap-3">
                <UiSkeleton class="size-9 rounded-full" />
                <div class="flex-1 space-y-1.5">
                  <UiSkeleton class="h-3 w-3/4" />
                  <UiSkeleton class="h-3 w-1/2" />
                </div>
                <Spinner class="size-4 text-[var(--text-secondary)]" />
              </div>
            </div>
          </UiIslandCard>
        </div>

        <!-- =================== 5. Navigation & Layout =================== -->
        <div v-else-if="activeCategory === 'navigation'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided>
            <template #header>Tabs</template>
            <UiTabs v-model="tabVal" class="w-full">
              <template #default="{ activeTab, setTab }">
                <button
                  v-for="t in ['workbench', 'market', 'agents']"
                  :key="t"
                  class="px-3 py-1.5 text-xs font-medium transition-colors"
                  :class="activeTab === t ? 'text-[var(--text-primary)]' : 'text-[var(--text-muted)]'"
                  :data-state="activeTab === t ? 'active' : 'inactive'"
                  @click="setTab(t)"
                >
                  {{ { workbench: '工作台', market: '市场', agents: '智能体' }[t] }}
                </button>
              </template>
              <template #content="{ activeTab }">
                <div class="rounded-[var(--radius-control-md,8px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] p-3 text-xs text-[var(--text-secondary)]">
                  当前面板：{{ { workbench: '任务编排与面板停靠', market: '组件与智能体市场', agents: '多代理协同与治理' }[activeTab] }}
                </div>
              </template>
            </UiTabs>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Accordion &amp; Collapsible</template>
            <Accordion type="single" collapsible class="w-full">
              <AccordionItem value="item-1">
                <AccordionTrigger class="py-2 text-xs">为什么采用岛屿卡片结构？</AccordionTrigger>
                <AccordionContent class="text-xs text-[var(--text-secondary)]">
                  侧栏与功能区悬浮成岛，中间主画布保持沉浸无边框，靠间距而非重分割线拉开层次。
                </AccordionContent>
              </AccordionItem>
              <AccordionItem value="item-2">
                <AccordionTrigger class="py-2 text-xs">支持双主题吗？</AccordionTrigger>
                <AccordionContent class="text-xs text-[var(--text-secondary)]">
                  全部组件消费同一套 Light / Dark Monochrome Zinc CSS 变量。
                </AccordionContent>
              </AccordionItem>
            </Accordion>
            <div class="mt-3">
              <UiCollapsible v-model:open="collapsibleOpen">
                <template #trigger>
                  <UiButton size="xs" variant="outline">{{ collapsibleOpen ? '收起大纲' : '展开大纲' }}</UiButton>
                </template>
                <div class="mt-2 rounded-[var(--radius-control,6px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] p-2.5 text-xs text-[var(--text-secondary)]">
                  顶部导航 · 左侧分类岛 · 右侧画布
                </div>
              </UiCollapsible>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Menubar / Breadcrumb / Pagination</template>
            <div class="space-y-4">
              <UiMenubar class="w-fit">
                <UiButton variant="ghost" size="xs">文件</UiButton>
                <UiButton variant="ghost" size="xs">编辑</UiButton>
                <UiButton variant="ghost" size="xs">视图</UiButton>
                <UiButton variant="ghost" size="xs">帮助</UiButton>
              </UiMenubar>
              <UiBreadcrumb>
                <a class="hover:text-[var(--text-brand)]" href="#">工作台</a>
                <span class="opacity-50">/</span>
                <a class="hover:text-[var(--text-brand)]" href="#">TinadecUI</a>
                <span class="opacity-50">/</span>
                <span class="text-[var(--text-primary)]">组件库</span>
              </UiBreadcrumb>
              <UiPagination>
                <li><UiButton variant="outline" size="xs">上一页</UiButton></li>
                <li><UiButton variant="default" size="xs">1</UiButton></li>
                <li><UiButton variant="ghost" size="xs">2</UiButton></li>
                <li><UiButton variant="ghost" size="xs">3</UiButton></li>
                <li><UiButton variant="outline" size="xs">下一页</UiButton></li>
              </UiPagination>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Command &amp; ScrollArea</template>
            <div class="space-y-3">
              <UiCommand class="border border-[var(--border-muted)]">
                <button class="flex w-full items-center gap-2.5 px-3 py-2 text-left text-xs hover:bg-[var(--surface-hover)]">新建工作区</button>
                <button class="flex w-full items-center gap-2.5 px-3 py-2 text-left text-xs hover:bg-[var(--surface-hover)]">切换主题</button>
              </UiCommand>
              <UiScrollArea class="h-24 rounded-[var(--radius-control,6px)] border border-[var(--border-muted)] bg-[var(--surface-raised)]">
                <div class="space-y-1.5 p-2.5 text-xs text-[var(--text-secondary)]">
                  <p v-for="n in 8" :key="n">日志 #{{ n }}：岛屿面板就绪，状态正常。</p>
                </div>
              </UiScrollArea>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided class="md:col-span-2">
            <template #header>Stepper</template>
            <Stepper class="flex w-full items-start gap-2 py-2">
              <StepperItem :step="1" class="relative flex w-full flex-col items-center justify-center">
                <StepperSeparator class="absolute left-[calc(50%+20px)] right-[calc(-50%+10px)] top-5 block h-0.5 shrink-0 rounded-full bg-[var(--border-muted)]" />
                <StepperTrigger><StepperIndicator>1</StepperIndicator></StepperTrigger>
                <div class="mt-1 text-center">
                  <StepperTitle class="text-xs">盘点缺口</StepperTitle>
                  <StepperDescription class="text-[11px]">32 个组件</StepperDescription>
                </div>
              </StepperItem>
              <StepperItem :step="2" class="relative flex w-full flex-col items-center justify-center">
                <StepperSeparator class="absolute left-[calc(50%+20px)] right-[calc(-50%+10px)] top-5 block h-0.5 shrink-0 rounded-full bg-[var(--border-muted)]" />
                <StepperTrigger><StepperIndicator>2</StepperIndicator></StepperTrigger>
                <div class="mt-1 text-center">
                  <StepperTitle class="text-xs">移植与对齐</StepperTitle>
                  <StepperDescription class="text-[11px]">Monochrome Zinc</StepperDescription>
                </div>
              </StepperItem>
              <StepperItem :step="3" class="relative flex w-full flex-col items-center justify-center">
                <StepperTrigger><StepperIndicator>3</StepperIndicator></StepperTrigger>
                <div class="mt-1 text-center">
                  <StepperTitle class="text-xs">同步 MyGo</StepperTitle>
                  <StepperDescription class="text-[11px]">纯 Go 原生端</StepperDescription>
                </div>
              </StepperItem>
            </Stepper>
          </UiIslandCard>
        </div>

        <!-- =================== 6. Display & Media =================== -->
        <div v-else-if="activeCategory === 'display'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided>
            <template #header>Avatar（复合新版本 &amp; UiAvatar）</template>
            <div class="space-y-3">
              <div class="flex items-center gap-3">
                <Avatar><AvatarImage src="https://github.com/shadcn.png" alt="TD" /><AvatarFallback>TD</AvatarFallback></Avatar>
                <Avatar><AvatarFallback>UI</AvatarFallback></Avatar>
                <Avatar><AvatarFallback>ZN</AvatarFallback></Avatar>
                <UiAvatar class="items-center justify-center bg-[var(--surface-selected)] text-xs font-medium text-[var(--text-primary)]">UI</UiAvatar>
              </div>
              <p class="text-[11px] text-[var(--text-muted)]">前三个为新移植的 reka-ui 复合 Avatar（内置居中与 fallback），第四个为保留兼容的旧版 UiAvatar（本身不含 items-center justify-center，此处 Demo 显式补了居中类）。</p>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Badge &amp; Kbd</template>
            <div class="space-y-3">
              <div class="flex flex-wrap gap-2">
                <UiBadge>Default</UiBadge>
                <UiBadge variant="secondary">Secondary</UiBadge>
                <UiBadge variant="destructive">Destructive</UiBadge>
                <UiBadge variant="outline">Outline</UiBadge>
              </div>
              <div class="flex items-center gap-2 text-xs text-[var(--text-secondary)]">
                打开命令面板：<KbdGroup><Kbd>Ctrl</Kbd><Kbd>K</Kbd></KbdGroup>
              </div>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Item &amp; Empty</template>
            <div class="space-y-3">
              <ItemGroup>
                <Item variant="outline" size="sm">
                  <ItemContent>
                    <ItemTitle>Design Tokens</ItemTitle>
                    <ItemDescription>Light / Dark 变量实时联动。</ItemDescription>
                  </ItemContent>
                </Item>
              </ItemGroup>
              <Empty class="py-4">
                <EmptyHeader>
                  <EmptyMedia variant="icon"><FolderOpen class="size-4" /></EmptyMedia>
                  <EmptyTitle class="text-xs">暂无数据</EmptyTitle>
                  <EmptyDescription class="text-[11px]">拖入文件或点击新建开始。</EmptyDescription>
                </EmptyHeader>
              </Empty>
            </div>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>AspectRatio</template>
            <AspectRatio :ratio="16 / 6" class="flex items-center justify-center rounded-[var(--radius-control-md,8px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] text-xs text-[var(--text-muted)]">
              16 : 6 AspectRatio Container
            </AspectRatio>
          </UiIslandCard>

          <UiIslandCard variant="section" divided class="md:col-span-2">
            <template #header>Table</template>
            <UiTable class="rounded-[var(--radius-control-md,8px)] border border-[var(--border-muted)]">
              <thead class="bg-[var(--surface-raised)] text-left text-xs text-[var(--text-muted)]">
                <tr>
                  <th class="px-4 py-2 font-medium">任务</th>
                  <th class="px-4 py-2 font-medium">代理</th>
                  <th class="px-4 py-2 font-medium">状态</th>
                </tr>
              </thead>
              <tbody class="text-xs">
                <tr class="border-t border-[var(--border-muted)]">
                  <td class="px-4 py-2">检索论文库</td><td class="px-4 py-2">Researcher</td>
                  <td class="px-4 py-2"><UiBadge variant="secondary">进行中</UiBadge></td>
                </tr>
                <tr class="border-t border-[var(--border-muted)]">
                  <td class="px-4 py-2">归纳结论</td><td class="px-4 py-2">Synthesizer</td>
                  <td class="px-4 py-2"><UiBadge variant="default">已完成</UiBadge></td>
                </tr>
                <tr class="border-t border-[var(--border-muted)]">
                  <td class="px-4 py-2">生成报告</td><td class="px-4 py-2">Writer</td>
                  <td class="px-4 py-2"><UiBadge variant="destructive">失败</UiBadge></td>
                </tr>
              </tbody>
            </UiTable>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Calendar</template>
            <UiCalendar class="rounded-[var(--radius-control-md,8px)] border border-[var(--border-muted)] bg-[var(--surface-raised)] p-2">
              <div class="grid grid-cols-7 gap-1 text-center text-xs">
                <div v-for="d in ['一','二','三','四','五','六','日']" :key="d" class="py-1 text-[var(--text-muted)]">{{ d }}</div>
                <div v-for="d in 28" :key="d" class="rounded py-1 tabular-nums" :class="d === 16 ? 'bg-[var(--primary)] text-[var(--primary-foreground)]' : 'hover:bg-[var(--surface-hover)]'">
                  {{ d }}
                </div>
              </div>
            </UiCalendar>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Chart</template>
            <UiChart class="p-2">
              <div class="flex h-36 items-end gap-2">
                <div
                  v-for="(h, i) in [30, 55, 40, 72, 62, 88, 45]"
                  :key="i"
                  class="flex-1 rounded-t"
                  :class="i === 5 ? 'bg-[var(--accent-brand)]' : 'bg-[var(--accent-soft)]'"
                  :style="{ height: h + '%' }"
                />
              </div>
              <div class="mt-2 text-center text-[11px] text-[var(--text-muted)]">过去 7 日任务量</div>
            </UiChart>
          </UiIslandCard>
        </div>

        <!-- =================== 7. AI & Code =================== -->
        <div v-else-if="activeCategory === 'ai'" class="grid gap-4 md:grid-cols-2">
          <UiIslandCard variant="section" divided>
            <template #header>CodeBlock</template>
            <CodeBlock class="rounded-[var(--radius-control,6px)]">
              <CodeBlockHeader>
                <CodeBlockTitle class="flex items-center gap-1.5 text-xs">
                  <Terminal class="size-3.5" /> example.ts
                </CodeBlockTitle>
                <CodeBlockCopyButton :value="demoCode" />
              </CodeBlockHeader>
              <CodeBlockContent class="text-xs text-[var(--text-primary)]">{{ demoCode }}</CodeBlockContent>
            </CodeBlock>
          </UiIslandCard>

          <UiIslandCard variant="section" divided>
            <template #header>Trace（AI 工具执行轨迹）</template>
            <Trace>
              <TraceCollapsible v-model:open="traceOpen">
                <TraceCollapsibleTrigger>
                  <TraceIcon><Terminal class="size-3.5" /></TraceIcon>
                  <TraceTitle>Analyzed repository structure</TraceTitle>
                </TraceCollapsibleTrigger>
                <TraceCollapsibleContent>
                  <TraceLine>
                    <TraceDescription>Found 35 Ui* primitives &amp; 40 compound families.</TraceDescription>
                  </TraceLine>
                  <TraceLine>
                    <TraceDescription>All 225 unit tests passing.</TraceDescription>
                  </TraceLine>
                </TraceCollapsibleContent>
              </TraceCollapsible>
            </Trace>
          </UiIslandCard>

          <UiIslandCard variant="section" divided class="md:col-span-2">
            <template #header>Conversation Primitives（Message / Bubble / Marker）</template>
            <div class="space-y-3">
              <Marker variant="separator">
                <MarkerContent>今天 · 11:25</MarkerContent>
              </Marker>
              <Message align="end">
                <MessageContent>
                  <Bubble variant="tinted">
                    <BubbleContent>左侧切分类、右侧用岛屿卡片展示，结构清晰多了！</BubbleContent>
                  </Bubble>
                </MessageContent>
              </Message>
              <Message>
                <MessageContent>
                  <MessageHeader>Tinadec Assistant</MessageHeader>
                  <Bubble variant="ghost">
                    <BubbleContent>已重构为悬浮岛壳层 + 可搜索分类侧边栏，所有组件均使用统一的纯黑白 Zinc Token。</BubbleContent>
                  </Bubble>
                </MessageContent>
              </Message>
            </div>
          </UiIslandCard>
        </div>
      </main>
    </div>

    <Toaster />
  </div>
</template>

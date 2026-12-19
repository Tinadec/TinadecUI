# @tinadec/ui（Vue 版本）

Tinadec 家族统一的纯黑白单色（Monochrome Zinc）UI 设计规范与 Vue 组件原语库，与 `TinadecOffice` 最新视觉体系保持同步。跨端总览见仓库根目录 [`README.md`](../README.md)。

## 技术栈

| 项 | 版本/说明 |
| --- | --- |
| Vue | `3.6.0-rc.17`（含 Vapor SFC 运行时） |
| 样式 | Tailwind CSS v4（`@tailwindcss/vite`） |
| 视觉规范 | 纯黑白单色 Zinc 体系 + 岛屿卡片与发丝边界（详见 [`../design.md`](../design.md)） |
| 组件模式 | shadcn 风格（`class-variance-authority` + `clsx` + `tailwind-merge` + `reka-ui`） |
| 图标 | `@lucide/vue` |
| 国际化 | `vue-i18n`（`background-preview` 依赖） |
| 字体 | `@fontsource-variable/geist`、`@fontsource-variable/geist-mono` |

> `.npmrc` 需保留 `legacy-peer-deps=true`：`@lucide/vue` 的 peer `vue>=3.0.1`
> 在 npm 严格规则下不匹配 prerelease `3.6.0-rc.17`。

## 包结构

```text
vue/
├── src/
│   ├── index.ts                 # 入口：engine + components
│   ├── components/
│   │   ├── index.ts             # useUie + ui primitives
│   │   ├── useUie.ts            # useUie / ui() 工程辅助（干净，可独立使用）
│   │   └── ui/                  # 35 个 Ui* 原语 + 7 组会话原语（attachment/bubble/collapsible/marker/message/message-scroller/spinner）+ ui-transition.ts（自包含）
│   ├── engine/                  # 布局引擎（TinadecUIE）+ 空间画布协作引擎（spatial / spatialDocument / spatialFractionalIndex / spatialLayout / spatialRouting / spatialSmartGuides）
│   ├── lib/
│   │   ├── utils.ts             # cn()
│   │   ├── dropdownPlacement.ts # 下拉菜单视口翻转定位（UiSelectField 依赖）
│   │   └── vue-shim.ts          # Vue 3.6 双运行时 shim（Vapor + 经典）
│   ├── styles/
│   │   ├── tokens.css           # 双层纯黑白单色设计 Token（shadcn + Tinadec 语义）
│   │   └── fonts.css            # Geist 字体入口
│   ├── assets/                  # 静态资源（Tinadec Logo / Calligraphy）
│   └── types/background.ts      # 背景设置类型（background-preview 依赖）
└── demo/                        # 交互式画廊（自带 Vite，端口 5191）
```

## 原语清单（35 个基础原语 + 7 组会话原语）

**基础原语（35 个）**：
`alert, avatar, background-preview, badge, breadcrumb, button, calendar, card, chart,
checkbox, collapsible, color-field, command, dropdown-menu, info-tip, input, island-card, label,
menubar, pagination, popover, progress, scroll-area, select, select-field, separator,
sheet, skeleton, switch, table, tabs, textarea, toggle, toggle-group, tooltip`

**会话原语（7 组，基于 `reka-ui` + `cva` + `conversation-primitives.css`）**：
`attachment, bubble, collapsible, marker, message, message-scroller, spinner`

- **同步自 `TinadecOffice`（v0.2.0 / 2026-12-10）**：包含最新黑白单色按钮/控件高度（26/30/34/40px）、`UiTransition` 过渡封装、`UiIslandCard`、`UiSelectField`、`UiColorField`、`UiInfoTip`，全套对话会话原语，以及纯 TS 的 UIE 布局与空间画布多人协作引擎（`SpatialMultiplayerDocument`、`spatialFractionalIndex`、`spatialLayout`、`spatialRouting`、`spatialSmartGuides`）。
- **排除（2 个桌面强耦合组件）**：`panel-style-control.vue`、`UpdateReminderIsland.vue`。
- `@/lib/utils` 与 `@/lib/dropdownPlacement` 在独立包中已改写为相对路径；3 处 `@/i18n` 文案已改写为独立兜底字符串。

## 消费方式（官网 / demo）

`package.json` 以 `file:` 引用本地 `vue/` 目录：

```json
"dependencies": { "@tinadec/ui": "file:../TinadecUI/vue" }
```

Vite 需把 `vue` 指到包的 shim，并显式解析双运行时：

```ts
resolve: {
  alias: {
    vue: path.resolve(UI_ROOT, 'src/lib/vue-shim.ts'),
    '@vue/reactivity': path.resolve(uiRoot, 'node_modules/@vue/reactivity/dist/reactivity.esm-bundler.js'),
    '@vue/runtime-dom': path.resolve(uiRoot, 'node_modules/@vue/runtime-dom/dist/runtime-dom.esm-bundler.js'),
    '@vue/runtime-vapor': path.resolve(uiRoot, 'node_modules/@vue/runtime-vapor/dist/runtime-vapor.esm-bundler.js'),
  },
  dedupe: ['vue', '@vue/reactivity', '@vue/runtime-dom', '@vue/runtime-vapor'],
}
```

入口挂载 `vaporInteropPlugin`：

```ts
import { createApp } from 'vue'
import * as Vue from 'vue'
const plugin = (Vue as any).vaporInteropPlugin
const app = createApp(App)
if (plugin) app.use(plugin)
```

样式（Tailwind v4）需显式收集包内类：

```css
@import "tailwindcss";
@import "@tinadec/ui/styles/fonts.css";
@import "@tinadec/ui/styles/tokens.css";
@source "../node_modules/@tinadec/ui/src";
```

## 运行与验证

```bash
# 组件库依赖与单测
cd TinadecUI/vue && npm install
npm test

# 画廊（dev / build）
cd TinadecUI/vue/demo && npm install
npm run dev      # http://localhost:5191
npm run build
```

## 设计规范

见 [`../design.md`](../design.md)。

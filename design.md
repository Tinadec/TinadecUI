# TinadecUI — Design 规范（纯黑白单色 Zinc 体系）

本文描述 TinadecUI（`vue/` 与 `mygo/`）的最新设计规范、Token 体系与组件约定，**已与 `TinadecOffice`（`apps/desktop/src/styles.css`、`apps/desktop/DESIGN.md`、`docs/uie-visual-layer-spec.md`）保持同步**。Vue 端 Token 集中在 `vue/src/styles/tokens.css`（可在 `vue/demo` 画廊中实时查看并切换亮/暗主题），Go 端 Token 集中在 `mygo/tokens.go`。

---

## 1. 氛围与核心原则

TinadecUI 是一套**安静、克制、精准的技术指挥面**，遵循 **纯黑白中性 Zinc 单色体系（Monochrome Zinc）**：

- **无多余装饰色**：彻底移除旧版青绿（Teal）主色；默认主色严格使用黑白高对比（Light 炭黑 `#18181b` + 白字；Dark 纯白 `#fafafa` + 黑字）。
- **状态色与主色严格分离**：`Success / Warning / Danger / Info` 保持独立语义色，绝不随强调色变化；任何状态颜色都必须配文字或图标，不能仅靠颜色表意。
- **层次靠灰度微移 + 发丝边界**：不用厚重黑影，靠 `--bg-*` / `--surface-*` 灰度台阶、1px `--border-card` 发丝边界和极轻内高光区分层次。

---

## 2. 双层 Token 体系

Token 分两层，全部以 CSS 变量定义于 `vue/src/styles/tokens.css`（Go 端对应 `mygo/tokens.go`）：

1. **shadcn 基础层**（`--background` `--foreground` `--primary` `--secondary` `--muted` `--border` `--ring` `--radius` …）——通过 `@theme inline` 映射给 Tailwind v4 工具类。
2. **Tinadec 语义层**（`--bg-*` `--surface-*` `--text-*` `--accent-*` `--border-*` `--shadow-*` `--control-height-*` `--radius-*` `--material-*`）——原语内部优先消费 `--surface-*` 与语义变量，禁止硬编码私有色值。

### 2.1 纯黑白单色映射表（Light / Dark）

| 语义变量 | Light（默认） | Dark（`.dark` / `[data-theme="dark"]`） | 用途 |
| --- | --- | --- | --- |
| `--background` / `--bg-primary` | `#ffffff` | `#09090b` | 最深应用画布 |
| `--bg-secondary` / `--surface-section` | `#fafafa` | `#111113` | 导航与岛屿区块 |
| `--bg-tertiary` / `--surface-raised` | `#f4f4f5` | `#18181b` | 抬升卡片、紧凑控件 |
| `--bg-hover` / `--surface-hover` | `#f4f4f5` | `#27272a` | 悬停反馈 |
| `--bg-selected` / `--surface-selected` | `#f4f4f5` | `#27272a` | 选中项 / 当前 Tab |
| `--primary` / `--accent-primary` | `#18181b` | `#fafafa` | 主按钮、选中态、焦点环 |
| `--primary-foreground` / `--text-on-primary` | `#ffffff` | `#09090b` | 主按钮前景色 |
| `--bg-primary-button-hover` | `#27272a` | `#e4e4e7` | 主按钮悬停底色 |
| `--text-primary` / `--foreground` | `#09090b` | `#fafafa` | 标题与主正文 |
| `--text-secondary` | `#52525b` | `#a1a1aa` | 次级辅助文案 |
| `--text-muted` / `--muted-foreground` | `#71717a` | `#71717a` / `#a1a1aa` | 元数据、禁用态 |
| `--border-default` | `#d4d4d8` | `#27272a` | 控件与面板边界 |
| `--border-muted` | `#e4e4e7` | `rgba(255, 255, 255, 0.08)` | 内部分割线 |
| `--border-card` | `rgba(0, 0, 0, 0.08)` | `rgba(255, 255, 255, 0.07)` | 岛屿/卡片发丝边框 |
| `--border-card-active` | `rgba(0, 0, 0, 0.12)` | `rgba(255, 255, 255, 0.11)` | 活跃卡片边框 |
| `--accent-success` | `#1a7f37` | `#3fb950` | 就绪 / 批准（独立语义绿） |
| `--accent-warning` | `#9a6700` | `#d29922` | 降级 / 注意 |
| `--accent-danger` / `--destructive` | `#cf222e` | `#f85149` | 错误 / 破坏性操作 |
| `--accent-info` | `#4a9eff` | `#1c6fd0` | 信息提示 |
| `--accent-soft` | `rgba(24, 24, 27, 0.08)` | `rgba(250, 250, 250, 0.09)` | 极浅单色底洗 |

### 2.2 Surface 与材质分层铁律

- 组件内部表面必须使用 `--surface-canvas` / `--surface-chrome` / `--surface-section` / `--surface-raised` / `--surface-hover` / `--surface-selected` / `--surface-input` / `--surface-button`，**避免直接硬写 `--bg-*`**，以便无缝跟随宿主应用的 `opaque` / `translucent` / `blur` 材质切换。
- **岛屿（Island）vs 沉浸式画布（Immersive）**：
  - 侧栏与右侧功能面板采用**卡片式悬浮岛**：`background: var(--surface-section)`、`1px solid var(--border-card)`、`border-radius: var(--radius-island)`（12px）、`box-shadow: var(--shadow-card-subtle)`。
  - 中间主对话/沉浸画布完全透明（`background: transparent`，无边框无圆角无阴影），通过间隙而非分割线隔开岛屿。

---

## 3. 几何、间距与圆角

- **基准栅格**：`4px`（紧凑 `8px`、控件 `12px`、分组 `16px`、主区隔 `24px`）。
- **统一控件高度**：
  - `--control-height-xs: 26px`
  - `--control-height-sm: 30px`
  - `--control-height-md: 34px`（默认）
  - `--control-height-lg: 40px`
- **统一圆角体系**（`--radius: 8px`）：
  - `--radius-control: 6px`（按钮、输入框、紧凑控件）
  - `--radius-control-md: 8px`（大号控件、下拉菜单）
  - `--radius-card: 10px`（卡片、重复资源项）
  - `--radius-island: 12px`（顶层悬浮岛面板，`UiIslandCard`）
  - `999px`（Pill）仅用于状态与计数徽标。
- **焦点环**：`--focus-ring-width: 2px`、`--focus-ring-offset: 2px`、`--focus-ring-color: var(--accent-primary)`。

---

## 4. 排版与字体

| 层级 | 字号 | 字重 | 行高 | 用途 |
| --- | --- | --- | --- | --- |
| Page title | `24px` | `600` | `1.2` | 页面/设置中心主标题 |
| Section title | `15px` | `600` | `1.3` | 分组与资源区标题 |
| Body | `13px` | `400` | `1.5` | 应用默认正文 |
| Compact | `12px` | `400 / 500` | `1.45` | 辅助文案与控件标签 |
| Metadata | `11px` | `500` | `1.4` | ID、路由、时间、状态明细 |
| Metric | `18px` | `600` | `1.1` | 关键数值与概览计数 |

- 主字体：**Geist Variable**（`@fontsource-variable/geist`），回退系统无衬线字体；
- 等宽字体：**Geist Mono Variable**（`@fontsource-variable/geist-mono`）；
- 计数与时间统一使用等宽数字（`tabular-nums`）；字距保持 `0`，层次由字重、字号与明度拉开。

---

## 5. 动效预算

| 级别 | 时长 | 缓动 | 用途 |
| --- | --- | --- | --- |
| Micro | `120ms` | `cubic-bezier(0.2, 0, 0, 1)`（`--ease-snappy`） | 按压反馈（`active:scale-[0.985]`）、焦点与微交互 |
| Standard | `180ms` | `cubic-bezier(0.16, 1, 0.3, 1)`（`--ease-spring-soft`） | Tab、行态、详情与弹层显隐 |
| Page | `280ms` | `cubic-bezier(0.16, 1, 0.3, 1)` | 页面与路由过渡 |

- 仅对 `opacity` / `transform` / `color` / `background-color` 做必要过渡；
- 必须遵守 `@media (prefers-reduced-motion: reduce)` 关闭非必要动效；
- 保留对话流微动效：`.chat-shimmer`、`.chat-status-rise`、`.chat-collapse`、`.activity-glow-icon`。

---

## 6. 组件约定（34 个原语）

- **命名**：`Ui` + PascalCase（如 `UiButton`、`UiIslandCard`、`UiSelectField`、`UiColorField`、`UiDropdownMenu`）。
- **变体管理**：通过 `class-variance-authority`（`cva`）声明 `variant` / `size`，统一消费 `--control-height-*`、`--radius-control*`、`--surface-*` 与 `--bg-primary-button` Token。
- **弹层过渡**：下拉、Popover、Select、Sheet 统一通过 `UiTransition` 承载过渡动画。
- **跨技术栈同步约定（`mygo/`）**：本仓库内的 Go 原生实现（`github.com/Tinadec/TinadecUI/mygo`）直接映射本文第 2–5 节的纯黑白单色 Token、4px 栅格、控件高度/圆角常数与岛屿视觉规范，与 Vue 端保持完全一致的 Tinadec 视觉语言。

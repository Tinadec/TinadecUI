# `github.com/Tinadec/TinadecUI/mygo`（MyGo 版本）

- **Module Path**: `github.com/Tinadec/TinadecUI/mygo`
- **Go Package**: `package tinadecui`
- **Runtime**: Pure Go (`CGO_ENABLED=0`) on top of `github.com/egoist/mygo` (GPU-drawn native UI, zero WebView)
- **Design Source of Truth**: **TinadecOffice Pure Monochrome Zinc**（详见仓库根目录 [`../design.md`](../design.md)）

Business applications consume semantic tokens, Plan B shell primitives, surface materials, motion/focus helpers, and reusable widgets from `tinadecui` and must never hardcode raw color hex values, radii, or control chrome.

---

## 1. Design Tokens, Theme & Materials (`tokens.go`, `theme.go`, `material.go`, `color_extract.go`)

### 1.1 Pure Monochrome Zinc Color System

The default accent preset is `AccentZinc` (pure monochrome). Chromatic colors are reserved strictly for explicit semantic statuses (`Success`, `Warning`, `Danger`, `Info`) paired with text or icons.

| Token | Light (`LightTokens()`) | Dark (`DarkTokens()`) | Role |
| --- | --- | --- | --- |
| `Canvas` | `#ffffff` | `#09090b` | Deepest window background |
| `Panel` | `#fafafa` | `#111113` | Floating island containers |
| `Raised` | `#f4f4f5` | `#18181b` | Controls, cards, recessed surfaces |
| `Hover` | `#ececef` | `#27272a` | Interactive hover wash |
| `Selected` | `#e8e8ec` | `#27272a` | Active row, tab, or choice fill |
| `TextPrimary` | `#09090b` | `#fafafa` | Primary titles and body copy |
| `TextSecondary` | `#52525b` | `#b8b8c2` | Supporting descriptions |
| `TextMuted` | `#5c5c66` | `#a3a3ac` | Metadata, timestamps, secondary labels |
| `BorderDefault` | `#d4d4d8` | `#27272a` | Control and panel outlines |
| `BorderMuted` | `#e4e4e7` | `rgba(255,255,255,0.08)` | Hairline internal dividers |
| `BorderCard` | `rgba(0,0,0,0.08)` | `rgba(255,255,255,0.07)` | Floating island & card hairlines |
| `Accent` (`AccentZinc`) | `#18181b` | `#fafafa` | Primary CTA fill & active indicator |
| `AccentText` | `#ffffff` | `#09090b` | High-contrast label on `Accent` |
| `Success` | `#166534` | `#4ade80` | Healthy / installed / verified status |
| `Warning` | `#854d0e` | `#fbbf24` | Degraded / syncing / caution status |
| `Danger` / `DangerText` | `#ad1035` / `#ffffff` | `#fc7d90` / `#09090b` | Errors and destructive actions |
| `Info` | `#1d4ed8` | `#60a5fa` | Informational status badges |

All text and status foreground/background pairs are designed to meet WCAG 2.2 AA contrast (`>= 4.5:1`), verifiable via `ContrastRatio`.

### 1.2 Geometry, Spacing, Typography & Motion

- **Spacing Grid**: `Unit = 4`, helper `Space(n float32) float32` (`n * 4` DIPs).
- **Corner Radii**: `RadiusControl = 6`, `RadiusControlMD = 8`, `RadiusCard = 10`, `RadiusIsland = 12`, `RadiusPill = 999`.
- **Control Heights**: `HeightXS = 26`, `HeightSM = 30`, `HeightMD = 34`, `HeightLG = 40`.
- **Plan B Shell Defaults**: `NavRailWidth = 64`, `SubSidebarWidth = 228`, `InspectorWidth = 340`, `HeaderBarHeight = 48`.
- **Typography Scale (`TypeScale`)**: `FontPageTitle = 24`, `FontSection = 15`, `FontBody = 13`, `FontCompact = 12`, `FontMeta = 11`, `FontMetric = 18`.
- **Surface Materials (`material.go`)**: `SurfaceMaterial` (`ParseSurfaceMaterial`), `SurfaceRole`, `MaterialFor`, `ApplySurfaceMaterial` (independent of OS window vibrancy, powered by `mygo/plugins/glass`).
- **Color Extraction (`color_extract.go`)**: `ExtractBrandSeed`, `ExtractBrandSeedFromBytes`, `DeriveSeedAccent`, `DominantAmbientColor`, `DominantAmbientColorFromBytes`, `AmbientHeaderGradient`.
- **Motion & Focus Transitions (`motion.go`, `focus.go`)**: `StageTransition`, `StageLayerTransition`, `StageLayerTransitionReactive`, `FocusStageView`, `FocusPairedIslandView`.

```go
tokens := tinadecui.TokensFor(mode, tinadecui.AccentZinc)
tinadecui.ApplyTheme(c, tokens)
```

---

## 2. Plan B Shell & Layout Primitives

- **`shell.go`**: `ShellState`, `Shell` — three-column floating island layout (`Rail`, `Sidebar`, `Main`, `Inspector`).
- **`rail.go`**: `NavRail`, `RailActionButton` — ultra-narrow (~64px) primary navigation island.
- **`sidebar.go`**: `SubSidebarState`, `SubSidebar`, `NavRow` — collapsible (~228px) secondary contextual sidebar.
- **`resize.go`**: `ResizeHandle`, `EffectiveWidths` — 12px hit-zone floating island edge resizing with capsule indicator.
- **`island.go`**: `Island`, `IslandWith`, `SectionCard`, `Divider`, `VerticalDivider`, `KeyValue`.
- **`inspector.go`**: `HeaderBar`, `SearchInput`, `InspectorPanel`, `OverviewReceipt`.

---

## 3. Reusable Widgets & Content Modules

- **`button.go`**: `Button`, `ButtonWith`, `IconButton` (`ButtonPrimary`, `ButtonSecondary`, `ButtonGhost`, `ButtonOutline`, `ButtonDanger`; `SizeSM`/`SizeMD`/`SizeLG`).
- **`card.go`**: `StoreCard`, `ResourceRow`.
- **`feed_card.go`**: `FeedCard`, `FeedCoverHeight` with monochrome/editorial cover presets.
- **`appstore.go`**: `SplitEditorialHero`, `HeroBannerCarousel`, `TagRibbon`, `MasonryGrid`, `EditorialAppCard`, `ScreenshotsCarousel` + geometry helpers (`SplitHeroIsWide`, `SplitHeroBannerHeight`, `SplitHeroWideColumns`, `SplitHeroNarrowBanner`, `MasonryColumnCount`, `DistributeMasonry`).
- **`lightbox.go`**: `ScreenshotItem`, `LightboxOverlay`.
- **`markdown.go`**: `ParseMarkdownBlocks`, `StripMarkdown`, `RichMarkdown`.
- **`article_editor.go`**: `ArticleMetrics`, `ComputeArticleMetrics`, `RichtextTheme`, `MarkdownTheme`, `MakeImageAttachment`, `HydrateMarkdownAttachments`, `InsertBlockImage`, `InsertMarkdownTable`, `RichArticleToolbar`, `FormatArticleMetricsStatus` (powered by `mygo/ui/markdown` & `mygo/ui/richtext`).
- **`badge.go`**: `StatusDot`, `Badge`, `CountBadge`, `TagPill`.
- **`tabs.go`**: `SegmentedTabs`, `SegmentedTabsControlled`.
- **`avatar.go`**: `Initials`, `Avatar`, `AvatarWith`.
- **`empty.go`**: `EmptyState`.
- **`controls.go`**: `Checkbox`, `Switch`, `RadioGroup`, `Radio`, `Slider`, `Progress`, `NumberField`, `Skeleton`.
- **`overlays.go`**: `Dialog`, `AlertDialog`, `Drawer` (`DrawerBottom`/`DrawerRight`/`DrawerLeft`/`DrawerTop`), `Popover`, `Tooltip`.
- **`toast.go`**: `ToastTone`, `ToastCard`, `ToastViewport`.
- **`inputs.go`**: `Kbd`, `KbdGroup`, `InputGroup`, `InputGroupAddon`, `ButtonGroup`, `PinInput`, `TagsInput`, `Field`.
- **`disclosure.go`**: `Accordion`, `AccordionItem`, `Collapsible`, `StepperStep`, `Stepper`.
- **`navigation.go`**: `Breadcrumb`, `Pagination`, `Alert`.
- **`display.go`**: `Item`, `DataTableColumn`, `DataTable`, `AvatarGroup`.
- **`ai_primitives.go`**: `CodeBlock`, `TraceStep`, `Trace`, `BubbleAlign`, `Bubble`, `Marker`.
- **`advanced.go`**: `ContextMenuItem`, `ContextMenu`, `Combobox`, `CommandItem`, `CommandPalette`, `RangeCalendar`, `Select`, `AspectBox`.
- **`icons.go`**: `ParseIcon` and built-in vector icons.

---

## 4. Usage & Verification

```powershell
$env:CGO_ENABLED = '0'
go vet ./...
go test -v ./...
go build ./...
```

When developing locally alongside a checkout of `github.com/egoist/mygo`, wire both modules via `go.work`:

```go
go 1.27.3

use (
	.
	../path/to/TinadecUI/mygo
	../path/to/mygo
)
```

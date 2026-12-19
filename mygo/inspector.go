package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InspectorPanelProps configures InspectorPanel, the contextual right-side detail island.
type InspectorPanelProps struct {
	Title    string
	Subtitle string
	Open     bool
	OpenFn   func() bool
	Width    float32
	WidthFn  func() float32
	// Resizing bypasses the SpringPanel open spring in standalone mode while
	// actively dragging so the panel tracks the pointer at 0ms latency.
	Resizing bool
	OnClose  func()
	Header   func()
	Footer   func()
	Body     func()
}

// InspectorPanel renders an expandable right-side floating island panel with a
// fixed header (title, subtitle, close button), scrollable body, and optional
// pinned footer action bar.
func InspectorPanel(c *ui.Context, props InspectorPanelProps) ui.Element {
	t := CurrentTokens(c)
	meta := currentShellMeta(c)
	fullW := props.Width
	if meta.inShellInspector && meta.inspectorWidth > 0 {
		fullW = meta.inspectorWidth
	}
	if fullW <= 0 {
		fullW = InspectorWidth
	}

	renderContent := func() {
		// Inspector header (no horizontal divider line; clean vertical breathing room)
		ui.Row().
			Style(
				style.Width(style.Fill),
				style.MinHeight(t.ScaledHeight(HeaderBarHeight+4)),
				style.Padding(Space(3), Space(4), Space(2)),
				style.Gap(Space(2)),
				style.Align(style.Center),
				style.Shrink(0),
			).
			Children(func() {
				ui.Column().
					Style(
						style.Grow(1),
						style.MinWidth(0),
						style.Gap(2),
					).
					Children(func() {
						if props.Title != "" {
							ui.Text(props.Title).
								Style(
									style.FontSize(t.Type.Section),
									style.FontWeight(style.Semibold),
									style.TextColor(t.TextPrimary),
									style.MaxLines(1),
								).
								ContentTransition(ui.ContentTransition{Animation: SpringStage})
						}
						if props.Subtitle != "" {
							ui.Text(props.Subtitle).
								Style(
									style.FontSize(t.Type.Meta),
									style.TextColor(t.TextMuted),
									style.MaxLines(1),
								).
								ContentTransition(ui.ContentTransition{Animation: SpringStage})
						}
					})
				if props.Header != nil {
					props.Header()
				}
				if props.OnClose != nil {
					IconButton(c, IconClose, "关闭检查器", props.OnClose)
				}
			})

		// Scrollable body
		ui.ScrollView().
			Style(
				style.Grow(1),
				style.Width(style.Fill),
				style.Padding(Space(2), Space(4), Space(4)),
				style.Gap(Space(3)),
			).
			Children(func() {
				if props.Body != nil {
					props.Body()
				}
			})

		// Optional pinned footer (separated cleanly by spacing, zero divider line)
		if props.Footer != nil {
			ui.Row().
				Style(
					style.Width(style.Fill),
					style.Padding(Space(3), Space(4)),
					style.Gap(Space(2)),
					style.Align(style.Center),
					style.Shrink(0),
				).
				Children(props.Footer)
		}
	}

	// Inside Shell's inspector slot, render full-width intact island.
	if meta.inShellInspector {
		if meta.inspectorWidthFn != nil || props.WidthFn != nil {
			getWidth := func() float32 {
				if meta.inspectorWidthFn != nil {
					if w := meta.inspectorWidthFn(); w > 0 {
						return w
					}
				}
				if props.WidthFn != nil {
					if w := props.WidthFn(); w > 0 {
						return w
					}
				}
				return fullW
			}
			panel := ui.Column().
				Style(
					style.Width(getWidth),
					style.Height(style.Fill),
					style.Shrink(0),
					style.Radius(RadiusIsland),
					style.Background(t.Panel),
					style.Overflow(style.Clip),
					ui.Animate(&MotionColors),
					islandElevationAttr(t),
				)
			ApplySurfaceMaterial(panel, t, SurfaceChrome)
			return panel.
				Children(renderContent)
		}
		panel := ui.Column().
			Style(
				style.Width(fullW),
				style.Height(style.Fill),
				style.Shrink(0),
				style.Radius(RadiusIsland),
				style.Background(t.Panel),
				style.Overflow(style.Clip),
				ui.Animate(&MotionColors),
				islandElevationAttr(t),
			)
		ApplySurfaceMaterial(panel, t, SurfaceChrome)
		return panel.
			Children(renderContent)
	}

	// Standalone reactive InspectorPanel
	if props.OpenFn != nil || props.WidthFn != nil {
		isOpen := func() bool {
			if props.OpenFn != nil {
				return props.OpenFn()
			}
			return props.Open
		}
		getWidth := func() float32 {
			if props.WidthFn != nil {
				if w := props.WidthFn(); w > 0 {
					return w
				}
			}
			return fullW
		}
		panel := ui.Box().
			Style(
				style.Height(style.Fill),
				style.Shrink(0),
				style.Overflow(style.Clip),
				style.Width(func() float32 {
					if !isOpen() {
						return 0
					}
					return getWidth()
				}),
				style.Radius(RadiusIsland),
				style.Background(t.Panel),
				ui.Animate(&ui.Transition{
					Animation: SpringPanel,
					Width:     true,
					Colors:    true,
					Shadow:    true,
				}),
				islandElevationAttr(t),
			)
		ApplySurfaceMaterial(panel, t, SurfaceChrome)
		return panel.
			Children(func() {
				ui.Column().
					Style(
						style.Width(getWidth),
						style.Height(style.Fill),
						style.Shrink(0),
					).
					Children(renderContent)
			})
	}

	// Standalone InspectorPanel
	if !props.Open {
		return ui.Box().
			Style(
				style.Height(style.Fill),
				style.Shrink(0),
				style.Overflow(style.Clip),
				style.Width(0),
				style.Padding(0),
			).
			IgnoreInput(true)
	}

	hostAttrs := []style.Attr{
		style.Height(style.Fill),
		style.Shrink(0),
		style.Overflow(style.Clip),
		style.Width(fullW),
		style.Radius(RadiusIsland),
		style.Background(t.Panel),
		ui.Animate(&MotionColors),
	}
	if fullW > 8 {
		hostAttrs = append(hostAttrs, islandElevationAttr(t))
	}

	return ui.Box().
		Style(hostAttrs...).
		Children(func() {
			ui.Column().
				Style(
					style.Width(fullW),
					style.Height(style.Fill),
					style.Shrink(0),
				).
				Children(renderContent)
		})
}

// ReceiptItem is one status/metric fact inside OverviewReceipt.
type ReceiptItem struct {
	Label  string
	Value  string
	Detail string
	Tone   Tone
	Icon   *ui.SVG
}

// OverviewReceipt renders a borderless floating TinadecOffice overview receipt bar
// on crisp Panel fill with native GPU soft shadows and airy whitespace columns.
func OverviewReceipt(c *ui.Context, items []ReceiptItem) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().
		Style(
			style.Width(style.Fill),
			style.Padding(Space(3)+2, Space(4)),
			style.Gap(Space(5)),
			style.Align(style.Center),
			style.Radius(RadiusCard),
			style.Background(t.Panel),
			ui.Animate(&MotionColors),
			cardElevationAttr(t, false, false),
		).
		Children(func() {
			for i, item := range items {
				fg, _, _ := t.ToneColors(item.Tone)
				if item.Tone == ToneNeutral {
					fg = t.TextPrimary
				}
				ui.Column().Key("receipt-"+itoa(i)+"-"+item.Label).
					Style(
						style.Grow(1),
						style.Basis(0),
						style.MinWidth(0),
						style.Gap(3),
					).
					Children(func() {
						ui.Row().
							Style(
								style.Gap(Space(1)+2),
								style.Align(style.Center),
							).
							Children(func() {
								if item.Icon != nil {
									iconSz := t.ScaledHeight(14)
									ui.Icon(item.Icon).Style(
										style.Width(iconSz),
										style.Height(iconSz),
										style.TextColor(fg),
										style.Shrink(0),
									)
								} else {
									StatusDot(c, item.Tone)
								}
								ui.Text(item.Label).Style(
									style.FontSize(t.Type.Meta),
									style.FontWeight(style.Medium),
									style.TextColor(t.TextMuted),
									style.MaxLines(1),
								)
							})
						ui.Row().
							Style(
								style.Width(style.Fill),
								style.MinWidth(0),
								style.Gap(Space(2)),
								style.Align(style.Center),
							).
							Children(func() {
								ui.Text(item.Value).
									Style(
										style.FontSize(t.Type.Metric),
										style.FontWeight(style.Semibold),
										style.TextColor(t.TextPrimary),
										style.SingleLine(true),
										style.Shrink(0),
									).
									ContentTransition(ui.ContentTransition{Numeric: true, Animation: SpringSnappy})
								if item.Detail != "" {
									ui.Text(item.Detail).Style(
										style.FontSize(t.Type.Meta),
										style.TextColor(fg),
										style.MaxLines(1),
										style.Grow(1),
										style.MinWidth(0),
									)
								}
							})
					})
			}
		})
}

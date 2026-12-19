package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TinadecOffice-style floating island edge resize geometry and default panel
// width bounds (in DIPs).
const (
	// ResizeHandleHitWidth is the 12px transparent pointer hit zone straddling
	// a floating island edge (6px over the island + 6px into the gutter).
	ResizeHandleHitWidth float32 = 12

	// ResizePillWidth and ResizePillHeight define the vertically centered
	// rounded accent capsule revealed on hover, press, or active drag.
	ResizePillWidth  float32 = 3
	ResizePillHeight float32 = 28

	// ResizePillHoverAlpha and ResizePillDragAlpha match TinadecOffice's subtle
	// translucent hover cue (~0.45) and slightly stronger active drag cue (~0.72).
	ResizePillHoverAlpha float32 = 0.45
	ResizePillDragAlpha  float32 = 0.72

	// Default shell panel resize bounds and main-stage protection floor.
	DefaultSidebarWidth   float32 = 240
	MinSidebarWidth       float32 = 180
	MaxSidebarWidth       float32 = 380
	DefaultInspectorWidth float32 = 360
	MinInspectorWidth     float32 = 280
	MaxInspectorWidth     float32 = 560
	MinMainStageWidth     float32 = 420
)

// ResizeEdge selects which edge of a floating island ResizeHandle straddles.
type ResizeEdge int

const (
	// ResizeEdgeRight places the handle on the right edge of a left-side panel
	// (dragging right widens the panel; dragging left narrows it).
	ResizeEdgeRight ResizeEdge = iota
	// ResizeEdgeLeft places the handle on the left edge of a right-side panel
	// (dragging left widens the panel; dragging right narrows it).
	ResizeEdgeLeft
)

// ResizeHandleProps configures a TinadecOffice-style floating island edge
// resize handle: a 12px transparent hit zone with CursorResizeEW, zero visible
// divider line at rest (opacity 0), and a vertically centered 3x28px rounded
// accent capsule pill that smoothly fades in on hover, press, or active drag.
type ResizeHandleProps struct {
	Edge           ResizeEdge
	CurrentWidth   float32
	CurrentWidthFn func() float32
	MinWidth       float32
	MinWidthFn     func() float32
	MaxWidth       float32
	MaxWidthFn     func() float32
	DefaultWidth   float32
	// EdgeOffset shifts the straddling seam in DIPs relative to the parent edge
	// (used when a wrapper carries trailing margin on the handle side).
	EdgeOffset float32
	Label      string
	OnResize   func(width float32)
	OnReset    func()
	OnResizing func(active bool)
}

// ResizeHandleResult reports live interaction state from ResizeHandle so the
// hosting panel can bypass width springs while actively dragging or resetting.
type ResizeHandleResult struct {
	Element  ui.Element
	Width    float32
	Resizing bool
	Reset    bool
	Hovered  bool
}

type resizeDragState struct {
	active     bool
	moved      bool
	hovered    bool
	pressed    bool
	startX     float32
	startWidth float32
	lastWidth  float32
}

// ResizeHandle renders a 12px transparent edge resize hit zone straddling a
// floating island's edge (6px over the panel + 6px into the gap). At rest it
// paints nothing (zero visible solid divider line). Hovering, pressing, or
// dragging smoothly fades in a vertically centered 3x28px rounded accent pill.
// Dragging emits clamped widths with 0ms latency; double-clicking resets
// immediately to the panel's default width.
func ResizeHandle(c *ui.Context, props ResizeHandleProps) ResizeHandleResult {
	t := CurrentTokens(c)
	halfHit := ResizeHandleHitWidth / 2
	label := props.Label
	if label == "" {
		if props.Edge == ResizeEdgeLeft {
			label = "调整检查器宽度"
		} else {
			label = "调整侧边栏宽度"
		}
	}

	getCurW := func() float32 {
		if props.CurrentWidthFn != nil {
			return props.CurrentWidthFn()
		}
		return props.CurrentWidth
	}
	getBounds := func() (float32, float32) {
		lo, hi := props.MinWidth, props.MaxWidth
		if props.MinWidthFn != nil {
			lo = props.MinWidthFn()
		}
		if props.MaxWidthFn != nil {
			hi = props.MaxWidthFn()
		}
		if hi > 0 && hi < lo {
			hi = lo
		}
		return lo, hi
	}
	curW := getCurW()

	edgeAttr := style.Right(-halfHit + props.EdgeOffset)
	if props.Edge == ResizeEdgeLeft {
		edgeAttr = style.Left(-halfHit + props.EdgeOffset)
	}

	ds := &resizeDragState{
		startWidth: curW,
		lastWidth:  curW,
	}
	pillAlpha := ui.NewSignal(float32(0))
	updateAlpha := func() {
		switch {
		case ds.active && ds.moved:
			pillAlpha.Set(ResizePillDragAlpha)
		case ds.active || ds.pressed || ds.hovered:
			pillAlpha.Set(ResizePillHoverAlpha)
		default:
			pillAlpha.Set(0)
		}
	}

	handle := ui.Box().
		Style(
			style.Position(style.Absolute),
			style.Top(0),
			style.Bottom(0),
			edgeAttr,
			style.Width(ResizeHandleHitWidth),
			style.ZIndex(30),
			style.Cursor(style.CursorResizeEW),
			style.Align(style.Center),
			style.Justify(style.Center),
		).
		Role(ui.RoleSplitter).
		Label(label)

	handle.OnHover(func(in bool) {
		ds.hovered = in
		updateAlpha()
	})
	handle.OnPress(func(down bool) {
		ds.pressed = down
		updateAlpha()
	})
	handle.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Clicks == 2 {
				ds.active = false
				ds.moved = false
				updateAlpha()
				if props.OnResizing != nil {
					props.OnResizing(true)
				}
				lo, hi := getBounds()
				if props.OnReset != nil {
					props.OnReset()
				} else if props.OnResize != nil && props.DefaultWidth > 0 {
					props.OnResize(clampResizeWidth(props.DefaultWidth, lo, hi))
				}
				if props.OnResizing != nil {
					props.OnResizing(false)
				}
				return
			}
			curW = getCurW()
			ds.active = true
			ds.moved = false
			ds.startX = ev.Window.X
			ds.startWidth = curW
			ds.lastWidth = curW
			if props.OnResizing != nil {
				props.OnResizing(true)
			}
			updateAlpha()
		case ui.PointerMove:
			if !ds.active {
				return
			}
			dx := ev.Window.X - ds.startX
			if dx != 0 {
				ds.moved = true
				sign := float32(1)
				if props.Edge == ResizeEdgeLeft {
					sign = -1
				}
				lo, hi := getBounds()
				nextW := clampResizeWidth(ds.startWidth+sign*dx, lo, hi)
				curW = nextW
				if nextW != ds.lastWidth {
					ds.lastWidth = nextW
					if props.OnResize != nil {
						props.OnResize(nextW)
					}
				}
				updateAlpha()
			}
		case ui.PointerRelease, ui.PointerCancel:
			ds.active = false
			ds.moved = false
			if props.OnResizing != nil {
				props.OnResizing(false)
			}
			updateAlpha()
		}
	})

	handle.Children(func() {
		ui.Box().
			Style(
				style.Width(ResizePillWidth),
				style.Height(ResizePillHeight),
				style.MaxHeight(style.Fill),
				style.Radius(ResizePillWidth/2),
				style.Background(t.Accent),
				style.Opacity(pillAlpha),
				ui.Animate(&ui.Transition{
					Animation: FadeNonMotion,
					Opacity:   true,
				}),
			).
			IgnoreInput(true)
	})

	return ResizeHandleResult{
		Element:  handle,
		Width:    curW,
		Resizing: ds.active,
		Reset:    false,
		Hovered:  ds.hovered,
	}
}

// EffectiveWidthOptions parameterizes dynamic panel-width clamping for a shell
// viewport so the center Main Stage always preserves at least MinMainWidth.
type EffectiveWidthOptions struct {
	HasRail          bool
	RailWidth        float32
	HasSidebar       bool
	SidebarCollapsed bool
	SidebarWidth     float32
	SidebarMin       float32
	SidebarMax       float32
	InspectorOpen    bool
	InspectorWidth   float32
	InspectorMin     float32
	InspectorMax     float32
	MinMainWidth     float32
	Gap              float32
	Padding          float32
}

// EffectiveWidths clamps sidebar and inspector widths for windowWidth so the
// center Main Stage always preserves at least MinMainWidth (default 420 DIPs)
// whenever the viewport can hold the shell chrome plus MinMainWidth.
func EffectiveWidths(windowWidth float32, opts EffectiveWidthOptions) (sidebarW, inspectorW, mainW float32) {
	gap := opts.Gap
	if gap <= 0 {
		gap = Space(2)
	}
	pad := opts.Padding
	if pad <= 0 {
		pad = Space(2)
	}
	railW := float32(0)
	if opts.HasRail {
		railW = opts.RailWidth
		if railW <= 0 {
			railW = NavRailWidth
		}
	}
	minMain := opts.MinMainWidth
	if minMain <= 0 {
		minMain = MinMainStageWidth
	}

	sideMin := opts.SidebarMin
	if sideMin <= 0 {
		sideMin = MinSidebarWidth
	}
	sideMax := opts.SidebarMax
	if sideMax <= 0 {
		sideMax = MaxSidebarWidth
	}
	if sideMax < sideMin {
		sideMax = sideMin
	}

	inspMin := opts.InspectorMin
	if inspMin <= 0 {
		inspMin = MinInspectorWidth
	}
	inspMax := opts.InspectorMax
	if inspMax <= 0 {
		inspMax = MaxInspectorWidth
	}
	if inspMax < inspMin {
		inspMax = inspMin
	}

	sideOpen := opts.HasSidebar && !opts.SidebarCollapsed
	inspOpen := opts.InspectorOpen

	if sideOpen {
		w := opts.SidebarWidth
		if w <= 0 {
			w = DefaultSidebarWidth
		}
		sidebarW = clampResizeWidth(w, sideMin, sideMax)
	}
	if inspOpen {
		w := opts.InspectorWidth
		if w <= 0 {
			w = DefaultInspectorWidth
		}
		inspectorW = clampResizeWidth(w, inspMin, inspMax)
	}

	fixedChrome := 2 * pad
	if opts.HasRail {
		fixedChrome += railW + gap
	}
	if sideOpen {
		fixedChrome += gap
	}
	if inspOpen {
		fixedChrome += gap
	}

	if windowWidth <= 0 {
		return sidebarW, inspectorW, minMain
	}

	availForPanelsAndMain := windowWidth - fixedChrome
	if availForPanelsAndMain <= 0 {
		return 0, 0, 0
	}

	budget := availForPanelsAndMain - minMain
	if budget < 0 {
		budget = 0
	}

	totalPanels := sidebarW + inspectorW
	if totalPanels > budget {
		excess := totalPanels - budget
		// Step 1: trim inspector down toward its minimum first.
		if inspOpen && excess > 0 {
			slack := inspectorW - inspMin
			if slack > 0 {
				cut := min(slack, excess)
				inspectorW -= cut
				excess -= cut
			}
		}
		// Step 2: trim sidebar down toward its minimum.
		if sideOpen && excess > 0 {
			slack := sidebarW - sideMin
			if slack > 0 {
				cut := min(slack, excess)
				sidebarW -= cut
				excess -= cut
			}
		}
		// Step 3: if viewport is tighter than both minimums + minMain, scale
		// proportionally so mainW still preserves MinMainWidth (420 DIPs).
		if excess > 0 {
			remaining := sidebarW + inspectorW
			if remaining > 0 && budget > 0 {
				scale := budget / remaining
				sidebarW *= scale
				inspectorW *= scale
			} else {
				sidebarW = 0
				inspectorW = 0
			}
		}
	}

	mainW = availForPanelsAndMain - sidebarW - inspectorW
	if mainW < 0 {
		mainW = 0
	}
	return sidebarW, inspectorW, mainW
}

func clampResizeWidth(v, minW, maxW float32) float32 {
	if minW > 0 && v < minW {
		v = minW
	}
	if maxW > 0 && v > maxW {
		v = maxW
	}
	if v < 0 {
		return 0
	}
	return v
}

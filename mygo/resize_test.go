package tinadecui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestEffectiveWidthsMainStageProtection(t *testing.T) {
	// Wide viewport preserves requested widths within bounds.
	sw, iw, mw := EffectiveWidths(1360, EffectiveWidthOptions{
		HasRail:        true,
		HasSidebar:     true,
		SidebarWidth:   260,
		InspectorOpen:  true,
		InspectorWidth: 400,
	})
	if sw != 260 || iw != 400 {
		t.Fatalf("wide viewport widths = (%.1f, %.1f), want (260, 400)", sw, iw)
	}
	wantMain := float32(1360 - (16 + NavRailWidth + 8 + 8 + 8) - 260 - 400)
	if mw != wantMain || mw < MinMainStageWidth {
		t.Fatalf("wide viewport mainW = %.1f, want %.1f (>= %.1f)", mw, wantMain, MinMainStageWidth)
	}

	// Out-of-range inputs clamp to [180..380] and [280..560].
	sw, iw, _ = EffectiveWidths(1600, EffectiveWidthOptions{
		HasRail:        true,
		HasSidebar:     true,
		SidebarWidth:   90,
		InspectorOpen:  true,
		InspectorWidth: 900,
	})
	if sw != MinSidebarWidth || iw != MaxInspectorWidth {
		t.Fatalf("clamped bounds = (%.1f, %.1f), want (%.1f, %.1f)", sw, iw, MinSidebarWidth, MaxInspectorWidth)
	}

	// Narrow desktop viewport (1024) with wide panels must trim panels so mainW >= 420.
	sw, iw, mw = EffectiveWidths(1024, EffectiveWidthOptions{
		HasRail:        true,
		HasSidebar:     true,
		SidebarWidth:   380,
		InspectorOpen:  true,
		InspectorWidth: 560,
	})
	if mw < MinMainStageWidth-0.01 {
		t.Fatalf("1024px viewport mainW = %.1f, want >= %.1f", mw, MinMainStageWidth)
	}
	if sw < MinSidebarWidth || iw < MinInspectorWidth {
		t.Fatalf("1024px viewport over-shrunk panels below mins: (%.1f, %.1f)", sw, iw)
	}

	// Very tight viewport (820) scales below panel mins to preserve mainW == 420.
	sw, iw, mw = EffectiveWidths(820, EffectiveWidthOptions{
		HasRail:        true,
		HasSidebar:     true,
		SidebarWidth:   300,
		InspectorOpen:  true,
		InspectorWidth: 420,
	})
	if mw < MinMainStageWidth-0.5 {
		t.Fatalf("820px viewport mainW = %.1f, want >= %.1f", mw, MinMainStageWidth)
	}
	if sw+iw <= 0 {
		t.Fatalf("expected positive proportional panel widths, got (%.1f, %.1f)", sw, iw)
	}

	// ShellState.EffectiveWidths helper delegates consistently and zeroes collapsed/closed panels.
	st := NewShellState("store")
	st.SidebarWidth = 360
	st.InspectorWidth = 520
	st.InspectorOpen = true
	ssw, siw, smw := st.EffectiveWidths(1024)
	if smw < MinMainStageWidth-0.01 || ssw <= 0 || siw <= 0 {
		t.Fatalf("ShellState.EffectiveWidths(1024) = (%.1f, %.1f, %.1f)", ssw, siw, smw)
	}
	st.ToggleSidebar()
	st.CloseInspector()
	ssw, siw, smw = st.EffectiveWidths(1024)
	if ssw != 0 || siw != 0 || smw < 900 {
		t.Fatalf("collapsed ShellState.EffectiveWidths(1024) = (%.1f, %.1f, %.1f)", ssw, siw, smw)
	}
}

func TestShellResizeHandleDragHoverResetAndCollapse(t *testing.T) {
	sidebarW := ui.NewSignal(DefaultSidebarWidth)
	inspectorW := ui.NewSignal(DefaultInspectorWidth)
	sidebarCollapsed := ui.NewSignal(false)
	inspectorOpen := ui.NewSignal(true)
	tok := EmeraldTokens(ModeLight)

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, tok)
		Shell(c, ShellProps{
			Rail: func() {
				NavRail(c, NavRailProps{
					HideBrand: true,
					ActiveID:  "store",
					Items:     []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
				})
			},
			Sidebar: func() {
				SubSidebar(c, SubSidebarProps{
					Title:       "分类",
					CollapsedFn: sidebarCollapsed.Get,
					WidthFn:     sidebarW.Get,
					ActiveID:    "all",
					Groups: []SubSidebarGroup{
						{Items: []SubSidebarItem{{ID: "all", Label: "全部", Icon: IconSparkles}}},
					},
				})
			},
			SidebarCollapsedFn:    sidebarCollapsed.Get,
			SidebarWidthFn:        sidebarW.Get,
			SidebarMinWidth:       MinSidebarWidth,
			SidebarMaxWidth:       MaxSidebarWidth,
			SidebarDefaultWidth:   DefaultSidebarWidth,
			OnSidebarResize:       func(w float32) { sidebarW.Set(w) },
			OnSidebarReset:        func() { sidebarW.Set(DefaultSidebarWidth) },
			Main: func() {
				ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Label("stage-probe").Children(func() {
					ui.Text("主舞台")
				})
			},
			Inspector: func() {
				InspectorPanel(c, InspectorPanelProps{
					Title:   "详情",
					OpenFn:  inspectorOpen.Get,
					WidthFn: inspectorW.Get,
					Body:    func() { ui.Text("内容") },
				}).Key("test-insp")
			},
			InspectorOpenFn:       inspectorOpen.Get,
			InspectorWidthFn:      inspectorW.Get,
			InspectorMinWidth:     MinInspectorWidth,
			InspectorMaxWidth:     MaxInspectorWidth,
			InspectorDefaultWidth: DefaultInspectorWidth,
			OnInspectorResize:     func(w float32) { inspectorW.Set(w) },
			OnInspectorReset:      func() { inspectorW.Set(DefaultInspectorWidth) },
			MinMainWidth:          MinMainStageWidth,
		})
	}, 1360, 760)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	sideHandle, ok := tt.Find("调整侧边栏宽度")
	if !ok {
		t.Fatal("sidebar resize handle not found")
	}
	inspHandle, ok := tt.Find("调整检查器宽度")
	if !ok {
		t.Fatal("inspector resize handle not found")
	}
	if sideHandle.W != ResizeHandleHitWidth || inspHandle.W != ResizeHandleHitWidth {
		t.Fatalf("handle widths = (%.1f, %.1f), want %.1f", sideHandle.W, inspHandle.W, ResizeHandleHitWidth)
	}

	// At rest: ZERO visible divider line or pill on the seam (center pixel matches
	// pixel well above the 28px pill zone, with no Emerald accent tint).
	cx := sideHandle.X + sideHandle.W/2
	cy := sideHandle.Y + sideHandle.H/2
	restCenterPx := tt.Image().RGBAAt(int(cx), int(cy))
	restAbovePx := tt.Image().RGBAAt(int(cx), int(sideHandle.Y+40))
	if restCenterPx != restAbovePx {
		t.Fatalf("resting seam center pixel %v != above pixel %v (unexpected resting pill/divider)", restCenterPx, restAbovePx)
	}

	// Hovering the handle switches cursor to CursorResizeEW and fades in ONLY the
	// centered 3x28px Emerald pill (never a full-height divider line).
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	if tt.Cursor() != style.CursorResizeEW {
		t.Fatalf("cursor over sidebar handle = %v, want CursorResizeEW", tt.Cursor())
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	hoverCenterPx := tt.Image().RGBAAt(int(cx), int(cy))
	if hoverCenterPx == restCenterPx {
		t.Fatalf("hovered pill center pixel remained resting %v, expected translucent Accent pill", hoverCenterPx)
	}
	if int(hoverCenterPx.G)-int(hoverCenterPx.R) < 15 {
		t.Fatalf("hovered pill center pixel %v lacks Emerald accent tint", hoverCenterPx)
	}
	// Far above the 28px pill, the seam must remain unchanged (no solid divider line).
	if hoverAbovePx := tt.Image().RGBAAt(int(cx), int(sideHandle.Y+40)); hoverAbovePx != restAbovePx {
		t.Fatalf("hovered seam pixel above pill = %v, want unchanged %v", hoverAbovePx, restAbovePx)
	}

	// Moving away fades pill back cleanly to 0 (identical to resting pixel).
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if afterHoverPx := tt.Image().RGBAAt(int(cx), int(cy)); afterHoverPx != restCenterPx {
		t.Fatalf("after hover leave pixel = %v, want resting %v", afterHoverPx, restCenterPx)
	}

	// Zero-latency pointer drag on left sidebar handle: +60 DIPs immediately without waiting for spring frames.
	stageBefore, _ := tt.Find("stage-probe")
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx + 60, Y: cy})
	if sidebarW.Peek() != 300 {
		t.Fatalf("after +60 drag: sidebarW = %.1f, want 300", sidebarW.Peek())
	}
	stageAfter, _ := tt.Find("stage-probe")
	if diff := (stageBefore.W - stageAfter.W) - 60; diff < -1.5 || diff > 1.5 {
		t.Fatalf("zero-latency stage shrink = %.1f, want 60 (no spring lag during drag)", stageBefore.W-stageAfter.W)
	}

	// Drag past max (clamps at 380) and past min (clamps at 180).
	tt.MoveTo(ui.Point{X: cx + 300, Y: cy})
	if sidebarW.Peek() != MaxSidebarWidth {
		t.Fatalf("drag past max: sidebarW = %.1f, want %.1f", sidebarW.Peek(), MaxSidebarWidth)
	}
	tt.MoveTo(ui.Point{X: cx - 250, Y: cy})
	if sidebarW.Peek() != MinSidebarWidth {
		t.Fatalf("drag past min: sidebarW = %.1f, want %.1f", sidebarW.Peek(), MinSidebarWidth)
	}
	tt.MoveTo(ui.Point{X: cx + 70, Y: cy}) // 240 + 70 = 310
	tt.Release(ui.Point{X: cx + 70, Y: cy})
	if sidebarW.Peek() != 310 {
		t.Fatalf("released sidebarW = %.1f, want 310", sidebarW.Peek())
	}

	// Double-click resets immediately to DefaultSidebarWidth (240).
	sideHandle, _ = tt.Find("调整侧边栏宽度")
	dcx, dcy := sideHandle.X+sideHandle.W/2, sideHandle.Y+sideHandle.H/2
	tt.ClickCount(ui.Point{X: dcx, Y: dcy}, 2)
	tt.Frame()
	if sidebarW.Peek() != DefaultSidebarWidth {
		t.Fatalf("after double-click reset: sidebarW = %.1f, want %.1f", sidebarW.Peek(), DefaultSidebarWidth)
	}

	// Drag to 310 then collapse -> handle hides & SpringPanel smooth collapse still works!
	sideHandle, _ = tt.Find("调整侧边栏宽度")
	cx, cy = sideHandle.X+sideHandle.W/2, sideHandle.Y+sideHandle.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx + 70, Y: cy})
	tt.Release(ui.Point{X: cx + 70, Y: cy})
	if sidebarW.Peek() != 310 {
		t.Fatalf("re-dragged sidebarW = %.1f, want 310", sidebarW.Peek())
	}
	stageExpanded310, _ := tt.Find("stage-probe")
	sidebarCollapsed.Set(true)
	tt.Frame()
	if _, found := tt.Find("调整侧边栏宽度"); found {
		t.Fatal("sidebar resize handle should be auto-hidden when collapsed")
	}
	if !(tt.Animating() || tt.FrameRequested()) {
		t.Fatal("expected SpringPanel collapse animation frames after drag release")
	}
	tt.Advance(90 * time.Millisecond)
	tt.Frame()
	stageMidCollapse, _ := tt.Find("stage-probe")
	if !(stageMidCollapse.W > stageExpanded310.W+5 && stageMidCollapse.W < stageExpanded310.W+310) {
		t.Fatalf("mid-collapse stage width = %.1f, want smooth interpolation between %.1f and %.1f",
			stageMidCollapse.W, stageExpanded310.W+5, stageExpanded310.W+310)
	}
	tt.Advance(550 * time.Millisecond)
	tt.Frame()

	// Re-expand restores custom width 310 and brings handle back.
	sidebarCollapsed.Set(false)
	tt.Frame()
	tt.Advance(550 * time.Millisecond)
	tt.Frame()
	if _, found := tt.Find("调整侧边栏宽度"); !found {
		t.Fatal("sidebar resize handle did not reappear after expand")
	}
	stageRestored310, _ := tt.Find("stage-probe")
	if diff := stageRestored310.W - stageExpanded310.W; diff < -1.5 || diff > 1.5 {
		t.Fatalf("re-expanded stage width = %.1f, want %.1f (preserving 310px sidebar)", stageRestored310.W, stageExpanded310.W)
	}

	// Drag right InspectorPanel handle left (-80 -> widens 360 to 440), clamp, and double-click reset.
	inspHandle, _ = tt.Find("调整检查器宽度")
	icx, icy := inspHandle.X+inspHandle.W/2, inspHandle.Y+inspHandle.H/2
	tt.MoveTo(ui.Point{X: icx, Y: icy})
	if tt.Cursor() != style.CursorResizeEW {
		t.Fatalf("cursor over inspector handle = %v, want CursorResizeEW", tt.Cursor())
	}
	tt.Press(ui.Point{X: icx, Y: icy}, 0)
	tt.MoveTo(ui.Point{X: icx - 80, Y: icy})
	if inspectorW.Peek() != 440 {
		t.Fatalf("after -80 drag: inspectorW = %.1f, want 440", inspectorW.Peek())
	}
	tt.MoveTo(ui.Point{X: icx - 400, Y: icy})
	// Clamped either by MaxInspectorWidth (560) or Main-Stage protection (>= 420).
	stageMaxDrag, _ := tt.Find("stage-probe")
	if stageMaxDrag.W < MinMainStageWidth-1 {
		t.Fatalf("dragging inspector squeezed main stage to %.1f < %.1f", stageMaxDrag.W, MinMainStageWidth)
	}
	if inspectorW.Peek() > MaxInspectorWidth {
		t.Fatalf("inspectorW = %.1f exceeded max %.1f", inspectorW.Peek(), MaxInspectorWidth)
	}
	tt.MoveTo(ui.Point{X: icx + 300, Y: icy})
	if inspectorW.Peek() != MinInspectorWidth {
		t.Fatalf("drag inspector past min: inspectorW = %.1f, want %.1f", inspectorW.Peek(), MinInspectorWidth)
	}
	tt.Release(ui.Point{X: icx + 300, Y: icy})

	// Double-click resets inspector back to DefaultInspectorWidth (360).
	inspHandle, _ = tt.Find("调整检查器宽度")
	icx, icy = inspHandle.X+inspHandle.W/2, inspHandle.Y+inspHandle.H/2
	tt.ClickCount(ui.Point{X: icx, Y: icy}, 2)
	tt.Frame()
	if inspectorW.Peek() != DefaultInspectorWidth {
		t.Fatalf("after inspector double-click reset: inspectorW = %.1f, want %.1f", inspectorW.Peek(), DefaultInspectorWidth)
	}

	// Window resize protection: shrinking window to 960 with wide panels preserves mainW >= 420.
	sidebarW.Set(380)
	inspectorW.Set(540)
	tt.Resize(960, 760)
	tt.Frame()
	stageNarrow, _ := tt.Find("stage-probe")
	if stageNarrow.W < MinMainStageWidth-1 {
		t.Fatalf("960px window main stage width = %.1f, want >= %.1f", stageNarrow.W, MinMainStageWidth)
	}

	// Closing inspector hides its resize handle.
	inspectorOpen.Set(false)
	tt.Frame()
	if _, found := tt.Find("调整检查器宽度"); found {
		t.Fatal("inspector resize handle should be auto-hidden when inspector is closed")
	}
}

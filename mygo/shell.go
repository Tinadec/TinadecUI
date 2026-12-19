package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShellState encapsulates the core Plan B 3-column desktop shell state
// (active section, collapsible contextual sidebar, and expandable right inspector).
type ShellState struct {
	ActiveSection    string
	SidebarCollapsed bool
	InspectorOpen    bool
	RailWidth        float32
	SidebarWidth     float32
	InspectorWidth   float32
	Gap              float32
	Padding          float32
}

// NewShellState constructs a ShellState initialized to defaultSection.
func NewShellState(defaultSection string) ShellState {
	return ShellState{
		ActiveSection:  defaultSection,
		RailWidth:      NavRailWidth,
		SidebarWidth:   SubSidebarWidth,
		InspectorWidth: InspectorWidth,
		Gap:            Space(2),
		Padding:        Space(2),
	}
}

// SelectSection switches the active primary section.
func (s *ShellState) SelectSection(id string) {
	if id != "" {
		s.ActiveSection = id
	}
}

// ToggleSidebar collapses or expands the contextual SubSidebar.
func (s *ShellState) ToggleSidebar() {
	s.SidebarCollapsed = !s.SidebarCollapsed
}

// OpenInspector opens the right InspectorPanel.
func (s *ShellState) OpenInspector() {
	s.InspectorOpen = true
}

// CloseInspector closes the right InspectorPanel.
func (s *ShellState) CloseInspector() {
	s.InspectorOpen = false
}

// ToggleInspector flips InspectorOpen.
func (s *ShellState) ToggleInspector() {
	s.InspectorOpen = !s.InspectorOpen
}

// MainContentWidth computes the remaining DIP width available to the main stage
// for a given window width, accounting for padding, inter-island gaps, rail,
// sidebar, and optional right inspector.
func (s ShellState) MainContentWidth(windowWidth float32) float32 {
	railW := s.RailWidth
	if railW <= 0 {
		railW = NavRailWidth
	}
	sideW := s.SidebarWidth
	if sideW <= 0 {
		sideW = SubSidebarWidth
	}
	inspW := s.InspectorWidth
	if inspW <= 0 {
		inspW = InspectorWidth
	}
	gap := s.Gap
	if gap <= 0 {
		gap = Space(2)
	}
	pad := s.Padding
	if pad <= 0 {
		pad = Space(2)
	}

	used := 2*pad + railW + gap // rail + gap before main/sidebar
	if !s.SidebarCollapsed {
		used += sideW + gap
	}
	if s.InspectorOpen {
		used += inspW + gap
	}
	rem := windowWidth - used
	if rem < 0 {
		return 0
	}
	return rem
}

// EffectiveWidths clamps SidebarWidth and InspectorWidth for windowWidth so the
// center Main Stage always preserves at least MinMainStageWidth (420 DIPs)
// whenever the viewport can hold the shell chrome plus 420 DIPs.
func (s ShellState) EffectiveWidths(windowWidth float32) (sidebarW, inspectorW, mainW float32) {
	return EffectiveWidths(windowWidth, EffectiveWidthOptions{
		HasRail:          true,
		RailWidth:        s.RailWidth,
		HasSidebar:       true,
		SidebarCollapsed: s.SidebarCollapsed,
		SidebarWidth:     s.SidebarWidth,
		InspectorOpen:    s.InspectorOpen,
		InspectorWidth:   s.InspectorWidth,
		Gap:              s.Gap,
		Padding:          s.Padding,
	})
}

// ShellProps configures the Plan B 3-column floating island Shell layout,
// including optional immersive custom TitleBar strip, Vibrancy translucency,
// and TinadecOffice-style edge ResizeHandles on SubSidebar and InspectorPanel.
type ShellProps struct {
	// TitleBar renders an optional seamless immersive titlebar strip above the
	// 3-column floating islands. Shell automatically applies .DragWindow() and
	// pads for native window control insets returned by c.TitleBar().
	TitleBar       func()
	TitleBarHeight float32
	// Translucent forces the outer shell canvas transparent so native window
	// Vibrancy (Acrylic/Mica/Sidebar) shows through (also enabled automatically
	// when CurrentTokens(c).Vibrancy is true).
	Translucent bool
	Rail        func()

	Sidebar             func()
	SidebarCollapsed    bool
	SidebarCollapsedFn  func() bool
	SidebarWidth        float32
	SidebarWidthFn      func() float32
	SidebarMinWidth     float32
	SidebarMaxWidth     float32
	SidebarDefaultWidth float32
	OnSidebarResize     func(width float32)
	OnSidebarReset      func()

	Main func()

	Inspector             func()
	InspectorOpen         bool
	InspectorOpenFn       func() bool
	InspectorWidth        float32
	InspectorWidthFn      func() float32
	InspectorMinWidth     float32
	InspectorMaxWidth     float32
	InspectorDefaultWidth float32
	OnInspectorResize     func(width float32)
	OnInspectorReset      func()

	// MinMainWidth preserves a minimum readable center Main Stage width in DIPs
	// whenever resizing panels or the window (defaults to MinMainStageWidth = 420).
	MinMainWidth float32

	Gap     float32
	Padding float32
}

// Shell renders the Plan B three-column floating island layout on the Canvas
// background: optional immersive TitleBar | NavRail | collapsible SubSidebar |
// Main Stage | optional animated Inspector.
func Shell(c *ui.Context, props ShellProps) ui.Element {
	t := CurrentTokens(c)
	gap := props.Gap
	if gap <= 0 {
		gap = Space(2)
	}
	pad := props.Padding
	if pad <= 0 {
		pad = Space(2)
	}

	canvasBG := t.Canvas
	if props.Translucent || t.Vibrancy {
		canvasBG = style.Transparent
	}

	sideMin := props.SidebarMinWidth
	if sideMin <= 0 {
		sideMin = MinSidebarWidth
	}
	sideMax := props.SidebarMaxWidth
	if sideMax <= 0 {
		sideMax = MaxSidebarWidth
	}
	sideDef := props.SidebarDefaultWidth
	if sideDef <= 0 {
		sideDef = DefaultSidebarWidth
	}

	inspMin := props.InspectorMinWidth
	if inspMin <= 0 {
		inspMin = MinInspectorWidth
	}
	inspMax := props.InspectorMaxWidth
	if inspMax <= 0 {
		inspMax = MaxInspectorWidth
	}
	inspDef := props.InspectorDefaultWidth
	if inspDef <= 0 {
		inspDef = DefaultInspectorWidth
	}

	minMain := props.MinMainWidth
	if minMain <= 0 {
		minMain = MinMainStageWidth
	}

	reactiveShell := props.SidebarCollapsedFn != nil || props.SidebarWidthFn != nil || props.InspectorOpenFn != nil || props.InspectorWidthFn != nil
	sidebarManaged := props.OnSidebarResize != nil || props.SidebarWidth > 0 || props.SidebarWidthFn != nil
	inspectorManaged := props.OnInspectorResize != nil || props.InspectorWidth > 0 || props.InspectorWidthFn != nil

	if reactiveShell {
		isSidebarCollapsed := func() bool {
			if props.SidebarCollapsedFn != nil {
				return props.SidebarCollapsedFn()
			}
			return props.SidebarCollapsed
		}
		isInspectorOpen := func() bool {
			if props.InspectorOpenFn != nil {
				return props.InspectorOpenFn()
			}
			return props.InspectorOpen
		}
		getReqSideW := func() float32 {
			w := props.SidebarWidth
			if props.SidebarWidthFn != nil {
				w = props.SidebarWidthFn()
			}
			if w <= 0 {
				if props.OnSidebarResize != nil {
					return sideDef
				}
				return SubSidebarWidth
			}
			return w
		}
		getReqInspW := func() float32 {
			w := props.InspectorWidth
			if props.InspectorWidthFn != nil {
				w = props.InspectorWidthFn()
			}
			if w <= 0 {
				if props.OnInspectorResize != nil {
					return inspDef
				}
				return InspectorWidth
			}
			return w
		}
		getEffWidths := func() (float32, float32) {
			sw := getReqSideW()
			iw := getReqInspW()
			if !sidebarManaged && !inspectorManaged {
				return sw, iw
			}
			ww := float32(0)
			if c != nil {
				ww = c.Size().Get().Width
			}
			esw, eiw, _ := EffectiveWidths(ww, EffectiveWidthOptions{
				HasRail:          props.Rail != nil,
				RailWidth:        NavRailWidth,
				HasSidebar:       props.Sidebar != nil,
				SidebarCollapsed: isSidebarCollapsed(),
				SidebarWidth:     sw,
				SidebarMin:       sideMin,
				SidebarMax:       sideMax,
				InspectorOpen:    props.Inspector != nil && isInspectorOpen(),
				InspectorWidth:   iw,
				InspectorMin:     inspMin,
				InspectorMax:     inspMax,
				MinMainWidth:     minMain,
				Gap:              gap,
				Padding:          pad,
			})
			if !sidebarManaged {
				esw = sw
			}
			if !inspectorManaged {
				eiw = iw
			}
			return esw, eiw
		}
		getPanelBudget := func() float32 {
			ww := float32(0)
			if c != nil {
				ww = c.Size().Get().Width
			}
			if ww <= 0 {
				return -1
			}
			fixedChrome := 2 * pad
			if props.Rail != nil {
				fixedChrome += NavRailWidth + gap
			}
			if props.Sidebar != nil && !isSidebarCollapsed() {
				fixedChrome += gap
			}
			if props.Inspector != nil && isInspectorOpen() {
				fixedChrome += gap
			}
			b := ww - fixedChrome - minMain
			if b < 0 {
				b = 0
			}
			return b
		}

		sidebarResizing := ui.NewSignal(false)
		inspectorResizing := ui.NewSignal(false)
		sideAnimating := ui.NewSignal(false)
		inspAnimating := ui.NewSignal(false)
		lastSideCollapsed := isSidebarCollapsed()
		lastInspOpen := isInspectorOpen()
		ui.Effect(func() {
			sc := isSidebarCollapsed()
			if sc != lastSideCollapsed {
				lastSideCollapsed = sc
				sideAnimating.Set(true)
			}
		})
		ui.Effect(func() {
			io := isInspectorOpen()
			if io != lastInspOpen {
				lastInspOpen = io
				inspAnimating.Set(true)
			}
		})
		if c != nil {
			lastW := c.Size().Peek().Width
			ui.Effect(func() {
				w := c.Size().Get().Width
				if w != lastW {
					lastW = w
					sideAnimating.Set(false)
					inspAnimating.Set(false)
				}
			})
		}

		reactiveCols := func() {
			if props.Rail != nil {
				props.Rail()
			}
			if props.Sidebar != nil {
				leadGap := float32(0)
				if props.Rail != nil {
					leadGap = gap
				}
				trailGap := float32(0)
				if props.Rail == nil && props.Main != nil {
					trailGap = gap
				}
				effSideWFn := func() float32 {
					sw, _ := getEffWidths()
					return sw
				}
				ui.Box().Key("shell-sidebar-wrap").
					Style(
						style.Height(style.Fill),
						style.Shrink(0),
						style.ZIndex(10),
						style.Width(func() float32 {
							if isSidebarCollapsed() {
								return 0
							}
							return effSideWFn()
						}),
						style.MarginLeft(func() float32 {
							if isSidebarCollapsed() {
								return 0
							}
							return leadGap
						}),
						style.MarginRight(func() float32 {
							if isSidebarCollapsed() {
								return 0
							}
							return trailGap
						}),
						style.When(func() bool { return sideAnimating.Get() && !sidebarResizing.Get() }, ui.Animate(&ui.Transition{
							Animation: SpringPanel,
							Width:     true,
						})),
					).
					Children(func() {
						if props.OnSidebarResize != nil {
							ui.Show(func() bool { return !isSidebarCollapsed() }, func() {
								getMax := func() float32 {
									hMax := sideMax
									if b := getPanelBudget(); b >= 0 {
										other := float32(0)
										if props.Inspector != nil && isInspectorOpen() {
											_, other = getEffWidths()
										}
										room := b - other
										if room < 0 {
											room = 0
										}
										if room < hMax {
											hMax = room
										}
									}
									return hMax
								}
								getMin := func() float32 {
									hMin := sideMin
									if hMax := getMax(); hMax < hMin {
										hMin = hMax
									}
									return hMin
								}
								res := ResizeHandle(c, ResizeHandleProps{
									Edge:           ResizeEdgeRight,
									CurrentWidthFn: effSideWFn,
									MinWidthFn:     getMin,
									MaxWidthFn:     getMax,
									DefaultWidth:   sideDef,
									EdgeOffset:     -trailGap,
									Label:          "调整侧边栏宽度",
									OnResize:       props.OnSidebarResize,
									OnReset:        props.OnSidebarReset,
									OnResizing:     func(a bool) { sidebarResizing.Set(a) },
								})
								res.Element.Key("shell-sidebar-resize")
							})
						}
						ui.Box().Key("shell-sidebar-host").
							Style(
								style.Width(style.Fill),
								style.Height(style.Fill),
								style.Shrink(0),
								style.Overflow(style.Clip),
							).
							Children(func() {
								withShellSidebarSlotReactive(c, 0, 0, effSideWFn, isSidebarCollapsed, sidebarResizing.Get, props.Sidebar)
							})
					})
			}
			if props.Main != nil {
				mainAttrs := []style.Attr{
					style.Grow(1),
					style.MinWidth(0),
					style.Height(style.Fill),
				}
				if props.Rail != nil {
					mainAttrs = append(mainAttrs, style.MarginLeft(gap))
				}
				ui.Column().Key("shell-main").
					Style(mainAttrs...).
					Children(props.Main)
			}
			if props.Inspector != nil {
				effInspWFn := func() float32 {
					_, iw := getEffWidths()
					return iw
				}
				ui.Box().Key("shell-inspector-slot").
					Style(
						style.Height(style.Fill),
						style.Shrink(0),
						style.ZIndex(10),
						style.Width(func() float32 {
							if !isInspectorOpen() {
								return 0
							}
							return effInspWFn()
						}),
						style.MarginLeft(func() float32 {
							if !isInspectorOpen() {
								return 0
							}
							return gap
						}),
						style.When(func() bool { return inspAnimating.Get() && !inspectorResizing.Get() }, ui.Animate(&ui.Transition{
							Animation: SpringPanel,
							Width:     true,
						})),
					).
					Children(func() {
						if props.OnInspectorResize != nil {
							ui.Show(isInspectorOpen, func() {
								getMax := func() float32 {
									hMax := inspMax
									if b := getPanelBudget(); b >= 0 {
										other := float32(0)
										if props.Sidebar != nil && !isSidebarCollapsed() {
											other, _ = getEffWidths()
										}
										room := b - other
										if room < 0 {
											room = 0
										}
										if room < hMax {
											hMax = room
										}
									}
									return hMax
								}
								getMin := func() float32 {
									hMin := inspMin
									if hMax := getMax(); hMax < hMin {
										hMin = hMax
									}
									return hMin
								}
								res := ResizeHandle(c, ResizeHandleProps{
									Edge:           ResizeEdgeLeft,
									CurrentWidthFn: effInspWFn,
									MinWidthFn:     getMin,
									MaxWidthFn:     getMax,
									DefaultWidth:   inspDef,
									Label:          "调整检查器宽度",
									OnResize:       props.OnInspectorResize,
									OnReset:        props.OnInspectorReset,
									OnResizing:     func(a bool) { inspectorResizing.Set(a) },
								})
								res.Element.Key("shell-inspector-resize")
							})
						}
						ui.Box().Key("shell-inspector-inner").
							Style(
								style.Width(style.Fill),
								style.Height(style.Fill),
								style.Shrink(0),
								style.Overflow(style.Clip),
							).
							Children(func() {
								withShellInspectorSlotReactive(c, effInspWFn, isInspectorOpen, inspectorResizing.Get, props.Inspector)
							})
					})
			}
		}

		if props.TitleBar == nil {
			return ui.Row().
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Padding(pad),
					style.Align(style.Stretch),
					style.Background(canvasBG),
					ui.Animate(&MotionColors),
				).
				Children(reactiveCols)
		}
		var bar ui.TitleBar
		if c != nil {
			bar = c.TitleBar().Get()
		}
		tbHeight := props.TitleBarHeight
		if tbHeight <= 0 {
			tbHeight = DefaultTitleBarHeight
		}
		if bar.Height > tbHeight {
			tbHeight = bar.Height
		}
		leftInset := pad + Space(1)
		if bar.Left > 0 {
			leftInset = bar.Left + pad
		}
		rightInset := pad + Space(1)
		if bar.Right > 0 {
			rightInset = bar.Right + pad
		}
		return ui.Column().
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(canvasBG),
				ui.Animate(&MotionColors),
			).
			Children(func() {
				ui.Row().Key("shell-titlebar").
					Style(
						style.Width(style.Fill),
						style.Height(tbHeight),
						style.Shrink(0),
						style.Padding(0, rightInset, 0, leftInset),
						style.Gap(Space(2)),
						style.Align(style.Center),
					).
					DragWindow().
					Children(props.TitleBar)

				ui.Row().Key("shell-body").
					Style(
						style.Grow(1),
						style.Width(style.Fill),
						style.MinHeight(0),
						style.Padding(0, pad, pad, pad),
						style.Align(style.Stretch),
					).
					Children(reactiveCols)
			})
	}

	winW := float32(0)
	if c != nil {
		winW = c.Size().Get().Width
	}
	reqSideW := props.SidebarWidth
	if reqSideW <= 0 {
		if props.OnSidebarResize != nil {
			reqSideW = sideDef
		} else {
			reqSideW = SubSidebarWidth
		}
	}
	reqInspW := props.InspectorWidth
	if reqInspW <= 0 {
		if props.OnInspectorResize != nil {
			reqInspW = inspDef
		} else {
			reqInspW = InspectorWidth
		}
	}

	effSideW := reqSideW
	effInspW := reqInspW
	if sidebarManaged || inspectorManaged {
		effSideW, effInspW, _ = EffectiveWidths(winW, EffectiveWidthOptions{
			HasRail:          props.Rail != nil,
			RailWidth:        NavRailWidth,
			HasSidebar:       props.Sidebar != nil,
			SidebarCollapsed: props.SidebarCollapsed,
			SidebarWidth:     reqSideW,
			SidebarMin:       sideMin,
			SidebarMax:       sideMax,
			InspectorOpen:    props.Inspector != nil && props.InspectorOpen,
			InspectorWidth:   reqInspW,
			InspectorMin:     inspMin,
			InspectorMax:     inspMax,
			MinMainWidth:     minMain,
			Gap:              gap,
			Padding:          pad,
		})
	}

	// Compute dynamic drag ceiling preserving mainW >= minMain.
	fixedChrome := 2 * pad
	if props.Rail != nil {
		fixedChrome += NavRailWidth + gap
	}
	if props.Sidebar != nil && !props.SidebarCollapsed {
		fixedChrome += gap
	}
	if props.Inspector != nil && props.InspectorOpen {
		fixedChrome += gap
	}
	panelBudget := float32(-1)
	if winW > 0 {
		panelBudget = winW - fixedChrome - minMain
		if panelBudget < 0 {
			panelBudget = 0
		}
	}

	columns := func() {
		if props.Rail != nil {
			props.Rail()
		}
		if props.Sidebar != nil {
			leadGap := float32(0)
			if props.Rail != nil {
				leadGap = gap
			}
			trailGap := float32(0)
			if props.Rail == nil && props.Main != nil {
				trailGap = gap
			}
			ui.Box().Key("shell-sidebar-wrap").
				Style(
					style.Height(style.Fill),
					style.Shrink(0),
					style.ZIndex(10),
				).
				Children(func() {
					slotWidth := float32(0)
					if sidebarManaged {
						slotWidth = effSideW
					}
					snapWidth := false
					if !props.SidebarCollapsed && props.OnSidebarResize != nil {
						curW := effSideW
						if curW <= 0 {
							curW = sideDef
						}
						hMax := sideMax
						if panelBudget >= 0 {
							other := float32(0)
							if props.Inspector != nil && props.InspectorOpen {
								other = effInspW
							}
							roomMax := panelBudget - other
							if roomMax < 0 {
								roomMax = 0
							}
							if roomMax < hMax {
								hMax = roomMax
							}
						}
						hMin := sideMin
						if hMax < hMin {
							hMin = hMax
						}
						res := ResizeHandle(c, ResizeHandleProps{
							Edge:         ResizeEdgeRight,
							CurrentWidth: curW,
							MinWidth:     hMin,
							MaxWidth:     hMax,
							DefaultWidth: sideDef,
							EdgeOffset:   -trailGap,
							Label:        "调整侧边栏宽度",
							OnResize:     props.OnSidebarResize,
							OnReset:      props.OnSidebarReset,
						})
						res.Element.Key("shell-sidebar-resize")
						if res.Resizing || res.Reset {
							slotWidth = res.Width
							effSideW = res.Width
							snapWidth = true
						}
					}
					ui.Box().Key("shell-sidebar-host").
						Style(
							style.Height(style.Fill),
							style.Shrink(0),
						).
						Children(func() {
							withShellSidebarSlot(c, leadGap, trailGap, slotWidth, snapWidth, props.Sidebar)
						})
				})
		}
		if props.Main != nil {
			mainAttrs := []style.Attr{
				style.Grow(1),
				style.MinWidth(0),
				style.Height(style.Fill),
			}
			if props.Rail != nil {
				mainAttrs = append(mainAttrs, style.MarginLeft(gap))
			}
			ui.Column().Key("shell-main").
				Style(mainAttrs...).
				Children(props.Main)
		}
		if props.Inspector != nil {
			hMax := inspMax
			if panelBudget >= 0 {
				other := float32(0)
				if props.Sidebar != nil && !props.SidebarCollapsed {
					other = effSideW
				}
				roomMax := panelBudget - other
				if roomMax < 0 {
					roomMax = 0
				}
				if roomMax < hMax {
					hMax = roomMax
				}
			}
			hMin := inspMin
			if hMax < hMin {
				hMin = hMax
			}
			renderShellInspectorSlot(c, props, gap, effInspW, hMin, hMax, inspDef, inspectorManaged)
		}
	}

	if props.TitleBar == nil {
		return ui.Row().
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Padding(pad),
				style.Align(style.Stretch),
				style.Background(canvasBG),
				ui.Animate(&MotionColors),
			).
			Children(columns)
	}

	var bar ui.TitleBar
	if c != nil {
		bar = c.TitleBar().Get()
	}
	tbHeight := props.TitleBarHeight
	if tbHeight <= 0 {
		tbHeight = DefaultTitleBarHeight
	}
	if bar.Height > tbHeight {
		tbHeight = bar.Height
	}
	leftInset := pad + Space(1)
	if bar.Left > 0 {
		leftInset = bar.Left + pad
	}
	rightInset := pad + Space(1)
	if bar.Right > 0 {
		rightInset = bar.Right + pad
	}

	return ui.Column().
		Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(canvasBG),
			ui.Animate(&MotionColors),
		).
		Children(func() {
			ui.Row().Key("shell-titlebar").
				Style(
					style.Width(style.Fill),
					style.Height(tbHeight),
					style.Shrink(0),
					style.Padding(0, rightInset, 0, leftInset),
					style.Gap(Space(2)),
					style.Align(style.Center),
				).
				DragWindow().
				Children(props.TitleBar)

			ui.Row().Key("shell-body").
				Style(
					style.Grow(1),
					style.Width(style.Fill),
					style.MinHeight(0),
					style.Padding(0, pad, pad, pad),
					style.Align(style.Stretch),
				).
				Children(columns)
		})
}

func renderShellInspectorSlot(c *ui.Context, props ShellProps, gap, effInspW, inspMin, inspMax, inspDef float32, inspManaged bool) {
	if !props.InspectorOpen {
		ui.Box().Key("shell-inspector-slot").
			Style(
				style.Height(style.Fill),
				style.Shrink(0),
				style.ZIndex(10),
				style.Width(0),
			).
			IgnoreInput(true)
		return
	}

	slotAttrs := []style.Attr{
		style.Height(style.Fill),
		style.Shrink(0),
		style.ZIndex(10),
	}
	if gap > 0 {
		slotAttrs = append(slotAttrs, style.MarginLeft(gap))
	}

	ui.Box().Key("shell-inspector-slot").
		Style(slotAttrs...).
		Children(func() {
			resizing := false
			reset := false
			liveW := effInspW

			if props.OnInspectorResize != nil {
				curW := liveW
				if curW <= 0 {
					curW = inspDef
				}
				res := ResizeHandle(c, ResizeHandleProps{
					Edge:         ResizeEdgeLeft,
					CurrentWidth: curW,
					MinWidth:     inspMin,
					MaxWidth:     inspMax,
					DefaultWidth: inspDef,
					Label:        "调整检查器宽度",
					OnResize:     props.OnInspectorResize,
					OnReset:      props.OnInspectorReset,
				})
				res.Element.Key("shell-inspector-resize")
				if res.Resizing || res.Reset {
					resizing = res.Resizing
					reset = res.Reset
					liveW = res.Width
				}
			}

			ui.Box().Key("shell-inspector-inner").
				Style(
					style.Height(style.Fill),
					style.Shrink(0),
				).
				Children(func() {
					slotW := float32(0)
					if inspManaged {
						slotW = liveW
					}
					withShellInspectorSlot(c, slotW, resizing || reset, props.Inspector)
				})
		})
}

// TitleBarStripProps configures TitleBarStrip, a convenience content builder
// for ShellProps.TitleBar with real brand bitmap/font logo, title, and action slots.
type TitleBarStripProps struct {
	BrandImage     ui.ImageSource
	BrandImageSize float32
	FontLogo       ui.ImageSource
	FontLogoWidth  float32
	FontLogoHeight float32
	Title          string
	Subtitle       string
	Leading        func()
	Center         func()
	Trailing       func()
}

// TitleBarStrip renders a balanced horizontal layout for an immersive Shell TitleBar:
// leading real bitmap brand mark + font logo (or title), flexible drag spacer / center slot,
// and trailing compact utility controls.
func TitleBarStrip(c *ui.Context, props TitleBarStripProps) ui.Element {
	t := CurrentTokens(c)
	iconSize := props.BrandImageSize
	if iconSize <= 0 {
		iconSize = 22
	}
	logoH := props.FontLogoHeight
	if logoH <= 0 {
		logoH = 18
	}

	return ui.Row().
		Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Gap(Space(2)),
			style.Align(style.Center),
		).
		DragWindow().
		Children(func() {
			if hasImageSource(props.BrandImage) {
				imageFromSource(props.BrandImage).
					Fit(ui.Contain).
					Style(
						style.Width(iconSize),
						style.Height(iconSize),
						style.Shrink(0),
					)
			}
			if hasImageSource(props.FontLogo) {
				attrs := []style.Attr{
					style.Height(logoH),
					style.Shrink(0),
				}
				if props.FontLogoWidth > 0 {
					attrs = append(attrs, style.Width(props.FontLogoWidth))
				}
				imageFromSource(props.FontLogo).
					Fit(ui.Contain).
					Style(attrs...)
			} else if props.Title != "" {
				ui.Text(props.Title).Style(
					style.FontSize(t.Type.Body),
					style.FontWeight(style.Semibold),
					style.TextColor(t.TextPrimary),
					style.SingleLine(true),
				)
			}
			if props.Subtitle != "" {
				ui.Text(props.Subtitle).Style(
					style.FontSize(t.Type.Meta),
					style.TextColor(t.TextMuted),
					style.SingleLine(true),
				)
			}
			if props.Leading != nil {
				props.Leading()
			}
			ui.Spacer()
			if props.Center != nil {
				props.Center()
				ui.Spacer()
			}
			if props.Trailing != nil {
				ui.Row().
					Style(
						style.Gap(Space(1)+2),
						style.Align(style.Center),
						style.Shrink(0),
					).
					Children(props.Trailing)
			}
		})
}

// HeaderBarProps configures HeaderBar, the top command bar inside a main island.
type HeaderBarProps struct {
	Title             string
	Subtitle          string
	ShowSidebarToggle bool
	SidebarCollapsed  bool
	OnToggleSidebar   func()
	Leading           func()
	Trailing          func()
}

// HeaderBar renders a clean, borderless Tinadec command bar floating directly
// on the immersive center stage (scaling cleanly with typography, no bottom divider).
func HeaderBar(c *ui.Context, props HeaderBarProps) ui.Element {
	t := CurrentTokens(c)
	headerAttrs := []style.Attr{
		style.Width(style.Fill),
		style.MinHeight(t.ScaledHeight(HeaderBarHeight + 4)),
		style.Shrink(0),
		style.Padding(t.ScaledHeight(Space(1)+2), Space(4)),
		style.Gap(Space(3)),
		style.Align(style.Center),
	}
	if t.SurfaceMaterial != SurfaceMaterialNone {
		headerAttrs = append(headerAttrs, style.Radius(RadiusIsland))
	}
	bar := ui.Row().Style(headerAttrs...)
	ApplySurfaceMaterial(bar, t, SurfaceHeader)
	return bar.
		Children(func() {
			if props.ShowSidebarToggle && props.OnToggleSidebar != nil {
				tip := "折叠侧边栏"
				if props.SidebarCollapsed {
					tip = "展开侧边栏"
				}
				IconButton(c, IconSidebar, tip, props.OnToggleSidebar)
			}
			if props.Leading != nil {
				props.Leading()
			}
			ui.Column().
				Style(
					style.Gap(1),
					style.MinWidth(0),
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
			ui.Spacer()
			if props.Trailing != nil {
				ui.Row().
					Style(
						style.Gap(Space(2)),
						style.Align(style.Center),
					).
					Children(props.Trailing)
			}
		})
}

// SearchInputProps configures SearchInput.
type SearchInputProps struct {
	Query       *string
	Placeholder string
	Label       string
	Width       float32
	OnChange    func(string)
	OnSubmit    func(string)
}

// SearchInput renders a Tinadec-styled search field wrapping MyGo's native
// ui.SearchField so keyboard editing, clear button, Escape-to-clear, and
// accessibility work natively.
func SearchInput(c *ui.Context, props SearchInputProps) ui.Element {
	t := CurrentTokens(c)
	q := props.Query
	if q == nil {
		var empty string
		q = &empty
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "搜索…"
	}
	label := props.Label
	if label == "" {
		label = placeholder
	}

	attrs := []style.Attr{
		style.Height(t.ScaledHeight(HeightMD + 2)),
		style.FontSize(t.Type.Body),
		style.Radius(RadiusControlMD),
		style.Background(t.ControlSurface()),
	}
	if t.Dark {
		attrs = append(attrs, style.Shadow(
			style.BoxShadow{X: 0, Y: 1, Blur: 4, Spread: 0, Color: style.RGBA(0, 0, 0, 0.22)},
			style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.05), Inset: true},
		))
	} else {
		attrs = append(attrs, style.Shadow(
			style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.RGBA(0, 0, 0, 0.05)},
		))
	}
	if props.Width > 0 {
		attrs = append(attrs, style.Width(props.Width))
	}

	sig := ui.NewSignal(*q)
	field := ui.SearchField(sig).Placeholder(placeholder)
	field.Style(attrs...).Label(label)
	field.OnChange(func() {
		v := sig.Get()
		*q = v
		if props.OnChange != nil {
			props.OnChange(v)
		}
	})
	if props.OnSubmit != nil {
		field.OnSubmit(func() {
			v := sig.Get()
			*q = v
			props.OnSubmit(v)
		})
	}
	return field.Element
}

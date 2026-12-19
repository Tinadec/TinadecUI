package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SubSidebarItem represents a selectable navigation entry inside SubSidebar.
type SubSidebarItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Count    int
	Badge    string
	Alert    bool
	Disabled bool
}

// SubSidebarGroup groups related SubSidebarItems under an optional quiet heading.
type SubSidebarGroup struct {
	Title string
	Items []SubSidebarItem
}

// SubSidebarState tracks the collapsed state and configured width of SubSidebar.
type SubSidebarState struct {
	Collapsed bool
	Width     float32
}

// Toggle flips the sidebar's Collapsed flag.
func (s *SubSidebarState) Toggle() {
	s.Collapsed = !s.Collapsed
}

// EffectiveWidth returns 0 when collapsed, or the configured width (defaulting
// to SubSidebarWidth = 228 DIPs) when expanded.
func (s SubSidebarState) EffectiveWidth() float32 {
	if s.Collapsed {
		return 0
	}
	if s.Width > 0 {
		return s.Width
	}
	return SubSidebarWidth
}

// SubSidebarProps configures SubSidebar, the collapsible secondary contextual sidebar.
type SubSidebarProps struct {
	Title       string
	Subtitle    string
	Collapsed   bool
	CollapsedFn func() bool
	Width       float32
	WidthFn     func() float32
	// Resizing bypasses the SpringPanel width spring while actively dragging so
	// the island tracks the pointer at 0ms latency; releasing restores SpringPanel.
	Resizing bool
	Groups     []SubSidebarGroup
	ActiveID   string
	ActiveIDFn func() string
	OnSelect   func(id string)
	OnToggle func()
	Footer   func()
}

// navRowActiveMatch is the shared Match identity for the sliding active
// selection capsule inside SubSidebar.
type navRowActiveMatch struct{}

// SubSidebar renders the collapsible contextual sidebar (~220–240px) inside a
// floating island.
func SubSidebar(c *ui.Context, props SubSidebarProps) ui.Element {
	t := CurrentTokens(c)
	meta := currentShellMeta(c)

	isReactive := props.CollapsedFn != nil || props.WidthFn != nil || meta.sidebarCollapsedFn != nil || meta.sidebarWidthFn != nil
	if isReactive {
		isCollapsed := func() bool {
			if props.CollapsedFn != nil {
				return props.CollapsedFn()
			}
			if meta.sidebarCollapsedFn != nil {
				return meta.sidebarCollapsedFn()
			}
			return props.Collapsed
		}
		getWidth := func() float32 {
			if meta.inShellSidebar && meta.sidebarWidthFn != nil {
				if w := meta.sidebarWidthFn(); w > 0 {
					return w
				}
			}
			if props.WidthFn != nil {
				if w := props.WidthFn(); w > 0 {
					return w
				}
			}
			if props.Width > 0 {
				return props.Width
			}
			return SubSidebarWidth
		}
		isSnapping := func() bool {
			if props.Resizing || meta.sidebarSnapWidth {
				return true
			}
			if meta.sidebarSnapWidthFn != nil {
				return meta.sidebarSnapWidthFn()
			}
			return false
		}
		if meta.inShellSidebar && meta.sidebarCollapsedFn != nil {
			panel := ui.Box().
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Shrink(0),
					style.Overflow(style.Clip),
					style.Radius(RadiusIsland),
					style.Background(t.SidebarSurface()),
					ui.Animate(&MotionColors),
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
						Children(func() {
							renderSubSidebarBody(c, t, props)
						})
				})
		}
		panelAttrs := []style.Attr{
			style.Height(style.Fill),
			style.Shrink(0),
			style.Overflow(style.Clip),
			style.Width(func() float32 {
				if isCollapsed() {
					return 0
				}
				return getWidth()
			}),
			style.Radius(RadiusIsland),
			style.Background(t.SidebarSurface()),
			style.When(func() bool { return !isSnapping() }, ui.Animate(&ui.Transition{
				Animation: SpringPanel,
				Width:     true,
				Colors:    true,
				Shadow:    true,
			})),
			style.When(isSnapping, ui.Animate(&MotionColors)),
			islandElevationAttr(t),
		}
		if meta.inShellSidebar {
			if meta.sidebarLeadGap > 0 {
				lead := meta.sidebarLeadGap
				panelAttrs = append(panelAttrs, style.MarginLeft(func() float32 {
					if isCollapsed() {
						return 0
					}
					return lead
				}))
			}
			if meta.sidebarTrailGap > 0 {
				trail := meta.sidebarTrailGap
				panelAttrs = append(panelAttrs, style.MarginRight(func() float32 {
					if isCollapsed() {
						return 0
					}
					return trail
				}))
			}
		}
		panel := ui.Box().
			Style(panelAttrs...)
		ApplySurfaceMaterial(panel, t, SurfaceChrome)
		return panel.
			Children(func() {
				ui.Column().
					Style(
						style.Width(getWidth),
						style.Height(style.Fill),
						style.Shrink(0),
					).
					Children(func() {
						renderSubSidebarBody(c, t, props)
					})
			})
	}

	fullW := props.Width
	if meta.inShellSidebar && meta.sidebarWidth > 0 {
		fullW = meta.sidebarWidth
	}
	if fullW <= 0 {
		fullW = SubSidebarWidth
	}

	if props.Collapsed {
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

	panelAttrs := []style.Attr{
		style.Height(style.Fill),
		style.Shrink(0),
		style.Overflow(style.Clip),
		style.Width(fullW),
		style.Radius(RadiusIsland),
		style.Background(t.SidebarSurface()),
		ui.Animate(&MotionColors),
	}
	if meta.inShellSidebar {
		if meta.sidebarLeadGap > 0 {
			panelAttrs = append(panelAttrs, style.MarginLeft(meta.sidebarLeadGap))
		}
		if meta.sidebarTrailGap > 0 {
			panelAttrs = append(panelAttrs, style.MarginRight(meta.sidebarTrailGap))
		}
	}
	if fullW > 8 {
		panelAttrs = append(panelAttrs, islandElevationAttr(t))
	}

	panel := ui.Box().
		Style(panelAttrs...)
	ApplySurfaceMaterial(panel, t, SurfaceChrome)
	return panel.
		Children(func() {
			ui.Column().
				Style(
					style.Width(fullW),
					style.Height(style.Fill),
					style.Shrink(0),
				).
				Children(func() {
					renderSubSidebarBody(c, t, props)
				})
		})
}

func renderSubSidebarBody(c *ui.Context, t Tokens, props SubSidebarProps) {
					if props.Title != "" || props.OnToggle != nil {
						ui.Row().
							Style(
								style.Width(style.Fill),
								style.MinHeight(t.ScaledHeight(HeaderBarHeight+2)),
								style.Padding(Space(2), Space(3), Space(1)),
								style.Gap(Space(2)),
								style.Align(style.Center),
								style.Shrink(0),
							).
							Children(func() {
								ui.Column().
									Style(
										style.Grow(1),
										style.MinWidth(0),
										style.Gap(1),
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
								if props.OnToggle != nil {
									IconButton(c, IconChevronLeft, "折叠侧边栏", props.OnToggle)
								}
							})
					}

					ui.ScrollView().
						Style(
							style.Grow(1),
							style.Width(style.Fill),
							style.Padding(Space(2)),
							style.Gap(Space(3)),
						).
						Children(func() {
							for gi, group := range props.Groups {
								ui.Column().Key("grp-"+itoa(gi)+"-"+group.Title).
									Style(
										style.Width(style.Fill),
										style.Gap(2),
									).
									Children(func() {
										if group.Title != "" {
											ui.Text(group.Title).
												Style(
													style.FontSize(t.Type.Meta),
													style.FontWeight(style.Medium),
													style.TextColor(t.TextMuted),
													style.Padding(Space(1), Space(2), Space(1)),
												)
										}
										for _, item := range group.Items {
											item := item
											var onClick func()
											if !item.Disabled && props.OnSelect != nil {
												onClick = func() { props.OnSelect(item.ID) }
											}
											if props.ActiveIDFn != nil {
												activeFn := props.ActiveIDFn
												id := item.ID
												NavRowReactive(c, item, func() bool { return activeFn() == id }, onClick).Key("nav-" + item.ID)
											} else {
												NavRow(c, item, item.ID == props.ActiveID, onClick).Key("nav-" + item.ID)
											}
										}
									})
							}
						})

					if props.Footer != nil {
						ui.Column().
							Style(
								style.Width(style.Fill),
								style.Padding(Space(3)),
								style.Shrink(0),
							).
							Children(props.Footer)
					}
}

// NavRow renders a single interactive navigation item inside a SubSidebar,
// featuring a Match-morphed active selection capsule, Oklab hover/text color
// transitions, and tactile press micro-scale feedback.
func NavRow(c *ui.Context, item SubSidebarItem, active bool, onClick func()) ui.Element {
	t := CurrentTokens(c)
	iconSz := t.ScaledHeight(16)

	pillBG := t.AccentSoft
	if t.Preset == AccentZinc {
		pillBG = t.Selected
	}

	baseFG := t.TextSecondary
	weight := style.Regular
	if active {
		if t.Preset == AccentZinc {
			baseFG = t.TextPrimary
		} else {
			baseFG = t.AccentInk()
		}
		weight = style.Semibold
	} else if item.Disabled {
		baseFG = t.TextMuted
	}

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.MinHeight(t.ScaledHeight(HeightSM + 6)),
		style.Padding(t.ScaledHeight(4), Space(2)+2),
		style.Radius(RadiusControl),
		style.Align(style.Center),
		style.Gap(Space(2)),
		style.TextColor(baseFG),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Pose:      true,
		}),
	}
	if !item.Disabled {
		attrs = append(attrs,
			style.Cursor(style.CursorPointer),
			style.Pressed(style.Scale(0.985)),
		)
		if !active {
			attrs = append(attrs, style.Hover(
				style.Background(t.Hover),
				style.TextColor(t.TextPrimary),
			))
		}
	}

	el := ui.Row().Style(attrs...)

	el.Children(func() {
		if active {
			ui.Box().Key("nav-pill-" + item.ID).
				Style(
					style.Position(style.Absolute),
					style.Top(0),
					style.Left(0),
					style.Right(0),
					style.Bottom(0),
					style.ZIndex(-1),
					style.Radius(RadiusControl),
					style.Background(pillBG),
					ui.Animate(&ui.Transition{
						Animation: SpringSnappy,
						Match:     navRowActiveMatch{},
						Colors:    true,
					}),
				).
				IgnoreInput(true)
		}

		if item.Icon != nil {
			ui.Icon(item.Icon).Style(
				style.Width(iconSz),
				style.Height(iconSz),
				style.Shrink(0),
			)
		}

		ui.Text(item.Label).Style(
			style.FontSize(t.Type.Body),
			style.FontWeight(weight),
			style.MaxLines(1),
			style.Grow(1),
		)

		if item.Alert {
			StatusDot(c, ToneDanger)
		}
		if item.Badge != "" {
			Badge(c, item.Badge, ToneNeutral)
		} else if item.Count > 0 {
			CountBadge(c, item.Count)
		}
	})

	if onClick != nil && !item.Disabled {
		el.Role(ui.RoleLink).Label(item.Label).OnClick(onClick)
	} else if item.Label != "" {
		el.Label(item.Label)
	}
	return el
}

// NavRowReactive renders a NavRow whose active state is driven by a reactive
// signal function, keeping the row mounted so the Match-morphed active capsule
// glides smoothly across rows with SpringSnappy.
func NavRowReactive(c *ui.Context, item SubSidebarItem, activeFn func() bool, onClick func()) ui.Element {
	if activeFn == nil {
		return NavRow(c, item, false, onClick)
	}
	t := CurrentTokens(c)
	iconSz := t.ScaledHeight(16)

	pillBG := t.AccentSoft
	if t.Preset == AccentZinc {
		pillBG = t.Selected
	}
	activeFG := t.AccentInk()
	if t.Preset == AccentZinc {
		activeFG = t.TextPrimary
	}
	inactiveFG := t.TextSecondary
	if item.Disabled {
		inactiveFG = t.TextMuted
	}

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.MinHeight(t.ScaledHeight(HeightSM + 6)),
		style.Padding(t.ScaledHeight(4), Space(2)+2),
		style.Radius(RadiusControl),
		style.Align(style.Center),
		style.Gap(Space(2)),
		style.TextColor(func() style.Color {
			if activeFn() {
				return activeFG
			}
			return inactiveFG
		}),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Pose:      true,
		}),
	}
	if !item.Disabled {
		attrs = append(attrs,
			style.Cursor(style.CursorPointer),
			style.Pressed(style.Scale(0.985)),
			style.When(func() bool { return !activeFn() }, style.Hover(
				style.Background(t.Hover),
				style.TextColor(t.TextPrimary),
			)),
		)
	}

	el := ui.Row().Style(attrs...)

	el.Children(func() {
		ui.Show(activeFn, func() {
			ui.Box().Key("nav-pill-" + item.ID).
				Style(
					style.Position(style.Absolute),
					style.Top(0),
					style.Left(0),
					style.Right(0),
					style.Bottom(0),
					style.ZIndex(-1),
					style.Radius(RadiusControl),
					style.Background(pillBG),
					ui.Animate(&ui.Transition{
						Animation: SpringSnappy,
						Match:     navRowActiveMatch{},
						Colors:    true,
					}),
				).
				IgnoreInput(true)
		})

		if item.Icon != nil {
			ui.Icon(item.Icon).Style(
				style.Width(iconSz),
				style.Height(iconSz),
				style.Shrink(0),
			)
		}

		ui.Text(item.Label).Style(
			style.FontSize(t.Type.Body),
			style.FontWeight(func() style.Weight {
				if activeFn() {
					return style.Semibold
				}
				return style.Regular
			}),
			style.MaxLines(1),
			style.Grow(1),
		)

		if item.Alert {
			StatusDot(c, ToneDanger)
		}
		if item.Badge != "" {
			Badge(c, item.Badge, ToneNeutral)
		} else if item.Count > 0 {
			CountBadge(c, item.Count)
		}
	})

	if onClick != nil && !item.Disabled {
		el.Role(ui.RoleLink).Label(item.Label).OnClick(onClick)
	} else if item.Label != "" {
		el.Label(item.Label)
	}
	return el
}

package tinadecui

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StageLayerTransition coordinates depth push/pop transitions between a base
// main-stage view and a pushed Focus Layer on the center stage.
//
// When focusActive becomes true, the base layer gently recedes (fade + subtle
// micro-scale) and yields input/accessibility while the Focus Layer rises with
// TinadecOffice island-enter GPU spring physics (Y: 20 -> 0, Scale: 0.976 -> 1,
// Opacity: 0 -> 1). Returning to base smoothly reverses the motion while the
// base view preserves its scroll state.
func StageLayerTransition(c *ui.Context, focusActive bool, focusKey string, base func(), focus func()) ui.Element {
	if focusKey == "" {
		focusKey = "focus"
	}

	return ui.Box().
		Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
		).
		Children(func() {
			baseAttrs := []style.Attr{
				style.Position(style.Absolute),
				style.Top(0),
				style.Left(0),
				style.Right(0),
				style.Bottom(0),
				style.MinWidth(0),
				style.MinHeight(0),
				style.Origin(0.5, 0.5),
				ui.Animate(&ui.Transition{
					Animation: SpringPanel,
					Opacity:   true,
					Pose:      true,
				}),
			}
			if focusActive {
				baseAttrs = append(baseAttrs,
					style.Opacity(0),
					style.Scale(0.984),
					style.Y(-6),
				)
			}

			baseLayer := ui.Column().Key("layer-base").Style(baseAttrs...)
			if focusActive {
				baseLayer.IgnoreInput(true).AccessHidden(true).Hidden(true)
			}
			if base != nil {
				baseLayer.Children(base)
			}

			if focusActive && focus != nil {
				ui.Column().Key("layer-focus-" + focusKey).
					Style(
						style.Position(style.Absolute),
						style.Top(0),
						style.Left(0),
						style.Right(0),
						style.Bottom(0),
						style.MinWidth(0),
						style.MinHeight(0),
						style.ZIndex(5),
						style.Origin(0.5, 0.5),
						style.Enter(style.Y(20), style.Scale(0.976), style.Opacity(0)),
						style.Exit(style.Y(-10), style.Scale(0.986), style.Opacity(0)),
						ui.Animate(&ui.Transition{
							Animation:    SpringPanel,
							Opacity:      true,
							Pose:         true,
							ExitDuration: 160 * time.Millisecond,
							ExitEase:     ui.EaseOut,
						}),
					).
					Children(focus)
			}
		})
}

// StageLayerTransitionReactive is the retained-UI counterpart of
// StageLayerTransition: it keeps baseLayer mounted across focus push/pop so the
// base stage smoothly recedes/returns with SpringPanel while the Focus Layer
// plays its full GPU Enter and Exit spring animations.
func StageLayerTransitionReactive(c *ui.Context, focusActiveFn func() bool, focusKeyFn func() string, base func(), focus func()) ui.Element {
	isActive := func() bool {
		return focusActiveFn != nil && focusActiveFn()
	}
	getKey := func() string {
		if focusKeyFn != nil {
			if k := focusKeyFn(); k != "" {
				return k
			}
		}
		return "focus"
	}

	return ui.Box().
		Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
		).
		Children(func() {
			baseLayer := ui.Column().Key("layer-base").
				Style(
					style.Position(style.Absolute),
					style.Top(0),
					style.Left(0),
					style.Right(0),
					style.Bottom(0),
					style.MinWidth(0),
					style.MinHeight(0),
					style.Origin(0.5, 0.5),
					style.Opacity(func() float32 {
						if isActive() {
							return 0
						}
						return 1
					}),
					style.Scale(func() float32 {
						if isActive() {
							return 0.984
						}
						return 1
					}),
					style.Y(func() float32 {
						if isActive() {
							return -6
						}
						return 0
					}),
					ui.Animate(&ui.Transition{
						Animation: SpringPanel,
						Opacity:   true,
						Pose:      true,
					}),
				).
				IgnoreInput(isActive).
				AccessHidden(isActive)
			if base != nil {
				baseLayer.Children(base)
			}

			ui.Show(isActive, func() {
				ui.DynamicOn(getKey, func(key string) {
					ui.Column().Key("layer-focus-" + key).
						Style(
							style.Position(style.Absolute),
							style.Top(0),
							style.Left(0),
							style.Right(0),
							style.Bottom(0),
							style.MinWidth(0),
							style.MinHeight(0),
							style.ZIndex(5),
							style.Origin(0.5, 0.5),
							style.Enter(style.Y(20), style.Scale(0.976), style.Opacity(0)),
							style.Exit(style.Y(-10), style.Scale(0.986), style.Opacity(0)),
							ui.Animate(&ui.Transition{
								Animation:    SpringPanel,
								Opacity:      true,
								Pose:         true,
								ExitDuration: 160 * time.Millisecond,
								ExitEase:     ui.EaseOut,
							}),
						).
						Children(func() {
							if focus != nil {
								focus()
							}
						})
				})
			})
		})
}

// FocusStageViewProps configures FocusStageView, a restrained Floating Large
// Island Card pushed onto the center stage for structured details, articles,
// and workspaces (12px corner radius, soft GPU elevation shadow, visible
// breathing margin over the immersive/vibrancy canvas, zero heavy borders).
type FocusStageViewProps struct {
	Title            string
	Subtitle         string
	BackLabel        string
	OnBack           func()
	SwitchDrawerTip  string
	OnSwitchToDrawer func()
	HeaderTrailing   func()
	// MaxContentWidth centers the scrollable body within a comfortable optimal
	// reading measure (e.g. 760 DIPs for long-form articles) when > 0.
	MaxContentWidth float32
	Body            func()
	Footer          func()
}

// FocusStageView renders a spacious Floating Large Island Card floating over
// the immersive/vibrancy canvas with breathing margin, inner top bar
// (`← 返回` + title/subtitle + right-side "切换为侧边分栏" icon button),
// scrollable body, and optional pinned footer.
func FocusStageView(c *ui.Context, props FocusStageViewProps) ui.Element {
	t := CurrentTokens(c)
	backLabel := props.BackLabel
	if backLabel == "" {
		backLabel = "返回"
	}
	switchTip := props.SwitchDrawerTip
	if switchTip == "" {
		switchTip = "切换为侧边分栏"
	}

	return ui.Box().
		Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Padding(Space(2), Space(2), Space(2), Space(2)),
		).
		Children(func() {
			island := ui.Column().Key("focus-large-island").
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.MinWidth(0),
					style.MinHeight(0),
					style.Radius(RadiusIsland),
					style.Background(t.Panel),
					style.Overflow(style.Clip),
					ui.Animate(&MotionColors),
					islandElevationAttr(t),
				)
			ApplySurfaceMaterial(island, t, SurfaceChrome)
			island.
				Children(func() {
					// Inner top bar (clean breathing room, zero heavy divider line)
					ui.Row().Key("focus-topbar").
						Style(
							style.Width(style.Fill),
							style.MinHeight(t.ScaledHeight(HeaderBarHeight+6)),
							style.Padding(Space(2), Space(4)),
							style.Gap(Space(3)),
							style.Align(style.Center),
							style.Shrink(0),
						).
						Children(func() {
							if props.OnBack != nil {
								ButtonWith(c, backLabel, ButtonOptions{
									Variant: ButtonGhost,
									Size:    SizeSM,
									Icon:    IconArrowLeft,
									Tooltip: backLabel + " (Esc)",
									OnClick: props.OnBack,
								}).Key("focus-back-btn")
							}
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
							if props.HeaderTrailing != nil {
								ui.Row().
									Style(
										style.Gap(Space(2)),
										style.Align(style.Center),
										style.Shrink(0),
									).
									Children(props.HeaderTrailing)
							}
							if props.OnSwitchToDrawer != nil {
								IconButton(c, IconPanelRight, switchTip, props.OnSwitchToDrawer).Key("focus-to-drawer-btn")
							}
						})

					// Scrollable content body
					ui.ScrollView().Key("focus-scroll").
						Style(
							style.Grow(1),
							style.Width(style.Fill),
							style.Padding(Space(2), Space(5), Space(5)),
							style.Gap(Space(4)),
						).
						Children(func() {
							if props.Body == nil {
								return
							}
							if props.MaxContentWidth > 0 {
								ui.Row().
									Style(
										style.Width(style.Fill),
										style.Justify(style.Center),
									).
									Children(func() {
										ui.Column().
											Style(
												style.Grow(1),
												style.MaxWidth(props.MaxContentWidth),
												style.MinWidth(0),
												style.Gap(Space(4)),
											).
											Children(props.Body)
									})
							} else {
								ui.Column().
									Style(
										style.Width(style.Fill),
										style.MinWidth(0),
										style.Gap(Space(4)),
									).
									Children(props.Body)
							}
						})

					// Optional pinned footer
					if props.Footer != nil {
						ui.Row().Key("focus-footer").
							Style(
								style.Width(style.Fill),
								style.Padding(Space(3), Space(5)),
								style.Gap(Space(2)),
								style.Align(style.Center),
								style.Shrink(0),
							).
							Children(func() {
								if props.MaxContentWidth > 0 {
									ui.Row().
										Style(
											style.Width(style.Fill),
											style.Justify(style.Center),
										).
										Children(func() {
											ui.Row().
												Style(
													style.Grow(1),
													style.MaxWidth(props.MaxContentWidth),
													style.MinWidth(0),
													style.Gap(Space(2)),
													style.Align(style.Center),
												).
												Children(props.Footer)
										})
								} else {
									props.Footer()
								}
							})
					}
				})
		})
}

// FocusPairedIslandProps configures FocusPairedIslandView, matching
// TinadecOffice / TinadecDenv SettingsPage's paired floating island geometry
// (left grouped navigation island + right content island floating over the
// immersive/vibrancy canvas with visible breathing margin).
type FocusPairedIslandProps struct {
	NavTitle         string
	NavSubtitle      string
	NavWidth         float32
	Groups           []SubSidebarGroup
	ActiveID         string
	OnSelect         func(id string)
	ContentTitle     string
	ContentSubtitle  string
	BackLabel        string
	OnBack           func()
	SwitchDrawerTip  string
	OnSwitchToDrawer func()
	Body             func()
}

// FocusPairedIslandView renders a paired left-nav island + right-content island
// Focus Layer floating cleanly over the immersive/vibrancy canvas.
func FocusPairedIslandView(c *ui.Context, props FocusPairedIslandProps) ui.Element {
	t := CurrentTokens(c)
	navW := props.NavWidth
	if navW <= 0 {
		navW = 216
	}
	backLabel := props.BackLabel
	if backLabel == "" {
		backLabel = "返回"
	}
	switchTip := props.SwitchDrawerTip
	if switchTip == "" {
		switchTip = "切换为侧边分栏"
	}

	return ui.Row().
		Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Padding(Space(2)),
			style.Gap(Space(2)),
			style.Align(style.Stretch),
		).
		Children(func() {
			// Left grouped navigation island
			leftIsland := ui.Column().Key("focus-paired-nav").
				Style(
					style.Width(navW),
					style.Height(style.Fill),
					style.Shrink(0),
					style.Radius(RadiusIsland),
					style.Background(t.Panel),
					style.Overflow(style.Clip),
					ui.Animate(&MotionColors),
					islandElevationAttr(t),
				)
			ApplySurfaceMaterial(leftIsland, t, SurfaceChrome)
			leftIsland.
				Children(func() {
					ui.Row().
						Style(
							style.Width(style.Fill),
							style.MinHeight(t.ScaledHeight(HeaderBarHeight+6)),
							style.Padding(Space(2), Space(3)),
							style.Gap(Space(2)),
							style.Align(style.Center),
							style.Shrink(0),
						).
						Children(func() {
							if props.OnBack != nil {
								ButtonWith(c, backLabel, ButtonOptions{
									Variant: ButtonGhost,
									Size:    SizeSM,
									Icon:    IconArrowLeft,
									Tooltip: backLabel + " (Esc)",
									OnClick: props.OnBack,
								}).Key("focus-back-btn")
							}
							if props.NavTitle != "" {
								ui.Text(props.NavTitle).Style(
									style.FontSize(t.Type.Section),
									style.FontWeight(style.Semibold),
									style.TextColor(t.TextPrimary),
									style.MaxLines(1),
								)
							}
						})

					ui.ScrollView().Key("focus-paired-nav-scroll").
						Style(
							style.Grow(1),
							style.Width(style.Fill),
							style.Padding(Space(1), Space(2), Space(3)),
							style.Gap(Space(3)),
						).
						Children(func() {
							for gi, group := range props.Groups {
								ui.Column().Key("fgrp-"+itoa(gi)+"-"+group.Title).
									Style(
										style.Width(style.Fill),
										style.Gap(2),
									).
									Children(func() {
										if group.Title != "" {
											ui.Text(group.Title).Style(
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
											NavRow(c, item, item.ID == props.ActiveID, onClick).Key("fnav-" + item.ID)
										}
									})
							}
						})
				})

			// Right spacious content island
			rightIsland := ui.Column().Key("focus-paired-content").
				Style(
					style.Grow(1),
					style.MinWidth(0),
					style.Height(style.Fill),
					style.Radius(RadiusIsland),
					style.Background(t.Panel),
					style.Overflow(style.Clip),
					ui.Animate(&MotionColors),
					islandElevationAttr(t),
				)
			ApplySurfaceMaterial(rightIsland, t, SurfaceChrome)
			rightIsland.
				Children(func() {
					ui.Row().Key("focus-paired-topbar").
						Style(
							style.Width(style.Fill),
							style.MinHeight(t.ScaledHeight(HeaderBarHeight+6)),
							style.Padding(Space(2), Space(5)),
							style.Gap(Space(3)),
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
									if props.ContentTitle != "" {
										ui.Text(props.ContentTitle).
											Style(
												style.FontSize(t.Type.Section),
												style.FontWeight(style.Semibold),
												style.TextColor(t.TextPrimary),
												style.MaxLines(1),
											).
											ContentTransition(ui.ContentTransition{Animation: SpringStage})
									}
									if props.ContentSubtitle != "" {
										ui.Text(props.ContentSubtitle).
											Style(
												style.FontSize(t.Type.Meta),
												style.TextColor(t.TextMuted),
												style.MaxLines(1),
											).
											ContentTransition(ui.ContentTransition{Animation: SpringStage})
									}
								})
							if props.OnSwitchToDrawer != nil {
								IconButton(c, IconPanelRight, switchTip, props.OnSwitchToDrawer).Key("focus-to-drawer-btn")
							}
						})

					ui.ScrollView().Key("focus-paired-body-scroll").
						Style(
							style.Grow(1),
							style.Width(style.Fill),
							style.Padding(Space(2), Space(5), Space(5)),
							style.Gap(Space(4)),
						).
						Children(func() {
							if props.Body != nil {
								ui.Column().
									Style(
										style.Width(style.Fill),
										style.MaxWidth(760),
										style.MinWidth(0),
										style.Gap(Space(4)),
									).
									Children(props.Body)
							}
						})
				})
		})
}

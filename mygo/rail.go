package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavRailItem describes one primary section button in the Plan B left NavRail.
type NavRailItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Badge    string
	Shortcut string
}

// NavRailProps configures NavRail, the ultra-narrow (~64px) primary navigation column.
type NavRailProps struct {
	BrandText    string
	BrandTooltip string
	BrandIcon    *ui.SVG
	BrandImage   ui.ImageSource
	HideBrand    bool
	Items        []NavRailItem
	ActiveID     string
	ActiveIDFn   func() string
	OnSelect     func(id string)
	Bottom       func()
	Width        float32
}

// navRailActiveMatch is the shared Match identity that glides the active
// selection capsule smoothly between primary items in NavRail.
type navRailActiveMatch struct{}

// NavRail renders the Plan B ultra-narrow primary left rail (~64px):
// optional top Brand emblem (real bitmap image, SVG icon, or text), middle
// section icon buttons with a Match-morphed sliding selection capsule
// (no redundant edge indicator bar), and a bottom pinned utility slot.
func NavRail(c *ui.Context, props NavRailProps) ui.Element {
	t := CurrentTokens(c)
	w := props.Width
	if w <= 0 {
		w = NavRailWidth
	}
	hasBrandImg := hasImageSource(props.BrandImage)
	showBrand := !props.HideBrand && (hasBrandImg || props.BrandIcon != nil || props.BrandText != "")
	brandTip := props.BrandTooltip
	if brandTip == "" {
		brandTip = props.BrandText
	}

	pillBG := t.AccentSoft
	if t.Preset == AccentZinc {
		pillBG = t.Selected
	}

	rail := ui.Column().
		Style(
			style.Width(w),
			style.Height(style.Fill),
			style.Shrink(0),
			style.Padding(Space(3), Space(2)),
			style.Gap(Space(2)),
			style.Align(style.Center),
			style.Radius(RadiusIsland),
			style.Background(t.RailSurface()),
			ui.Animate(&MotionColors),
			islandElevationAttr(t),
		)
	ApplySurfaceMaterial(rail, t, SurfaceChrome)
	return rail.
		Children(func() {
			if showBrand {
				if hasBrandImg {
					brandImg := imageFromSource(props.BrandImage).Fit(ui.Contain)
					brandImg.Style(
						style.Width(36),
						style.Height(36),
						style.Shrink(0),
					)
					if brandTip != "" {
						brandImg.Tooltip(brandTip).Label(brandTip)
					}
				} else {
					brand := ui.Box().
						Style(
							style.Width(38),
							style.Height(38),
							style.Radius(RadiusControlMD),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Overflow(style.Clip),
							style.Background(t.Accent),
						)
					if brandTip != "" {
						brand.Tooltip(brandTip).Label(brandTip)
					}
					brand.Children(func() {
						if props.BrandIcon != nil {
							ui.Icon(props.BrandIcon).Style(
								style.Width(18),
								style.Height(18),
								style.TextColor(t.AccentText),
							)
						} else {
							ui.Text(props.BrandText).Style(
								style.FontSize(t.Type.Compact),
								style.FontWeight(style.Bold),
								style.TextColor(t.AccentText),
								style.SingleLine(true),
							)
						}
					})
				}

				ui.Box().Style(style.Height(Space(2)))
			}

			// Middle primary section switcher (Match-gliding capsule block; no extra vertical bar)
			activeGlyph := t.AccentInk()
			if t.Preset == AccentZinc {
				activeGlyph = t.TextPrimary
			}
			for _, item := range props.Items {
				item := item
				tip := item.Label
				if item.Shortcut != "" {
					tip = item.Label + " (" + item.Shortcut + ")"
				}

				if props.ActiveIDFn != nil {
					isActive := func() bool { return props.ActiveIDFn() == item.ID }
					btn := ui.Box().Key("rail-"+item.ID).
						Style(
							style.Width(40),
							style.Height(40),
							style.Radius(RadiusControlMD),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Cursor(style.CursorPointer),
							style.TextColor(func() style.Color {
								if isActive() {
									return activeGlyph
								}
								return t.TextSecondary
							}),
							style.Origin(0.5, 0.5),
							style.Pressed(style.Scale(0.93)),
							style.When(func() bool { return !isActive() }, style.Hover(
								style.Background(t.Hover),
								style.TextColor(t.TextPrimary),
							)),
							ui.Animate(&ui.Transition{
								Animation: SpringMicro,
								Colors:    true,
								Pose:      true,
							}),
						).
						Role(ui.RoleLink).
						Label(item.Label).
						Tooltip(tip)

					btn.Children(func() {
						ui.Show(isActive, func() {
							ui.Box().Key("rail-pill-"+item.ID).
								Style(
									style.Position(style.Absolute),
									style.Top(0),
									style.Left(0),
									style.Right(0),
									style.Bottom(0),
									style.ZIndex(-1),
									style.Radius(RadiusControlMD),
									style.Background(pillBG),
									ui.Animate(&ui.Transition{
										Animation: SpringSnappy,
										Match:     navRailActiveMatch{},
										Colors:    true,
										Shadow:    true,
									}),
								).
								IgnoreInput(true)
						})
						if item.Icon != nil {
							ui.Icon(item.Icon).Style(
								style.Width(18),
								style.Height(18),
							)
						} else {
							ui.Text(Initials(item.Label)).Style(
								style.FontSize(t.Type.Compact),
								style.FontWeight(style.Semibold),
							)
						}
						if item.Badge != "" {
							ui.Box().Style(
								style.Position(style.Absolute),
								style.Top(4),
								style.Right(4),
								style.MinWidth(8),
								style.Height(8),
								style.Radius(RadiusPill),
								style.Background(t.Accent),
							)
						}
					})
					if props.OnSelect != nil {
						btn.OnClick(func() { props.OnSelect(item.ID) })
					}
					continue
				}

				active := item.ID == props.ActiveID
				glyphBase := t.TextSecondary
				if active {
					glyphBase = activeGlyph
				}

				btnAttrs := []style.Attr{
					style.Width(40),
					style.Height(40),
					style.Radius(RadiusControlMD),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Cursor(style.CursorPointer),
					style.TextColor(glyphBase),
					style.Origin(0.5, 0.5),
					style.Pressed(style.Scale(0.93)),
					ui.Animate(&ui.Transition{
						Animation: SpringMicro,
						Colors:    true,
						Pose:      true,
					}),
				}
				if !active {
					btnAttrs = append(btnAttrs, style.Hover(
						style.Background(t.Hover),
						style.TextColor(t.TextPrimary),
					))
				}

				btn := ui.Box().Key("rail-" + item.ID).
					Style(btnAttrs...).
					Role(ui.RoleLink).
					Label(item.Label).
					Tooltip(tip)

				btn.Children(func() {
					if active {
						ui.Box().Key("rail-pill-" + item.ID).
							Style(
								style.Position(style.Absolute),
								style.Top(0),
								style.Left(0),
								style.Right(0),
								style.Bottom(0),
								style.ZIndex(-1),
								style.Radius(RadiusControlMD),
								style.Background(pillBG),
								ui.Animate(&ui.Transition{
									Animation: SpringSnappy,
									Match:     navRailActiveMatch{},
									Colors:    true,
									Shadow:    true,
								}),
							).
							IgnoreInput(true)
					}
					if item.Icon != nil {
						ui.Icon(item.Icon).Style(
							style.Width(18),
							style.Height(18),
						)
					} else {
						ui.Text(Initials(item.Label)).Style(
							style.FontSize(t.Type.Compact),
							style.FontWeight(style.Semibold),
						)
					}
					if item.Badge != "" {
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Top(4),
							style.Right(4),
							style.MinWidth(8),
							style.Height(8),
							style.Radius(RadiusPill),
							style.Background(t.Accent),
						)
					}
				})
				if props.OnSelect != nil {
					btn.OnClick(func() { props.OnSelect(item.ID) })
				}
			}

			ui.Spacer()

			// Bottom pinned utility area (separated cleanly by flexible whitespace)
			if props.Bottom != nil {
				ui.Column().
					Style(
						style.Width(style.Fill),
						style.Padding(Space(2), 0, 0, 0),
						style.Gap(Space(2)),
						style.Align(style.Center),
					).
					Children(props.Bottom)
			}
		})
}

// RailActionButton renders a 38x38 icon utility button suited for NavRail's Bottom slot.
func RailActionButton(c *ui.Context, icon *ui.SVG, tip string, active bool, onClick func()) ui.Element {
	t := CurrentTokens(c)

	baseBG := style.Transparent
	baseFG := t.TextSecondary
	if active {
		if t.Preset == AccentZinc {
			baseBG = t.Selected
			baseFG = t.TextPrimary
		} else {
			baseBG = t.AccentSoft
			baseFG = t.AccentInk()
		}
	}

	attrs := []style.Attr{
		style.Width(38),
		style.Height(38),
		style.Radius(RadiusControlMD),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.TextColor(baseFG),
		style.Origin(0.5, 0.5),
		style.Pressed(style.Scale(0.93)),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Pose:      true,
		}),
	}
	if baseBG.A != 0 {
		attrs = append(attrs, style.Background(baseBG))
	}
	if !active {
		attrs = append(attrs, style.Hover(
			style.Background(t.Hover),
			style.TextColor(t.TextPrimary),
		))
	}

	btn := ui.Box().
		Style(attrs...).
		Role(ui.RoleButton)

	if tip != "" {
		btn.Tooltip(tip).Label(tip)
	}

	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				style.Width(16),
				style.Height(16),
			)
		}
	})
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

// RailActionButtonReactive renders a 38x38 NavRail utility button whose active
// state follows activeFn without remounting the surrounding NavRail, preserving
// smooth SpringMicro color and scale animations.
func RailActionButtonReactive(c *ui.Context, icon *ui.SVG, tip string, activeFn func() bool, onClick func()) ui.Element {
	t := CurrentTokens(c)
	activeBG := t.AccentSoft
	activeFG := t.AccentInk()
	if t.Preset == AccentZinc {
		activeBG = t.Selected
		activeFG = t.TextPrimary
	}

	btn := ui.Box().
		Style(
			style.Width(38),
			style.Height(38),
			style.Radius(RadiusControlMD),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Cursor(style.CursorPointer),
			style.Background(func() style.Color {
				if activeFn != nil && activeFn() {
					return activeBG
				}
				return style.Transparent
			}),
			style.TextColor(func() style.Color {
				if activeFn != nil && activeFn() {
					return activeFG
				}
				return t.TextSecondary
			}),
			style.Origin(0.5, 0.5),
			style.Pressed(style.Scale(0.93)),
			style.When(func() bool { return activeFn == nil || !activeFn() }, style.Hover(
				style.Background(t.Hover),
				style.TextColor(t.TextPrimary),
			)),
			ui.Animate(&ui.Transition{
				Animation: SpringMicro,
				Colors:    true,
				Pose:      true,
			}),
		).
		Role(ui.RoleButton)

	if tip != "" {
		btn.Tooltip(tip).Label(tip)
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				style.Width(16),
				style.Height(16),
			)
		}
	})
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

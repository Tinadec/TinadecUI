package tinadecui

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScreenshotItem represents one promo screenshot or visual gallery slide used
// by ScreenshotsCarousel and LightboxOverlay.
type ScreenshotItem struct {
	ID       string
	Image    ui.ImageSource
	Title    string
	Caption  string
	Fallback style.Color
}

// LightboxOverlayProps configures LightboxOverlay, a floating full-window modal
// screenshot viewer with dimmed backdrop, prev/next navigation, Escape/backdrop
// dismissal, and smooth fade+scale motion.
type LightboxOverlayProps struct {
	Open     bool
	Items    []ScreenshotItem
	Index    int
	OnClose  func()
	OnChange func(index int)
}

// LightboxOverlay renders a floating Apple-style full-window zoomed screenshot
// preview modal over a dark dimmed backdrop. Clicking the backdrop, clicking
// the close button, or pressing Escape invokes OnClose; clicking prev/next or
// pressing Left/Right arrow keys invokes OnChange.
func LightboxOverlay(c *ui.Context, props LightboxOverlayProps) ui.Element {
	if !props.Open || len(props.Items) == 0 {
		return ui.Element{}
	}

	t := CurrentTokens(c)
	idx := props.Index
	if idx < 0 {
		idx = 0
	}
	if idx >= len(props.Items) {
		idx = len(props.Items) - 1
	}
	item := props.Items[idx]

	canNav := len(props.Items) > 1
	goPrev := func() {
		if !canNav || props.OnChange == nil {
			return
		}
		next := idx - 1
		if next < 0 {
			next = len(props.Items) - 1
		}
		props.OnChange(next)
	}
	goNext := func() {
		if !canNav || props.OnChange == nil {
			return
		}
		next := (idx + 1) % len(props.Items)
		props.OnChange(next)
	}

	if canNav {
		ui.Shortcut(0, ui.KeyLeft, goPrev)
		ui.Shortcut(0, ui.KeyRight, goNext)
	}

	var winW, winH float32
	if c != nil {
		sz := c.Size().Peek()
		winW, winH = sz.Width, sz.Height
	}
	if winW <= 0 {
		winW = 1280
	}
	if winH <= 0 {
		winH = 800
	}
	stageW := min(winW*0.86, 1120)
	stageH := min(winH*0.76, 680)
	if stageW < 360 {
		stageW = max(240, winW-40)
	}
	if stageH < 240 {
		stageH = max(180, winH-120)
	}

	openSig := ui.NewSignal(true)
	closed := false
	triggerClose := func() {
		if !closed && props.OnClose != nil {
			closed = true
			props.OnClose()
		}
	}
	ui.Effect(func() {
		if !openSig.Get() {
			triggerClose()
		}
	})

	var panelEl ui.Element
	ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
		panelEl = panel
		backdrop.Style(
			style.Background(style.RGBA(9, 9, 11, 0.84)),
			style.Padding(Space(5)),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
			ui.Animate(&ui.Transition{
				Animation:    FadeNonMotion,
				Opacity:      true,
				ExitDuration: 120 * time.Millisecond,
				ExitEase:     ui.EaseOut,
			}),
		)

		panel.Style(
			style.Width(stageW),
			style.Gap(Space(3)),
			style.Align(style.Center),
			style.Origin(0.5, 0.5),
			style.Enter(style.Scale(0.94), style.Y(14), style.Opacity(0)),
			style.Exit(style.Scale(0.96), style.Y(8), style.Opacity(0)),
			ui.Animate(&ui.Transition{
				Animation:    SpringPanel,
				Opacity:      true,
				Pose:         true,
				ExitDuration: 140 * time.Millisecond,
				ExitEase:     ui.EaseOut,
			}),
		).Children(func() {
			// Top bar: slide title + counter + close button
			ui.Row().Style(
				style.Width(style.Fill),
				style.Align(style.Center),
				style.Gap(Space(3)),
			).Children(func() {
				ui.Row().Style(
					style.Grow(1),
					style.MinWidth(0),
					style.Align(style.Center),
					style.Gap(Space(2)),
				).Children(func() {
					counterPill := ui.Box().Style(
						style.MinHeight(t.ScaledHeight(24)),
						style.Padding(t.ScaledHeight(2), Space(2)+2),
						style.Radius(RadiusPill),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Background(style.RGBA(255, 255, 255, 0.14)),
					)
					ApplySurfaceMaterial(counterPill, t, SurfaceFloating)
					counterPill.Children(func() {
						ui.Text(itoa(idx+1) + " / " + itoa(len(props.Items))).Style(
							style.FontSize(t.Type.Meta),
							style.FontWeight(600),
							style.TextColor(style.Hex("#ffffff")),
							style.SingleLine(true),
						)
					})
					if item.Title != "" {
						ui.Text(item.Title).Style(
							style.FontSize(t.Type.Section),
							style.FontWeight(600),
							style.TextColor(style.Hex("#ffffff")),
							style.MaxLines(1),
						)
					}
				})

				lightboxCircleButton(c, IconClose, "关闭预览 (Esc)", t.ScaledHeight(36), func() {
					openSig.Set(false)
					triggerClose()
				})
			})

			// Center media frame with floating prev/next controls
			ui.Row().Style(
				style.Width(style.Fill),
				style.Height(stageH),
				style.Gap(Space(3)),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Children(func() {
				if canNav {
					lightboxCircleButton(c, IconChevronLeft, "上一张", t.ScaledHeight(42), goPrev)
				}

				frame := ui.Box().Style(
					style.Grow(1),
					style.Height(style.Fill),
					style.Radius(RadiusIsland+2),
					style.Overflow(style.Clip),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Shadow(style.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: 0, Color: style.RGBA(0, 0, 0, 0.50)}),
					style.Enter(style.Opacity(0), style.Scale(0.985)),
					ui.Animate(&ui.Transition{
						Animation: SpringStage,
						Opacity:   true,
						Pose:      true,
					}),
				)

				if hasImageSource(item.Image) {
					frame.Style(style.Background(style.Hex("#111114"))).Children(func() {
						ui.Image(func() ui.ImageSource { return item.Image }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
					})
				} else {
					fb := item.Fallback
					if fb.A == 0 {
						fb = style.Hex("#1e242e")
					}
					frame.Style(style.Background(fb)).Children(func() {
						ui.Column().Style(
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Gap(Space(2)),
						).Children(func() {
							ui.Icon(IconImage).Style(style.Size(44), style.TextColor(style.RGBA(255, 255, 255, 0.55)))
							if item.Title != "" {
								ui.Text(item.Title).Style(
									style.FontSize(t.Type.Section),
									style.FontWeight(600),
									style.TextColor(style.Hex("#ffffff")),
								)
							}
						})
					})
				}

				if canNav {
					lightboxCircleButton(c, IconChevronRight, "下一张", t.ScaledHeight(42), goNext)
				}
			})

			// Caption & dot strip
			if item.Caption != "" {
				ui.Text(item.Caption).Style(
					style.FontSize(t.Type.Body),
					style.LineHeight(1.45),
					style.TextColor(style.RGBA(255, 255, 255, 0.88)),
					style.TextAlign(style.Center),
					style.MaxWidth(stageW*0.82),
				)
			}
			if canNav {
				ui.Row().Style(style.Gap(Space(2)), style.Align(style.Center)).Children(func() {
					for i := range props.Items {
						i := i
						active := i == idx
						dotW := float32(7)
						dotBG := style.RGBA(255, 255, 255, 0.35)
						if active {
							dotW = 22
							dotBG = style.Hex("#ffffff")
						}
						dot := ui.Box().Style(
							style.Width(dotW),
							style.Height(7),
							style.Radius(RadiusPill),
							style.Background(dotBG),
							style.Cursor(style.CursorPointer),
							ui.Animate(&ui.Transition{
								Animation: SpringSnappy,
								Width:     true,
								Colors:    true,
							}),
						).Role(ui.RoleButton).Label("第 " + itoa(i+1) + " 张截图")
						if props.OnChange != nil {
							dot.OnClick(func() { props.OnChange(i) })
						}
					}
				})
			}
		})
	})

	return panelEl
}

func lightboxCircleButton(c *ui.Context, icon *ui.SVG, label string, size float32, onClick func()) ui.Element {
	if size < 32 {
		size = 32
	}
	btn := ui.Box().Style(
		style.Size(size),
		style.Radius(size/2),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Shrink(0),
		style.Cursor(style.CursorPointer),
		style.Background(style.RGBA(255, 255, 255, 0.14)),
		style.Origin(0.5, 0.5),
		style.Hover(style.Background(style.RGBA(255, 255, 255, 0.24)), style.Scale(1.04)),
		style.Pressed(style.Background(style.RGBA(255, 255, 255, 0.28)), style.Scale(0.92)),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Pose:      true,
		}),
	).Role(ui.RoleButton).Label(label).Tooltip(label)

	iconSz := max(float32(16), size*0.46)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.Size(iconSz), style.TextColor(style.Hex("#ffffff")))
		}
	})
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

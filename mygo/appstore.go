package tinadecui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitHeroWideBreakpoint is the minimum container width (in DIPs) at which
// SplitEditorialHero and HeroBannerCarousel use the side-by-side 2-zone wide
// editorial layout (~44% left info + ~56% right exact 16:9 banner). Below this
// threshold (narrow windows or Split-Drawer mode), they stack vertically
// (full-width exact 16:9 banner on top + compact info below).
const SplitHeroWideBreakpoint float32 = 720

// SplitHeroIsWide reports whether availW should use the wide side-by-side
// Split Editorial Hero layout.
func SplitHeroIsWide(availW float32) bool {
	return availW >= SplitHeroWideBreakpoint
}

// SplitHeroBannerHeight returns the exact 16:9 height (rounded to whole DIPs)
// for a promo banner of width bannerW, guaranteeing 0% cropping and 0% black bars.
func SplitHeroBannerHeight(bannerW float32) float32 {
	if bannerW <= 0 {
		return 0
	}
	return float32(math.Round(float64(bannerW * 9.0 / 16.0)))
}

// SplitHeroWideColumns computes the left info column width (~44%), right exact
// 16:9 banner width (~56%), and exact 16:9 banner height inside a wide container.
func SplitHeroWideColumns(availW, padX, gap float32) (leftW, bannerW, bannerH float32) {
	innerW := availW - 2*padX
	if innerW < 280 {
		innerW = 280
	}
	usable := innerW - gap
	if usable < 200 {
		usable = 200
	}
	bannerW = float32(math.Round(float64(usable * 0.56)))
	leftW = usable - bannerW
	bannerH = SplitHeroBannerHeight(bannerW)
	return leftW, bannerW, bannerH
}

// SplitHeroNarrowBanner computes the full-width exact 16:9 banner dimensions
// inside a narrow / Split-Drawer container.
func SplitHeroNarrowBanner(availW, padX float32) (bannerW, bannerH float32) {
	bannerW = availW - 2*padX
	if bannerW < 180 {
		bannerW = 180
	}
	bannerH = SplitHeroBannerHeight(bannerW)
	return bannerW, bannerH
}

// SplitEditorialHeroProps configures SplitEditorialHero, a responsive editorial
// hero surface used by both Store Home (HeroBannerCarousel) and Store Detail
// (Focus Layer & Split Drawer). Wide containers (>= 720 DIP) place an airy
// metadata & CTA column on the left (~44%) beside an uncropped exact 16:9 promo
// banner on the right (~56%); narrow containers (< 720 DIP) stack the exact
// 16:9 banner cleanly above the metadata column with zero text overlapping artwork.
type SplitEditorialHeroProps struct {
	ID              string
	AvailableWidth  float32
	Badge           string
	Title           string
	Tagline         string
	Developer       string
	DeveloperAvatar ui.ImageSource
	DeveloperMeta   string
	Tags            []string
	MaxTags         int
	Icon            *ui.SVG
	IconImage       ui.ImageSource
	Monogram        string
	BannerImage     ui.ImageSource
	AmbientColor    style.Color
	ActionLabel     string
	ActionVariant   ButtonVariant
	LargeIcon       bool
	OnOpen          func()
	OnBannerClick   func()
	OnAction        func()
	OnTagClick      func(tag string)
	TopTrailing     func()
	ActionsSlot     func()
	FooterSlot      func()
	SurfaceBase     style.Color // defaults to t.Panel (always opaque A=255)
	NoOuterShadow   bool
}

// SplitEditorialHero renders a responsive Split-Layout Editorial Hero with an
// opaque backing surface (A=255 for razor-sharp ClearType text), subtle ambient
// Oklab tint, zero hard outer border, zero black bars, and zero text overlapping
// the exact 16:9 promo banner.
func SplitEditorialHero(c *ui.Context, props SplitEditorialHeroProps) ui.Element {
	t := CurrentTokens(c)
	baseSurface := props.SurfaceBase
	if baseSurface.A != 255 {
		baseSurface = t.opaquePanelBase()
	}

	card := ui.Box().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Radius(RadiusIsland+4),
		style.Background(baseSurface),
		style.Overflow(style.Clip),
		ui.Animate(&MotionColors),
	)

	if !props.NoOuterShadow {
		if t.Dark {
			card.Style(style.Shadow(
				style.BoxShadow{X: 0, Y: 8, Blur: 28, Spread: 0, Color: style.RGBA(0, 0, 0, 0.34)},
				style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.07), Inset: true},
			))
		} else {
			card.Style(style.Shadow(
				style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
				style.BoxShadow{X: 0, Y: 12, Blur: 30, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
			))
		}
	}

	availW := props.AvailableWidth
	if availW <= 0 {
		if bw := card.Bounds().W; bw > 0 {
			availW = bw
		} else if c != nil {
			if winW := c.Size().Peek().Width; winW > 0 {
				availW = winW * 0.72
			} else {
				availW = 920
			}
		} else {
			availW = 920
		}
	}
	wide := SplitHeroIsWide(availW)

	bannerClick := props.OnBannerClick
	if bannerClick == nil {
		bannerClick = props.OnOpen
	}

	renderBanner := func(w, h float32) {
		frame := ui.Box().Style(
			style.Width(w),
			style.Height(h),
			style.Radius(RadiusIsland),
			style.Overflow(style.Clip),
			style.Shrink(0),
			style.Background(t.Raised),
		)
		if t.Dark {
			frame.Style(style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.40)}))
		} else {
			frame.Style(style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: style.RGBA(0, 0, 0, 0.12)}))
		}
		if bannerClick != nil {
			frame.Style(style.Cursor(style.CursorPointer)).OnClick(bannerClick)
		}
		frame.Children(func() {
			if hasImageSource(props.BannerImage) {
				ui.Image(func() ui.ImageSource { return props.BannerImage }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
			} else {
				amb := props.AmbientColor
				if amb.A == 0 {
					if t.Preset != AccentZinc && t.Accent.A != 0 {
						amb = t.Accent
					} else {
						amb = defaultAmbientColor(t.Dark)
					}
				}
				frame.Style(ui.GradientFill(AmbientHeaderGradient(amb, t.Raised, t.Dark)))
				ui.Box().Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Align(style.Center),
					style.Justify(style.Center),
				).Children(func() {
					if hasImageSource(props.IconImage) {
						ui.Image(func() ui.ImageSource { return props.IconImage }).Fit(ui.Contain).Style(style.Size(64), style.Shrink(0))
					} else if props.Icon != nil {
						ui.Icon(props.Icon).Style(style.Size(36), style.TextColor(t.TextPrimary))
					} else {
						mono := props.Monogram
						if mono == "" {
							mono = Initials(props.Title)
						}
						ui.Text(mono).Style(
							style.FontSize(t.Type.PageTitle),
							style.FontWeight(700),
							style.TextColor(t.TextPrimary),
							style.SingleLine(true),
						)
					}
				})
			}
		})
	}

	renderInfo := func(compact bool) {
		iconWell := t.ScaledHeight(64)
		iconSVG := t.ScaledHeight(28)
		titleSz := t.Type.PageTitle - 2
		if props.LargeIcon {
			iconWell = t.ScaledHeight(76)
			iconSVG = t.ScaledHeight(32)
			titleSz = t.Type.PageTitle
		}
		if compact {
			iconWell = t.ScaledHeight(54)
			iconSVG = t.ScaledHeight(24)
			titleSz = t.Type.Metric
		}

		// Top badge + optional nav controls
		if props.Badge != "" || props.TopTrailing != nil {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Align(style.Center),
				style.Gap(Space(2)),
			).Children(func() {
				if props.Badge != "" {
					ui.Row().Style(
						style.MinHeight(t.ScaledHeight(24)),
						style.Padding(t.ScaledHeight(2), Space(2)+4),
						style.Radius(RadiusPill),
						style.Align(style.Center),
						style.Gap(5),
						style.Background(t.AccentSoft),
					).Children(func() {
						ui.Icon(IconSparkles).Style(
							style.Size(t.ScaledHeight(12)),
							style.TextColor(t.AccentInk()),
							style.Shrink(0),
						)
						ui.Text(props.Badge).Style(
							style.FontSize(t.Type.Meta),
							style.FontWeight(600),
							style.TextColor(t.AccentInk()),
							style.SingleLine(true),
						)
					})
				}
				ui.Spacer()
				if props.TopTrailing != nil {
					props.TopTrailing()
				}
			})
		}

		// App icon + title + tagline identity block
		ident := ui.Row().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Gap(Space(3)+2),
			style.Align(style.Center),
		)
		if props.OnOpen != nil {
			ident.Style(style.Cursor(style.CursorPointer)).Role(ui.RoleButton).Label(props.Title).OnClick(props.OnOpen)
		}
		ident.Children(func() {
			if hasImageSource(props.IconImage) {
				// Render real app logo directly without any rounded-rectangle container frame.
				ui.Image(func() ui.ImageSource { return props.IconImage }).Fit(ui.Contain).Style(style.Size(iconWell), style.Shrink(0))
			} else {
				iconBG := t.Panel
				if props.AmbientColor.A != 0 {
					iconBG = blendOverOpaque(props.AmbientColor.Alpha(0.16), t.opaquePanelBase())
				} else if t.Preset != AccentZinc {
					iconBG = t.AccentSoft
				}
				ui.Box().Style(
					style.Size(iconWell),
					style.Radius(RadiusIsland+2),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Shrink(0),
					style.Overflow(style.Clip),
					style.Background(iconBG),
					style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.10)}),
				).Children(func() {
					if props.Icon != nil {
						ui.Icon(props.Icon).Style(style.Size(iconSVG), style.TextColor(t.TextPrimary))
					} else {
						mono := props.Monogram
						if mono == "" {
							mono = Initials(props.Title)
						}
						ui.Text(mono).Style(
							style.FontSize(t.Type.Section),
							style.FontWeight(700),
							style.TextColor(t.TextPrimary),
							style.SingleLine(true),
						)
					}
				})
			}

			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(Space(1))).Children(func() {
				ui.Text(props.Title).Style(
					style.FontSize(titleSz),
					style.LineHeight(1.20),
					style.FontWeight(700),
					style.TextColor(t.TextPrimary),
					style.MaxLines(1),
				)
				if props.Tagline != "" {
					ui.Text(props.Tagline).Style(
						style.FontSize(t.Type.Compact),
						style.LineHeight(1.42),
						style.TextColor(t.TextSecondary),
						style.MaxLines(2),
					)
				}
			})
		})

		// Optional developer credit row (real avatar + name + stars/status)
		if props.Developer != "" {
			ui.Row().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Gap(Space(2)),
				style.Align(style.Center),
				style.Wrap(true),
			).Children(func() {
				AvatarWith(c, AvatarProps{
					Name:  props.Developer,
					Image: props.DeveloperAvatar,
					Size:  t.ScaledHeight(22),
				})
				ui.Text(props.Developer).Style(
					style.FontSize(t.Type.Compact),
					style.FontWeight(600),
					style.TextColor(t.TextPrimary),
					style.SingleLine(true),
				)
				if props.DeveloperMeta != "" {
					ui.Text(props.DeveloperMeta).Style(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextMuted),
						style.SingleLine(true),
					)
				}
			})
		}

		// Concise tags
		if len(props.Tags) > 0 {
			maxTags := props.MaxTags
			if maxTags <= 0 {
				maxTags = 4
			}
			ui.Row().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Gap(Space(1)+2),
				style.Wrap(true),
			).Children(func() {
				for i, tag := range props.Tags {
					if i >= maxTags {
						break
					}
					tag := tag
					var onTag func()
					if props.OnTagClick != nil {
						onTag = func() { props.OnTagClick(tag) }
					}
					TagPill(c, tag, false, onTag)
				}
			})
		}

		// Action CTA row
		if props.ActionsSlot != nil {
			props.ActionsSlot()
		} else {
			actionLabel := props.ActionLabel
			if actionLabel == "" {
				actionLabel = "获取"
			}
			onAct := props.OnAction
			if onAct == nil {
				onAct = props.OnOpen
			}
			ui.Row().Style(
				style.Width(style.Fill),
				style.Align(style.Center),
				style.Gap(Space(2)),
			).Children(func() {
				storePillCTA(c, t, actionLabel, props.ActionVariant, !compact, false, onAct)
			})
		}

		if props.FooterSlot != nil {
			props.FooterSlot()
		}
	}

	return card.Children(func() {
		ambColor := props.AmbientColor
		if ambColor.A == 0 && t.Preset != AccentZinc && t.Accent.A != 0 {
			ambColor = t.Accent
		}
		// Subtle opaque ambient header wash behind hero content (ZIndex(-1) so
		// Absolute backdrop never paints over normal-flow children; all stops
		// A=255 so ClearType stays enabled on every text node).
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Top(0),
			style.Left(0),
			style.Right(0),
			style.Bottom(0),
			style.ZIndex(-1),
			ui.GradientFill(splitHeroAmbientGradient(ambColor, baseSurface, t.Dark)),
		).IgnoreInput(true)

		if wide {
			padX := Space(5)
			padY := Space(5)
			gap := Space(5)
			leftW, bannerW, bannerH := SplitHeroWideColumns(availW, padX, gap)

			ui.Row().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.ZIndex(1),
				style.Padding(padY, padX),
				style.Gap(gap),
				style.Align(style.Center),
			).Children(func() {
				ui.Column().Style(
					style.Width(leftW),
					style.MinWidth(0),
					style.Shrink(0),
					style.Gap(Space(3)),
				).Children(func() {
					renderInfo(false)
				})
				renderBanner(bannerW, bannerH)
			})
		} else {
			padX := Space(3) + 2
			padY := Space(3) + 2
			bannerW, bannerH := SplitHeroNarrowBanner(availW, padX)

			ui.Column().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.ZIndex(1),
				style.Padding(padY, padX),
				style.Gap(Space(3)+2),
			).Children(func() {
				renderBanner(bannerW, bannerH)
				ui.Column().Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Gap(Space(2)+2),
				).Children(func() {
					renderInfo(true)
				})
			})
		}
	})
}

func splitHeroAmbientGradient(ambient, surface style.Color, dark bool) ui.LinearGradient {
	if surface.A != 255 {
		if dark {
			surface = style.Hex("#141417")
		} else {
			surface = style.Hex("#ffffff")
		}
	}
	if ambient.A == 0 {
		ambient = defaultAmbientColor(dark)
	}
	// Blend ambient softly into opaque surface so every gradient stop stays A=255
	// and preserves crisp WCAG AAA ink contrast in both Light and Dark modes.
	mixRatio := 0.90
	if dark {
		mixRatio = 0.86
	}
	softTint := blendColors(ambient, surface, mixRatio)
	softTint.A = 255
	return AmbientHeaderGradient(softTint, surface, dark)
}

// HeroBannerItem describes a featured application slide inside HeroBannerCarousel.
type HeroBannerItem struct {
	ID            string
	Badge         string // e.g. "今日精选" / "编辑推荐"
	Title         string
	Tagline       string // concise 1-line highlight
	Tags          []string
	Icon          *ui.SVG
	IconImage     ui.ImageSource
	BannerImage   ui.ImageSource
	AmbientColor  style.Color // used for ambient gradient wash
	AccentSeed    style.Color // optional dynamic app brand seed color scoped to this hero slide
	ActionLabel   string      // defaults to "获取"
	ActionVariant ButtonVariant
	OnOpen        func()
	OnAction      func()
}

// HeroBannerCarouselProps configures HeroBannerCarousel.
type HeroBannerCarouselProps struct {
	Items          []HeroBannerItem
	Index          int
	AvailableWidth float32 // live container width in DIPs; <= 0 auto-measures
	Height         float32 // optional legacy hint; Split Editorial Hero computes exact 16:9 height
	OnChange       func(index int)
}

// HeroBannerCarousel renders a responsive Split-Layout Editorial Hero carousel:
//   - Wide mode (availW >= 720 DIP): left breathing metadata + Emerald CTA (~44%)
//     beside an uncropped exact 16:9 promo banner on the right (~56%).
//   - Narrow mode (availW < 720 DIP): full-width exact 16:9 promo banner stacked
//     cleanly above compact app metadata and CTA.
//
// Zero black bars, zero banner cropping, zero UI text overlapping banner artwork,
// and 100% opaque text surfaces (A=255) for razor-sharp ClearType typography.
func HeroBannerCarousel(c *ui.Context, props HeroBannerCarouselProps) ui.Element {
	t := CurrentTokens(c)
	if len(props.Items) == 0 {
		return ui.Box()
	}

	idx := props.Index
	if idx < 0 {
		idx = 0
	}
	if idx >= len(props.Items) {
		idx = len(props.Items) - 1
	}
	item := props.Items[idx]
	canSwitch := len(props.Items) > 1

	goPrev := func() {
		if !canSwitch || props.OnChange == nil {
			return
		}
		next := idx - 1
		if next < 0 {
			next = len(props.Items) - 1
		}
		props.OnChange(next)
	}
	goNext := func() {
		if !canSwitch || props.OnChange == nil {
			return
		}
		props.OnChange((idx + 1) % len(props.Items))
	}

	host := ui.Column().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Gap(Space(2)+2),
	)

	availW := props.AvailableWidth
	if availW <= 0 {
		if bw := host.Bounds().W; bw > 0 {
			availW = bw
		} else if c != nil {
			if winW := c.Size().Peek().Width; winW > 0 {
				availW = winW * 0.72
			} else {
				availW = 920
			}
		} else {
			availW = 920
		}
	}

	slideKey := item.ID
	if slideKey == "" {
		slideKey = itoa(idx)
	}

	var topTrailing func()
	if canSwitch {
		topTrailing = func() {
			ui.Row().Style(
				style.Gap(Space(1)+2),
				style.Align(style.Center),
				style.Shrink(0),
			).Children(func() {
				heroNavArrow(c, IconChevronLeft, "上一个精选", t.ScaledHeight(30), goPrev)
				heroNavArrow(c, IconChevronRight, "下一个精选", t.ScaledHeight(30), goNext)
			})
		}
	}

	slideTokens := t
	if item.AccentSeed.A != 0 {
		slideTokens = t.WithSeedAccent(item.AccentSeed)
	}
	slideAmbient := item.AmbientColor
	if slideAmbient.A == 0 && item.AccentSeed.A != 0 {
		slideAmbient = item.AccentSeed
	}

	return host.Children(func() {
		WithScopedTokens(c, slideTokens, func() {
			SplitEditorialHero(c, SplitEditorialHeroProps{
				ID:             slideKey,
				AvailableWidth: availW,
				Badge:          item.Badge,
				Title:          item.Title,
				Tagline:        item.Tagline,
				Tags:           item.Tags,
				MaxTags:        3,
				Icon:           item.Icon,
				IconImage:      item.IconImage,
				BannerImage:    item.BannerImage,
				AmbientColor:   slideAmbient,
				ActionLabel:    item.ActionLabel,
				ActionVariant:  item.ActionVariant,
				OnOpen:         item.OnOpen,
				OnAction:       item.OnAction,
				TopTrailing:    topTrailing,
			})
		})

		// Bottom capsule dot indicators
		if canSwitch {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Justify(style.Center),
				style.Align(style.Center),
				style.Gap(Space(1)+2),
			).Children(func() {
				for i, slide := range props.Items {
					i := i
					active := i == idx
					targetW := float32(7)
					var targetBG style.Color
					if t.Dark {
						targetBG = style.RGBA(255, 255, 255, 0.22)
					} else {
						targetBG = style.RGBA(9, 9, 11, 0.18)
					}
					if active {
						targetW = 24
						targetBG = slideTokens.Accent
					}
					lbl := slide.Title
					if lbl == "" {
						lbl = "精选 " + itoa(i+1)
					}
					dot := ui.Box().Style(
						style.Width(targetW),
						style.Height(7),
						style.Radius(RadiusPill),
						style.Background(targetBG),
						style.Cursor(style.CursorPointer),
						ui.Animate(&ui.Transition{
							Animation: SpringSnappy,
							Width:     true,
							Colors:    true,
						}),
					).Role(ui.RoleButton).Label("切换到 " + lbl).Tooltip(lbl)
					if props.OnChange != nil {
						dot.OnClick(func() { props.OnChange(i) })
					}
				}
			})
		}
	})
}

func heroNavArrow(c *ui.Context, icon *ui.SVG, label string, size float32, onClick func()) ui.Element {
	t := CurrentTokens(c)
	if size < 28 {
		size = 28
	}
	btn := ui.Box().Style(
		style.Size(size),
		style.Radius(size/2),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Shrink(0),
		style.Cursor(style.CursorPointer),
		style.Background(t.Raised),
		style.TextColor(t.TextSecondary),
		style.Origin(0.5, 0.5),
		style.Hover(style.Background(t.Hover), style.TextColor(t.TextPrimary), style.Scale(1.05)),
		style.Pressed(style.Background(t.Selected), style.TextColor(t.TextPrimary), style.Scale(0.92)),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Pose:      true,
		}),
	).Role(ui.RoleButton).Label(label).Tooltip(label)

	iconSz := max(float32(14), size*0.48)
	btn.Children(func() {
		ui.Icon(icon).Style(style.Size(iconSz))
	})
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

// storePillCTA renders an App Store pill-shaped primary CTA button ("获取").
func storePillCTA(c *ui.Context, t Tokens, label string, variant ButtonVariant, large bool, disabled bool, onClick func()) ui.Element {
	minH := t.ScaledHeight(32)
	padX := t.ScaledHeight(18)
	fontSize := t.Type.Compact
	if large {
		minH = t.ScaledHeight(38)
		padX = t.ScaledHeight(22)
		fontSize = t.Type.Body
	}

	var bg, hoverBG, pressedBG, fg style.Color
	switch variant {
	case ButtonSecondary, ButtonOutline:
		bg, hoverBG, pressedBG, fg = t.Raised, t.Hover, t.Selected, t.TextPrimary
	case ButtonGhost:
		bg, hoverBG, pressedBG, fg = t.AccentSoft, t.AccentSoft, t.Selected, t.AccentInk()
	default:
		bg, hoverBG, pressedBG, fg = t.Accent, t.AccentHover, t.AccentPressed, t.AccentText
	}

	el := ui.Row().Style(
		style.MinHeight(minH),
		style.Padding(t.ScaledHeight(4), padX),
		style.Radius(RadiusPill),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Shrink(0),
		style.Background(bg),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringSnappy,
			Colors:    true,
			Shadow:    true,
			Pose:      true,
		}),
	)

	if variant == ButtonPrimary {
		el.Style(style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: t.Accent.Alpha(0.24)}))
	}

	if !disabled {
		el.Style(style.Cursor(style.CursorPointer))
		if variant == ButtonPrimary {
			el.Style(
				style.Hover(
					style.Background(hoverBG),
					style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: t.Accent.Alpha(0.32)}),
				),
				style.Pressed(style.Background(pressedBG), style.Scale(0.95)),
			)
		} else {
			el.Style(
				style.Hover(style.Background(hoverBG)),
				style.Pressed(style.Background(pressedBG), style.Scale(0.95)),
			)
		}
	} else {
		el.Style(style.Opacity(0.55))
	}

	el.Children(func() {
		ui.Text(label).Style(
			style.FontSize(fontSize),
			style.FontWeight(600),
			style.TextColor(fg),
			style.SingleLine(true),
		)
	})
	if label != "" {
		el.Label(label)
	}
	if !disabled && onClick != nil {
		el.Role(ui.RoleButton).OnClick(onClick)
	} else {
		el.Role(ui.RoleButton)
	}
	return el
}

// TagRibbonItem describes one filterable tag chip inside TagRibbon.
type TagRibbonItem struct {
	ID    string
	Label string // defaults to ID
	Count int    // optional count displayed subtly when > 0
}

// TagRibbonProps configures TagRibbon, a clean horizontal wrapping or scrollable
// tag filter pill strip supporting single-select or multi-select active states
// and a quick "清除筛选" chip.
type TagRibbonProps struct {
	AllLabel    string // defaults to "全部"
	Items       []TagRibbonItem
	Selected    []string // active tag IDs; empty means "全部" is active
	MultiSelect bool
	ClearLabel  string // defaults to "清除筛选"
	Scrollable  bool   // true renders single-row horizontal scroll; false wraps
	Trailing    func() // optional right-aligned slot (e.g. compact SearchInput)
	OnToggle    func(id string)
	OnSelectAll func()
}

// TagRibbon renders the Store Tag-First filter pill strip with smooth SpringSnappy
// interactive state transitions, active Accent chips, and a quick clear button.
func TagRibbon(c *ui.Context, props TagRibbonProps) ui.Element {
	t := CurrentTokens(c)
	allLabel := props.AllLabel
	if allLabel == "" {
		allLabel = "全部"
	}
	clearLabel := props.ClearLabel
	if clearLabel == "" {
		clearLabel = "清除筛选"
	}

	selectedSet := make(map[string]bool, len(props.Selected))
	for _, s := range props.Selected {
		if s != "" {
			selectedSet[s] = true
		}
	}
	allActive := len(selectedSet) == 0

	renderChips := func() {
		ribbonChip(c, t, allLabel, 0, allActive, props.OnSelectAll)
		for _, item := range props.Items {
			item := item
			id := item.ID
			if id == "" {
				id = item.Label
			}
			lbl := item.Label
			if lbl == "" {
				lbl = id
			}
			active := selectedSet[id]
			var onClick func()
			if props.OnToggle != nil {
				onClick = func() { props.OnToggle(id) }
			}
			ribbonChip(c, t, lbl, item.Count, active, onClick)
		}
		if !allActive && props.OnSelectAll != nil {
			hoverBG := blendOverOpaque(t.Accent.Alpha(0.18), t.opaquePanelBase())
			clearChip := ui.Row().Style(
				style.MinHeight(t.ScaledHeight(30)),
				style.Padding(t.ScaledHeight(3), t.ScaledHeight(10)),
				style.Radius(RadiusPill),
				style.Align(style.Center),
				style.Gap(4),
				style.Shrink(0),
				style.Cursor(style.CursorPointer),
				style.Background(t.AccentSoft),
				style.Origin(0.5, 0.5),
				style.Hover(style.Background(hoverBG)),
				style.Pressed(style.Scale(0.94)),
				ui.Animate(&ui.Transition{
					Animation: SpringSnappy,
					Colors:    true,
					Pose:      true,
				}),
			).Role(ui.RoleButton).Label(clearLabel).OnClick(props.OnSelectAll)

			clearChip.Children(func() {
				iconSz := t.ScaledHeight(12)
				ui.Icon(IconClose).Style(style.Size(iconSz), style.TextColor(t.AccentInk()), style.Shrink(0))
				ui.Text(clearLabel).Style(
					style.FontSize(t.Type.Compact),
					style.FontWeight(500),
					style.TextColor(t.AccentInk()),
					style.SingleLine(true),
				)
			})
		}
	}

	return ui.Row().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Gap(Space(3)),
		style.Align(style.Center),
	).Children(func() {
		if props.Scrollable {
			ui.Row().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Overflow(style.ScrollX),
				style.Gap(Space(2)),
				style.Align(style.Center),
				style.Padding(2, 0),
			).Role(ui.RoleScroll).Children(renderChips)
		} else {
			ui.Row().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(Space(2)),
				style.Align(style.Center),
				style.Wrap(true),
			).Children(renderChips)
		}
		if props.Trailing != nil {
			ui.Row().Style(
				style.Shrink(0),
				style.Align(style.Center),
				style.Gap(Space(2)),
			).Children(props.Trailing)
		}
	})
}

func ribbonChip(c *ui.Context, t Tokens, label string, count int, active bool, onClick func()) ui.Element {
	targetBG := t.Panel
	targetFG := t.TextSecondary
	if active {
		targetBG = t.Accent
		targetFG = t.AccentText
	}

	chip := ui.Row().Style(
		style.MinHeight(t.ScaledHeight(32)),
		style.Padding(t.ScaledHeight(4), t.ScaledHeight(13)),
		style.Radius(RadiusPill),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(5),
		style.Shrink(0),
		style.Background(targetBG),
		style.TextColor(targetFG),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringSnappy,
			Colors:    true,
			Shadow:    true,
			Pose:      true,
		}),
	)

	if active {
		if t.Preset != AccentZinc {
			chip.Style(style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: t.Accent.Alpha(0.24)}))
		} else {
			chip.Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 4, Spread: 0, Color: style.RGBA(0, 0, 0, 0.14)}))
		}
	} else {
		applyCardElevation(chip, t, false, false)
	}

	if onClick != nil {
		chip.Style(style.Cursor(style.CursorPointer)).Role(ui.RoleButton).Label(label).OnClick(onClick)
		if !active {
			if t.Dark {
				chip.Style(
					style.Hover(
						style.Background(t.Hover),
						style.TextColor(t.TextPrimary),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.34)},
							style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.09), Inset: true},
						),
					),
					style.Pressed(style.Scale(0.95)),
				)
			} else {
				chip.Style(
					style.Hover(
						style.Background(t.Hover),
						style.TextColor(t.TextPrimary),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
							style.BoxShadow{X: 0, Y: 8, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
						),
					),
					style.Pressed(style.Scale(0.95)),
				)
			}
		} else {
			chip.Style(style.Pressed(style.Scale(0.95)))
		}
	}

	weight := 500
	if active {
		weight = 600
	}
	chip.Children(func() {
		ui.Text(label).Style(
			style.FontSize(t.Type.Compact),
			style.FontWeight(weight),
			style.SingleLine(true),
		)
		if count > 0 {
			cntColor := t.TextMuted
			if active {
				cntColor = t.AccentText.Alpha(0.82)
			}
			ui.Text(itoa(count)).Style(
				style.FontSize(t.Type.Meta),
				style.FontWeight(500),
				style.TextColor(cntColor),
				style.SingleLine(true),
			)
		}
	})
	return chip
}

// MasonryItem is one height-estimated card entry placed inside MasonryGrid.
type MasonryItem struct {
	Key             string
	EstimatedHeight float32
	Render          func()
}

// MasonryGridProps configures MasonryGrid, a responsive height-balanced
// multi-column waterfall layout (adapting dynamically across 2-4 columns as
// sidebars or windows resize).
type MasonryGridProps struct {
	AvailableWidth float32 // live container width in DIPs; <= 0 auto-measures via Bounds/Window
	MinColumnWidth float32 // defaults to 256 DIPs
	MinColumns     int     // defaults to 2
	MaxColumns     int     // defaults to 4
	Gap            float32 // defaults to Space(4) = 16 DIPs
	Items          []MasonryItem
}

// MasonryColumnCount calculates the responsive column count clamped to
// [minCols, maxCols] for the given availableWidth, minColumnWidth, and gap.
func MasonryColumnCount(availableWidth, minColumnWidth, gap float32, minCols, maxCols int) int {
	if minCols < 1 {
		minCols = 1
	}
	if maxCols < minCols {
		maxCols = minCols
	}
	if minColumnWidth <= 0 {
		minColumnWidth = 256
	}
	if gap < 0 {
		gap = 0
	}
	if availableWidth <= 0 {
		return minCols
	}
	cols := int((availableWidth + gap) / (minColumnWidth + gap))
	if cols < minCols {
		return minCols
	}
	if cols > maxCols {
		return maxCols
	}
	return cols
}

// DistributeMasonry assigns each item index sequentially into the column with
// the smallest accumulated height (breaking ties left-to-right). Returns a
// slice of length cols where each inner slice holds item indices for that column.
func DistributeMasonry(heights []float32, cols int, gap float32) [][]int {
	if cols < 1 {
		cols = 1
	}
	columns := make([][]int, cols)
	colHeights := make([]float32, cols)

	for i, h := range heights {
		if h <= 0 {
			h = 200
		}
		best := 0
		for col := 1; col < cols; col++ {
			if colHeights[col] < colHeights[best] {
				best = col
			}
		}
		if len(columns[best]) > 0 && gap > 0 {
			colHeights[best] += gap
		}
		columns[best] = append(columns[best], i)
		colHeights[best] += h
	}
	return columns
}

// MasonryGrid renders items in a responsive height-balanced multi-column
// waterfall grid (2-4 columns by default) that smoothly reflows when the
// window or left/right sidebars are resized.
func MasonryGrid(c *ui.Context, props MasonryGridProps) ui.Element {
	if len(props.Items) == 0 {
		return ui.Box()
	}
	gap := props.Gap
	if gap <= 0 {
		gap = Space(4)
	}
	minColW := props.MinColumnWidth
	if minColW <= 0 {
		minColW = 256
	}
	minCols := props.MinColumns
	if minCols <= 0 {
		minCols = 2
	}
	maxCols := props.MaxColumns
	if maxCols <= 0 {
		maxCols = 4
	}
	if maxCols < minCols {
		maxCols = minCols
	}

	grid := ui.Row().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Gap(gap),
		style.Align(style.Start),
	)

	availW := props.AvailableWidth
	if availW <= 0 {
		if bw := grid.Bounds().W; bw > 0 {
			availW = bw
		} else if c != nil {
			if winW := c.Size().Peek().Width; winW > 0 {
				availW = winW * 0.72
			}
		}
	}

	cols := MasonryColumnCount(availW, minColW, gap, minCols, maxCols)
	if len(props.Items) < cols && len(props.Items) >= minCols {
		cols = len(props.Items)
	}

	heights := make([]float32, len(props.Items))
	for i, it := range props.Items {
		heights[i] = it.EstimatedHeight
	}
	buckets := DistributeMasonry(heights, cols, gap)

	return grid.Children(func() {
		for _, indices := range buckets {
			indices := indices
			ui.Column().Style(
				style.Grow(1),
				style.Basis(0),
				style.MinWidth(0),
				style.Gap(gap),
			).Children(func() {
				for _, itemIdx := range indices {
					item := props.Items[itemIdx]
					ui.Box().Style(
						style.Width(style.Fill),
						style.MinWidth(0),
					).Children(func() {
						if item.Render != nil {
							item.Render()
						}
					})
				}
			})
		}
	})
}

// EditorialAppCardProps configures EditorialAppCard, a modern borderless App
// Store waterfall card with two cohesive variants:
//   - Rich Visual Cover Card when BannerImage != nil (16:9 rounded cover + info block)
//   - Clean Light Card when BannerImage == nil (crisp borderless tonal card)
type EditorialAppCardProps struct {
	ID             string
	Title          string
	Tagline        string
	Description    string
	Category       string
	Tags           []string
	Version        string
	StatusLabel    string
	StatusTone     Tone
	ActionLabel    string // defaults to "获取"
	ActionVariant  ButtonVariant
	ActionDisabled bool
	Icon           *ui.SVG
	IconImage      ui.ImageSource
	BannerImage    ui.ImageSource
	AmbientColor   style.Color
	Monogram       string
	Selected       bool
	OnSelect       func()
	OnAction       func()
	OnTagClick     func(tag string)
}

// EditorialAppCardEstimatedHeight estimates the rendered DIP height of an
// EditorialAppCard inside a column of width colWidth so MasonryGrid balances
// visual-cover cards and clean light cards harmoniously.
func EditorialAppCardEstimatedHeight(props EditorialAppCardProps, colWidth float32, t Tokens) float32 {
	if colWidth <= 0 {
		colWidth = 280
	}
	if t.Type.Body <= 0 {
		t = LightTokens()
	}
	scale := t.FontScale()
	h := float32(0)
	if hasImageSource(props.BannerImage) {
		h += colWidth * 9.0 / 16.0
		h += 148 * scale
	} else {
		h += 156 * scale
		if len([]rune(props.Description)) > 36 {
			h += 28 * scale
		}
	}
	if len(props.Tags) > 0 {
		h += 32 * scale
	}
	return h
}

// EditorialAppCard renders a borderless floating Apple App Store waterfall card
// with soft GPU elevation shadows, subtle hover lift & micro-scale, and zero
// heavy outer border.
func EditorialAppCard(c *ui.Context, props EditorialAppCardProps) ui.Element {
	t := CurrentTokens(c)
	hasBanner := hasImageSource(props.BannerImage)

	bg := t.Panel
	if props.Selected {
		bg = t.SelectedCardSurface()
	}

	card := ui.Column().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Radius(RadiusIsland),
		style.Overflow(style.Clip),
		style.Background(bg),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringMicro,
			Colors:    true,
			Shadow:    true,
			Pose:      true,
		}),
	)

	applyCardElevation(card, t, false, props.Selected)
	if !props.Selected {
		ApplySurfaceMaterial(card, t, SurfaceCard)
	}

	if props.OnSelect != nil {
		if !props.Selected {
			if t.Dark {
				card.Style(
					style.Hover(
						style.Y(-2.0),
						style.Scale(1.008),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.34)},
							style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.09), Inset: true},
						),
					),
					style.Pressed(style.Y(0.5), style.Scale(0.992)),
				)
			} else {
				card.Style(
					style.Hover(
						style.Y(-2.0),
						style.Scale(1.008),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
							style.BoxShadow{X: 0, Y: 8, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
						),
					),
					style.Pressed(style.Y(0.5), style.Scale(0.992)),
				)
			}
		} else {
			card.Style(
				style.Hover(style.Y(-2.0), style.Scale(1.008)),
				style.Pressed(style.Y(0.5), style.Scale(0.992)),
			)
		}
	}

	actionLabel := props.ActionLabel
	if actionLabel == "" {
		actionLabel = "获取"
	}

	card.Children(func() {
		// 1. Clickable top media + header + description region
		openArea := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
		if props.OnSelect != nil {
			openArea.Style(style.Cursor(style.CursorPointer)).Role(ui.RoleButton).Label(props.Title).OnClick(props.OnSelect)
		}
		openArea.Children(func() {
			if hasBanner {
				// Rich Visual Cover Card: 16:9 edge-to-edge rounded top cover
				cover := ui.Box().Style(
					style.Width(style.Fill),
					style.AspectRatio(16.0/9.0),
					style.Overflow(style.Clip),
					style.Background(t.Raised),
				)
				cover.Children(func() {
					ui.Image(func() ui.ImageSource { return props.BannerImage }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
					if props.StatusLabel != "" {
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Top(Space(2)+2),
							style.Right(Space(2)+2),
						).Children(func() {
							ui.Box().Style(
								style.MinHeight(t.ScaledHeight(22)),
								style.Padding(t.ScaledHeight(2), Space(2)+2),
								style.Radius(RadiusPill),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Background(style.RGBA(9, 9, 11, 0.62)),
							).Children(func() {
								ui.Text(props.StatusLabel).Style(
									style.FontSize(t.Type.Meta),
									style.FontWeight(600),
									style.TextColor(style.Hex("#ffffff")),
									style.SingleLine(true),
								)
							})
						})
					}
				})
			}

			// Info block
			ui.Column().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Padding(Space(4), Space(4), Space(2)),
				style.Gap(Space(2)+2),
			).Children(func() {
				ui.Row().Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Gap(Space(3)),
					style.Align(style.Center),
				).Children(func() {
					hasIconImg := hasImageSource(props.IconImage)
					wellSz := t.ScaledHeight(44)
					svgSz := t.ScaledHeight(20)
					if !hasBanner {
						wellSz = t.ScaledHeight(48)
						svgSz = t.ScaledHeight(22)
					}
					if hasIconImg {
						// Render real app logo directly without any rounded-rectangle container frame.
						ui.Image(func() ui.ImageSource { return props.IconImage }).Fit(ui.Contain).Style(style.Size(wellSz), style.Shrink(0))
					} else {
						iconBG := t.Raised
						if props.AmbientColor.A != 0 {
							iconBG = props.AmbientColor
						}
						ui.Box().Style(
							style.Size(wellSz),
							style.Radius(RadiusCard+1),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Shrink(0),
							style.Overflow(style.Clip),
							style.Background(iconBG),
						).Children(func() {
							if props.Icon != nil {
								ui.Icon(props.Icon).Style(style.Size(svgSz), style.TextColor(t.TextPrimary))
							} else {
								mono := props.Monogram
								if mono == "" {
									mono = Initials(props.Title)
								}
								ui.Text(mono).Style(
									style.FontSize(t.Type.Compact),
									style.FontWeight(700),
									style.TextColor(t.TextPrimary),
									style.SingleLine(true),
								)
							}
						})
					}

					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
						ui.Text(props.Title).Style(
							style.FontSize(t.Type.Section),
							style.LineHeight(1.28),
							style.FontWeight(600),
							style.TextColor(t.TextPrimary),
							style.MaxLines(1),
						)
						sub := props.Tagline
						if sub == "" {
							sub = props.Category
						}
						if sub != "" {
							ui.Text(sub).Style(
								style.FontSize(t.Type.Compact),
								style.LineHeight(1.36),
								style.TextColor(t.TextMuted),
								style.MaxLines(1),
							)
						}
					})

					if !hasBanner && props.StatusLabel != "" {
						Badge(c, props.StatusLabel, props.StatusTone)
					}
				})

				// Concise description for Clean Light Card (or fallback when Banner card has no tagline)
				if !hasBanner && props.Description != "" {
					ui.Text(props.Description).Style(
						style.FontSize(t.Type.Compact),
						style.LineHeight(1.48),
						style.TextColor(t.TextSecondary),
						style.MaxLines(3),
					)
				} else if hasBanner && props.Tagline == "" && props.Description != "" {
					ui.Text(props.Description).Style(
						style.FontSize(t.Type.Compact),
						style.LineHeight(1.42),
						style.TextColor(t.TextSecondary),
						style.MaxLines(2),
					)
				}
			})
		})

		// 2. Compact tag pills row (independent click target when OnTagClick != nil)
		if len(props.Tags) > 0 {
			ui.Row().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Padding(Space(1), Space(4), Space(2)),
				style.Gap(Space(1)+2),
				style.Wrap(true),
			).Children(func() {
				for i, tag := range props.Tags {
					if i >= 3 {
						break
					}
					tag := tag
					var onTag func()
					if props.OnTagClick != nil {
						onTag = func() { props.OnTagClick(tag) }
					}
					TagPill(c, tag, false, onTag)
				}
			})
		}

		// 3. Footer row: version/category metadata + Emerald pill CTA button
		ui.Row().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Padding(Space(2), Space(4), Space(4)),
			style.Gap(Space(2)),
			style.Align(style.Center),
		).Children(func() {
			ui.Row().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(Space(1)+2),
				style.Align(style.Center),
			).Children(func() {
				if props.Version != "" {
					ui.Text(props.Version).Style(
						style.FontSize(t.Type.Meta),
						style.FontWeight(500),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					)
				} else if props.Category != "" {
					ui.Text(props.Category).Style(
						style.FontSize(t.Type.Meta),
						style.FontWeight(500),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					)
				}
			})
			onAct := props.OnAction
			if onAct == nil {
				onAct = props.OnSelect
			}
			storePillCTA(c, t, actionLabel, props.ActionVariant, false, props.ActionDisabled, onAct)
		})
	})

	return card
}

// ScreenshotsCarouselProps configures ScreenshotsCarousel.
type ScreenshotsCarouselProps struct {
	Items      []ScreenshotItem
	ItemWidth  float32 // defaults to 300 DIPs
	ItemHeight float32 // defaults to 176 DIPs
	Gap        float32 // defaults to Space(3)
	OnSelect   func(index int)
}

// ScreenshotsCarousel renders a horizontal scrollable gallery of promo
// screenshots with rounded corners, soft GPU elevation shadows, subtle hover
// zoom cue, optional caption, and click-to-lightbox interaction.
func ScreenshotsCarousel(c *ui.Context, props ScreenshotsCarouselProps) ui.Element {
	t := CurrentTokens(c)
	if len(props.Items) == 0 {
		return ui.Box()
	}
	itemH := props.ItemHeight
	if itemH <= 0 {
		itemH = 180
	}
	defaultW := props.ItemWidth
	if defaultW <= 0 {
		defaultW = float32(math.Round(float64(itemH * 16.0 / 9.0)))
	}
	gap := props.Gap
	if gap <= 0 {
		gap = Space(3)
	}

	return ui.Row().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Overflow(style.ScrollX),
		style.Gap(gap),
		style.Padding(Space(1), 2, Space(2), 2),
	).Role(ui.RoleScroll).Children(func() {
		for i, item := range props.Items {
			i := i
			item := item

			// Match each screenshot's natural aspect ratio (16:9 for promo banners &
			// demos, wider ratio for panoramic covers) so screenshots never display
			// black letterbox bars or squashed crops.
			tileW := defaultW
			if bmp, ok := item.Image.(*ui.Bitmap); ok {
				if bw, bh := bmp.Size(); bw > 0 && bh > 0 {
					ratio := float32(bw) / float32(bh)
					if ratio < 1.0 {
						ratio = 1.0
					} else if ratio > 2.65 {
						ratio = 2.65
					}
					tileW = float32(math.Round(float64(itemH * ratio)))
				}
			}

			hoveredSig := ui.NewSignal(false)
			tile := ui.Column().Style(
				style.Width(tileW),
				style.Shrink(0),
				style.Gap(Space(1)+2),
				ui.Animate(&ui.Transition{
					Animation: SpringMicro,
					Pose:      true,
				}),
			).OnHover(func(in bool) { hoveredSig.Set(in) })

			lbl := item.Title
			if lbl == "" {
				lbl = item.Caption
			}
			if lbl == "" {
				lbl = "查看截图 " + itoa(i+1)
			}
			if props.OnSelect != nil {
				tile.Style(
					style.Cursor(style.CursorPointer),
					style.Hover(style.Y(-2.0)),
					style.Pressed(style.Y(0.5)),
				).Role(ui.RoleButton).Label(lbl).OnClick(func() {
					props.OnSelect(i)
				})
			}

			tile.Children(func() {
				frame := ui.Box().Style(
					style.Width(tileW),
					style.Height(itemH),
					style.Radius(RadiusIsland),
					style.Overflow(style.Clip),
					style.Background(t.Raised),
					ui.Animate(&MotionColors),
				)
				applyCardElevation(frame, t, false, false)
				if props.OnSelect != nil {
					if t.Dark {
						frame.Style(style.Hover(style.Shadow(
							style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.34)},
							style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.09), Inset: true},
						)))
					} else {
						frame.Style(style.Hover(style.Shadow(
							style.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
							style.BoxShadow{X: 0, Y: 8, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
						)))
					}
				}

				frame.Children(func() {
					if hasImageSource(item.Image) {
						ui.Image(func() ui.ImageSource { return item.Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
					} else {
						fb := item.Fallback
						if fb.A == 0 {
							fb = t.Raised
						}
						frame.Style(style.Background(fb))
						ui.Box().Style(
							style.Width(style.Fill),
							style.Height(style.Fill),
							style.Align(style.Center),
							style.Justify(style.Center),
						).Children(func() {
							ui.Icon(IconImage).Style(style.Size(28), style.TextColor(t.TextMuted))
						})
					}
					if props.OnSelect != nil {
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Right(Space(2)),
							style.Bottom(Space(2)),
							style.Size(t.ScaledHeight(28)),
							style.Radius(RadiusPill),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Background(style.RGBA(9, 9, 11, 0.62)),
							style.Opacity(func() float32 {
								if hoveredSig.Get() {
									return 1
								}
								return 0
							}),
							ui.Animate(&MotionFade),
						).IgnoreInput(true).Children(func() {
							ui.Icon(IconZoomIn).Style(style.Size(t.ScaledHeight(14)), style.TextColor(style.Hex("#ffffff")))
						})
					}
				})

				if item.Caption != "" {
					ui.Text(item.Caption).Style(
						style.FontSize(t.Type.Meta),
						style.LineHeight(1.35),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					)
				} else if item.Title != "" {
					ui.Text(item.Title).Style(
						style.FontSize(t.Type.Meta),
						style.LineHeight(1.35),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					)
				}
			})
		}
	})
}

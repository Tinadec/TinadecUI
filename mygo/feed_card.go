package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoverStyle selects an editorial cover gradient preset for FeedCard.
// All presets stay harmonious with TinadecOffice Pure Monochrome Zinc (zero legacy teal).
type CoverStyle int

const (
	CoverGraphite CoverStyle = iota
	CoverSilver
	CoverInk
	CoverWarmPaper
	CoverSlate
	CoverDusk
)

// coverPalette returns (from, to, ink, gridLine) colors for a CoverStyle in the given theme.
func coverPalette(st CoverStyle, dark bool) (from, to, ink, grid style.Color) {
	if dark {
		switch st {
		case CoverSilver:
			return style.Hex("#27272a"), style.Hex("#3f3f46"), style.Hex("#fafafa"), style.RGBA(255, 255, 255, 0.08)
		case CoverInk:
			return style.Hex("#09090b"), style.Hex("#1f1f23"), style.Hex("#f4f4f5"), style.RGBA(255, 255, 255, 0.07)
		case CoverWarmPaper:
			return style.Hex("#292524"), style.Hex("#44403c"), style.Hex("#fafaf9"), style.RGBA(255, 255, 255, 0.08)
		case CoverSlate:
			return style.Hex("#1e293b"), style.Hex("#334155"), style.Hex("#f8fafc"), style.RGBA(255, 255, 255, 0.08)
		case CoverDusk:
			return style.Hex("#27202b"), style.Hex("#3b2f42"), style.Hex("#fafafa"), style.RGBA(255, 255, 255, 0.08)
		default: // CoverGraphite
			return style.Hex("#18181b"), style.Hex("#2e2e34"), style.Hex("#fafafa"), style.RGBA(255, 255, 255, 0.08)
		}
	}

	switch st {
	case CoverSilver:
		return style.Hex("#f4f4f5"), style.Hex("#e4e4e7"), style.Hex("#18181b"), style.RGBA(24, 24, 27, 0.06)
	case CoverInk:
		return style.Hex("#18181b"), style.Hex("#3f3f46"), style.Hex("#fafafa"), style.RGBA(255, 255, 255, 0.08)
	case CoverWarmPaper:
		return style.Hex("#f5f5f4"), style.Hex("#e7e5e4"), style.Hex("#1c1917"), style.RGBA(28, 25, 23, 0.06)
	case CoverSlate:
		return style.Hex("#f1f5f9"), style.Hex("#e2e8f0"), style.Hex("#0f172a"), style.RGBA(15, 23, 42, 0.06)
	case CoverDusk:
		return style.Hex("#f4f3f6"), style.Hex("#e4e2ea"), style.Hex("#18181b"), style.RGBA(24, 24, 27, 0.06)
	default: // CoverGraphite
		return style.Hex("#e4e4e7"), style.Hex("#d4d4d8"), style.Hex("#18181b"), style.RGBA(24, 24, 27, 0.07)
	}
}

// FeedCoverHeight computes a clamped deterministic cover height in DIPs from
// cardWidth and aspectRatio (width/height), preventing extreme distortion.
func FeedCoverHeight(cardWidth, aspectRatio float32) float32 {
	if cardWidth <= 0 {
		cardWidth = 240
	}
	if aspectRatio <= 0 {
		aspectRatio = 0.85
	}
	h := cardWidth / aspectRatio
	if h < 110 {
		return 110
	}
	if h > 340 {
		return 340
	}
	return h
}

// FeedCardProps configures FeedCard, a Xiaohongshu-style image-text community card.
type FeedCardProps struct {
	ID              string
	Title           string
	Summary         string
	CoverStyle      CoverStyle
	CoverImage      ui.ImageSource
	CoverFit        ui.Fit // ui.Contain (default, uncropped) or ui.Cover, etc.
	CoverBackground style.Color
	CoverLabel      string
	CoverBadge      string
	CoverIcon       *ui.SVG
	CoverFrom       style.Color
	CoverTo         style.Color
	AspectRatio     float32
	CoverHeight     float32
	Tags            []string
	AuthorName      string
	AuthorMeta      string
	AuthorAvatar    ui.ImageSource
	Likes           int
	Liked           bool
	Bookmarks       int
	Bookmarked      bool
	Comments        int
	Selected        bool
	OnOpen          func()
	OnLike          func()
	OnBookmark      func()
	OnTagClick      func(tag string)
}

// FeedCard renders a Xiaohongshu-style community image-text card:
// aspect-ratio cover art (gradient + subtle geometric vector lines + optional
// icon & badge), 2-line title, topic tag pills, author avatar/nickname, and
// interactive like/bookmark counter buttons.
func FeedCard(c *ui.Context, props FeedCardProps) ui.Element {
	t := CurrentTokens(c)
	bg := t.Panel
	if props.Selected {
		bg = t.SelectedCardSurface()
	}

	card := ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(RadiusCard),
		style.Overflow(style.Clip),
		style.Background(bg),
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

	if props.OnOpen != nil {
		if !props.Selected {
			if t.Dark {
				card.Style(
					style.Hover(
						style.Y(-2.0),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: style.RGBA(0, 0, 0, 0.34)},
							style.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: style.RGBA(255, 255, 255, 0.09), Inset: true},
						),
					),
					style.Pressed(style.Y(0.5)),
				)
			} else {
				card.Style(
					style.Hover(
						style.Y(-2.0),
						style.Shadow(
							style.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
							style.BoxShadow{X: 0, Y: 8, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.06)},
						),
					),
					style.Pressed(style.Y(0.5)),
				)
			}
		} else {
			card.Style(
				style.Hover(style.Y(-2.0)),
				style.Pressed(style.Y(0.5)),
			)
		}
	}

	from, to, ink, grid := coverPalette(props.CoverStyle, t.Dark)
	if props.CoverFrom.A != 0 {
		from = props.CoverFrom
	}
	if props.CoverTo.A != 0 {
		to = props.CoverTo
	}

	card.Children(func() {
		// 1. Clickable cover + title + summary region
		openArea := ui.Column().Style(style.Width(style.Fill))
		if props.OnOpen != nil {
			openArea.Style(style.Cursor(style.CursorPointer)).Role(ui.RoleButton).Label(props.Title).OnClick(props.OnOpen)
		}
		openArea.Children(func() {
			hasCoverImg := hasImageSource(props.CoverImage)
			// Aspect-ratio editorial cover art (real bitmap or gradient fallback)
			cover := ui.Box().Style(style.Width(style.Fill), style.Overflow(style.Clip))
			if hasCoverImg {
				coverBG := t.Raised
				if props.CoverBackground.A != 0 {
					coverBG = props.CoverBackground
				}
				cover.Style(style.Background(coverBG))
			} else {
				cover.Style(ui.GradientFill(ui.LinearGradient{
					From:  from,
					To:    to,
					Angle: 135,
					Oklab: true,
				})).Draw(func(p *ui.Painter, r ui.Rect) {
					// Subtle architectural grid + corner accents
					step := float32(24)
					for x := r.X + step; x < r.X+r.W; x += step {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, grid, 0)
					}
					for y := r.Y + step; y < r.Y+r.H; y += step {
						p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, grid, 0)
					}
					// Subtle geometric framing line
					p.Fill(ui.Rect{X: r.X + 14, Y: r.Y + r.H - 28, W: min(r.W-28, 64), H: 2}, ink.Alpha(0.22), 1)
				})
			}

			if props.CoverHeight > 0 {
				cover.Style(style.Height(props.CoverHeight))
			} else if props.AspectRatio > 0 {
				cover.Style(style.AspectRatio(props.AspectRatio))
			} else {
				cover.Style(style.Height(FeedCoverHeight(240, 1.15)))
			}

			cover.Children(func() {
				if hasCoverImg {
					ui.Image(func() ui.ImageSource { return props.CoverImage }).Fit(props.CoverFit).Style(style.Width(style.Fill), style.Height(style.Fill))
					if props.CoverBadge != "" || props.CoverLabel != "" {
						ui.Column().Style(
							style.Position(style.Absolute),
							style.Top(0),
							style.Left(0),
							style.Right(0),
							style.Bottom(0),
							style.Padding(Space(3)),
						).Children(func() {
							if props.CoverBadge != "" {
								ui.Row().Children(func() {
									ui.Box().Style(
										style.MinHeight(t.ScaledHeight(22)),
										style.Padding(t.ScaledHeight(2), t.ScaledHeight(Space(2))),
										style.Radius(RadiusPill),
										style.Align(style.Center),
										style.Justify(style.Center),
										style.Background(style.RGBA(9, 9, 11, 0.62)),
									).Children(func() {
										ui.Text(props.CoverBadge).Style(
											style.FontSize(t.Type.Meta),
											style.FontWeight(600),
											style.TextColor(style.Hex("#ffffff")),
											style.SingleLine(true),
										)
									})
								})
							}
							ui.Spacer()
							if props.CoverLabel != "" {
								ui.Row().Children(func() {
									ui.Box().Style(
										style.Padding(2, Space(2)),
										style.Radius(RadiusControl),
										style.Background(style.RGBA(9, 9, 11, 0.56)),
									).Children(func() {
										ui.Text(props.CoverLabel).Style(
											style.FontSize(t.Type.Meta),
											style.FontWeight(600),
											style.TextColor(style.Hex("#ffffff")),
											style.MaxLines(1),
										)
									})
								})
							}
						})
					}
					return
				}

				ui.Column().Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Padding(Space(3)),
				).Children(func() {
					if props.CoverBadge != "" {
						ui.Row().Children(func() {
							ui.Box().Style(
								style.MinHeight(t.ScaledHeight(22)),
								style.Padding(t.ScaledHeight(2), t.ScaledHeight(Space(2))),
								style.Radius(RadiusPill),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Background(ink.Alpha(0.12)),
							).Children(func() {
								ui.Text(props.CoverBadge).Style(
									style.FontSize(t.Type.Meta),
									style.FontWeight(600),
									style.TextColor(ink),
									style.SingleLine(true),
								)
							})
						})
					}
					ui.Spacer()
					if props.CoverIcon != nil {
						ui.Box().Style(
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Width(style.Fill),
						).Children(func() {
							ui.Box().Style(
								style.Size(44),
								style.Radius(RadiusCard),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Background(ink.Alpha(0.10)),
							).Children(func() {
								ui.Icon(props.CoverIcon).Style(style.Size(22), style.TextColor(ink))
							})
						})
					}
					ui.Spacer()
					if props.CoverLabel != "" {
						ui.Text(props.CoverLabel).Style(
							style.FontSize(t.Type.Meta),
							style.FontWeight(600),
							style.TextColor(ink.Alpha(0.82)),
							style.MaxLines(1),
						)
					}
				})
			})

			// Title + optional summary
			ui.Column().Style(
				style.Width(style.Fill),
				style.Padding(Space(3), Space(3), Space(2)),
				style.Gap(Space(1) + 2),
			).Children(func() {
				ui.Text(props.Title).Style(
					style.FontSize(t.Type.Body+1),
					style.LineHeight(1.38),
					style.FontWeight(600),
					style.TextColor(t.TextPrimary),
					style.MaxLines(2),
				)
				if props.Summary != "" {
					ui.Text(props.Summary).Style(
						style.FontSize(t.Type.Compact),
						style.LineHeight(1.42),
						style.TextColor(t.TextMuted),
						style.MaxLines(2),
					)
				}
			})
		})

		// 2. Topic tag pills (clickable independently when OnTagClick != nil)
		if len(props.Tags) > 0 {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Padding(0, Space(3), Space(2)),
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
					TagPill(c, "#"+tag, false, onTag)
				}
			})
		}

		// 3. Author + interactive Like / Bookmark counters footer
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(Space(2), Space(3), Space(3)),
			style.Gap(Space(2)),
			style.Align(style.Center),
		).Children(func() {
			AvatarWith(c, AvatarProps{Name: props.AuthorName, Image: props.AuthorAvatar, Size: t.ScaledHeight(24)})
			ui.Text(props.AuthorName).Style(
				style.FontSize(t.Type.Meta),
				style.FontWeight(500),
				style.TextColor(t.TextSecondary),
				style.MaxLines(1),
				style.Grow(1),
			)

			feedCounterButton(c, IconHeart, props.Likes, props.Liked, "点赞 "+props.Title, t.Danger, props.OnLike)
			feedCounterButton(c, IconBookmark, props.Bookmarks, props.Bookmarked, "收藏 "+props.Title, t.Accent, props.OnBookmark)
		})
	})

	return card
}

func feedCounterButton(c *ui.Context, icon *ui.SVG, count int, active bool, label string, activeColor style.Color, onClick func()) ui.Element {
	t := CurrentTokens(c)
	targetFG := t.TextMuted
	targetBG := style.Transparent
	if active {
		targetFG = activeColor
		targetBG = activeColor.Alpha(0.12)
	}
	btn := ui.Row().Style(
		style.MinHeight(t.ScaledHeight(26)),
		style.Padding(t.ScaledHeight(2), t.ScaledHeight(7)),
		style.Radius(RadiusPill),
		style.Gap(4),
		style.Align(style.Center),
		style.Shrink(0),
		style.Background(targetBG),
		style.TextColor(targetFG),
		style.Origin(0.5, 0.5),
		ui.Animate(&ui.Transition{
			Animation: SpringSnappy,
			Colors:    true,
			Pose:      true,
		}),
	)

	if onClick != nil {
		btn.Style(style.Cursor(style.CursorPointer)).Role(ui.RoleButton).Label(label).OnClick(onClick)
		if !active {
			btn.Style(
				style.Hover(style.Background(t.Hover), style.TextColor(t.TextPrimary), style.Scale(1.04)),
				style.Pressed(style.Scale(0.90)),
			)
		} else {
			btn.Style(
				style.Hover(style.Scale(1.04)),
				style.Pressed(style.Scale(0.90)),
			)
		}
	}

	btn.Children(func() {
		iconSz := t.ScaledHeight(13)
		ui.Icon(icon).Style(style.Size(iconSz), style.Shrink(0))
		ui.Text(itoa(count)).Style(
			style.FontSize(t.Type.Meta),
			style.FontWeight(500),
			style.SingleLine(true),
		).ContentTransition(ui.ContentTransition{Numeric: true, Animation: SpringSnappy})
	})
	return btn
}

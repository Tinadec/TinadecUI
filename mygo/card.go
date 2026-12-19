package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func cardHoverShadow(t Tokens) style.Attr {
	if t.Dark {
		return style.Shadow(
			style.BoxShadow{Y: 4, Blur: 14, Color: style.RGBA(0, 0, 0, 0.34)},
			style.BoxShadow{Y: 1, Color: style.RGBA(255, 255, 255, 0.09), Inset: true},
		)
	}
	return style.Shadow(
		style.BoxShadow{Y: 2, Blur: 6, Color: style.RGBA(0, 0, 0, 0.06)},
		style.BoxShadow{Y: 8, Blur: 20, Color: style.RGBA(0, 0, 0, 0.06)},
	)
}

// StoreCardProps configures StoreCard, an app/plugin showcase card for Awesome Store.
type StoreCardProps struct {
	ID             string
	Title          string
	Subtitle       string
	Description    string
	Version        string
	SizeLabel      string
	Category       string
	Tags           []string
	StatusLabel    string
	StatusTone     Tone
	ActionLabel    string
	ActionVariant  ButtonVariant
	ActionDisabled bool
	Icon           *ui.SVG
	IconImage      ui.ImageSource
	Monogram       string
	Selected       bool
	Featured       bool
	OnSelect       func()
	OnAction       func()
}

// StoreCard renders a borderless floating tonal app/plugin showcase card over
// the immersive canvas, using crisp Panel fill, soft GPU elevation shadow,
// tonal icon well, status badge, metadata, tags, and an independent action button.
func StoreCard(c *ui.Context, props StoreCardProps) ui.Element {
	t := CurrentTokens(c)

	bg := t.Panel
	if props.Selected {
		bg = t.SelectedCardSurface()
	}

	cardAttrs := []style.Attr{
		style.Width(style.Fill),
		style.Padding(Space(4)),
		style.Gap(Space(3)),
		style.Radius(RadiusCard),
		style.Background(bg),
		ui.Animate(&motionMicroInteractive),
	}

	var hoverAttrs []style.Attr
	if !props.Selected {
		hoverAttrs = append(hoverAttrs, cardHoverShadow(t))
	}
	if props.OnSelect != nil {
		hoverAttrs = append(hoverAttrs, style.Y(-1.5))
		cardAttrs = append(cardAttrs, style.Pressed(style.Y(0.5)))
	}
	if len(hoverAttrs) > 0 {
		cardAttrs = append(cardAttrs, style.Hover(hoverAttrs...))
	}

	card := ui.Column().Style(cardAttrs...)
	applyCardElevation(card, t, false, props.Selected)
	if !props.Selected {
		ApplySurfaceMaterial(card, t, SurfaceCard)
	}

	card.Children(func() {
		// Clickable header + body area (separated from footer action button for clean click targets)
		body := ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Gap(Space(3)),
		))
		if props.OnSelect != nil {
			body.Style(style.Cursor(style.CursorPointer)).
				Focusable().
				Role(ui.RoleButton).
				Label(props.Title).
				OnClick(props.OnSelect)
		}
		body.Children(func() {
			// Header row: frameless real logo (or tonal icon well fallback) + title/subtitle + status badge
			ui.Row().Style(style.Of(
				style.Width(style.Fill),
				style.Gap(Space(3)),
				style.Align(style.Center),
			)).Children(func() {
				hasImg := hasImageSource(props.IconImage)
				wellSize := t.ScaledHeight(44)
				svgSize := t.ScaledHeight(20)
				if hasImg {
					imageFromSource(props.IconImage).
						Fit(ui.Contain).
						Style(style.Of(
							style.Size(wellSize),
							style.NoShrink(true),
						))
				} else {
					iconBg := t.Raised
					iconFg := t.TextPrimary
					if props.Featured || props.Selected {
						iconBg = t.Accent
						iconFg = t.AccentText
					}
					ui.Box().
						Style(style.Of(
							style.Size(wellSize),
							style.Radius(RadiusControlMD),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.NoShrink(true),
							style.Overflow(style.Clip),
							style.Background(iconBg),
						)).
						Children(func() {
							if props.Icon != nil {
								ui.Icon(props.Icon).Style(style.Of(
									style.Size(svgSize),
									style.TextColor(iconFg),
								))
							} else {
								mono := props.Monogram
								if mono == "" {
									mono = Initials(props.Title)
								}
								ui.Text(mono).Style(style.Of(
									style.FontSize(t.Type.Compact),
									style.FontWeight(style.Bold),
									style.TextColor(iconFg),
									style.SingleLine(true),
								))
							}
						})
				}

				ui.Column().Style(style.Of(
					style.Grow(1),
					style.MinWidth(0),
					style.Gap(2),
				)).Children(func() {
					ui.Text(props.Title).Style(style.Of(
						style.FontSize(t.Type.Section),
						style.FontWeight(style.Semibold),
						style.TextColor(t.TextPrimary),
						style.MaxLines(1),
					))
					if props.Subtitle != "" || props.Category != "" {
						sub := props.Subtitle
						if sub == "" {
							sub = props.Category
						}
						ui.Text(sub).Style(style.Of(
							style.FontSize(t.Type.Meta),
							style.TextColor(t.TextMuted),
							style.MaxLines(1),
						))
					}
				})

				if props.StatusLabel != "" {
					Badge(c, props.StatusLabel, props.StatusTone)
				}
			})

			// Description
			if props.Description != "" {
				ui.Text(props.Description).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.LineHeight(1.45),
					style.TextColor(t.TextSecondary),
					style.MaxLines(2),
				))
			}

			// Optional tag row
			if len(props.Tags) > 0 {
				ui.Row().Style(style.Of(
					style.Width(style.Fill),
					style.Gap(Space(1)+2),
					style.Wrap(true),
				)).Children(func() {
					for i, tag := range props.Tags {
						if i >= 3 {
							break
						}
						TagPill(c, tag, false, nil).Key("tag-" + itoa(i))
					}
				})
			}
		})

		// Footer row: clean whitespace separation (no internal divider line) + version/size + action
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.PaddingTop(Space(1)),
			style.Align(style.Center),
			style.Gap(Space(2)),
		)).Children(func() {
			ui.Row().Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(Space(2)),
				style.Align(style.Center),
			)).Children(func() {
				if props.Version != "" {
					ui.Text(props.Version).Style(style.Of(
						style.FontSize(t.Type.Meta),
						style.FontWeight(style.Medium),
						style.TextColor(t.TextMuted),
						style.SingleLine(true),
					))
				}
				if props.Version != "" && props.SizeLabel != "" {
					ui.Text("·").Style(style.Of(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextMuted),
					))
				}
				if props.SizeLabel != "" {
					ui.Text(props.SizeLabel).Style(style.Of(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextMuted),
						style.SingleLine(true),
					))
				}
			})
			if props.ActionLabel != "" {
				ButtonWith(c, props.ActionLabel, ButtonOptions{
					Variant:  props.ActionVariant,
					Size:     SizeSM,
					Disabled: props.ActionDisabled,
					OnClick:  props.OnAction,
				})
			}
		})
	})

	return card
}

// ResourceRowProps configures ResourceRow, a dense operational list row suited
// for pipelines, S3 distribution channels, build artifacts, and store lists.
type ResourceRowProps struct {
	ID          string
	Title       string
	Subtitle    string
	Meta        string
	StatusLabel string
	StatusTone  Tone
	Tags        []string
	Icon        *ui.SVG
	IconImage   ui.ImageSource
	Selected    bool
	ActionLabel string
	OnSelect    func()
	OnAction    func()
	Trailing    func()
}

// ResourceRow renders a borderless floating operational resource row with
// soft GPU shadow, tonal icon well, technical metadata, semantic status badge, and trailing action.
func ResourceRow(c *ui.Context, props ResourceRowProps) ui.Element {
	t := CurrentTokens(c)
	bg := t.Panel
	if props.Selected {
		bg = t.SelectedCardSurface()
	}

	rowAttrs := []style.Attr{
		style.Width(style.Fill),
		style.Padding(Space(3), Space(4)),
		style.Gap(Space(3)),
		style.Align(style.Center),
		style.Radius(RadiusCard),
		style.Background(bg),
		ui.Animate(&motionMicroInteractive),
	}

	var hoverAttrs []style.Attr
	if !props.Selected {
		hoverAttrs = append(hoverAttrs, cardHoverShadow(t))
	}
	if props.OnSelect != nil {
		hoverAttrs = append(hoverAttrs, style.Y(-1.0))
		rowAttrs = append(rowAttrs, style.Pressed(style.Y(0)))
	}
	if len(hoverAttrs) > 0 {
		rowAttrs = append(rowAttrs, style.Hover(hoverAttrs...))
	}

	row := ui.Row().Style(rowAttrs...)
	applyCardElevation(row, t, false, props.Selected)
	if !props.Selected {
		ApplySurfaceMaterial(row, t, SurfaceCard)
	}

	row.Children(func() {
		// Main clickable info area
		info := ui.Row().Style(style.Of(
			style.Grow(1),
			style.MinWidth(0),
			style.Gap(Space(3)),
			style.Align(style.Center),
		))
		if props.OnSelect != nil {
			info.Style(style.Cursor(style.CursorPointer)).
				Focusable().
				Role(ui.RoleButton).
				Label(props.Title).
				OnClick(props.OnSelect)
		}
		info.Children(func() {
			rowIconWell := t.ScaledHeight(36)
			rowIconSVG := t.ScaledHeight(17)
			if hasImageSource(props.IconImage) {
				imageFromSource(props.IconImage).
					Fit(ui.Contain).
					Style(style.Of(
						style.Size(rowIconWell),
						style.NoShrink(true),
					))
			} else if props.Icon != nil {
				ui.Box().
					Style(style.Of(
						style.Size(rowIconWell),
						style.Radius(RadiusControl),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.NoShrink(true),
						style.Background(t.Raised),
					)).
					Children(func() {
						ui.Icon(props.Icon).Style(style.Of(
							style.Size(rowIconSVG),
							style.TextColor(t.TextPrimary),
						))
					})
			}

			ui.Column().Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(2),
			)).Children(func() {
				ui.Row().Style(style.Of(
					style.Width(style.Fill),
					style.Gap(Space(2)),
					style.Align(style.Center),
				)).Children(func() {
					ui.Text(props.Title).Style(style.Of(
						style.FontSize(t.Type.Body),
						style.FontWeight(style.Semibold),
						style.TextColor(t.TextPrimary),
						style.MaxLines(1),
					))
					for i, tag := range props.Tags {
						if i >= 2 {
							break
						}
						Badge(c, tag, ToneNeutral).Key("rtag-" + itoa(i))
					}
				})
				if props.Subtitle != "" {
					ui.Text(props.Subtitle).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.TextColor(t.TextSecondary),
						style.MaxLines(1),
					))
				}
				if props.Meta != "" {
					ui.Text(props.Meta).Style(style.Of(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					))
				}
			})
		})

		if props.StatusLabel != "" {
			Badge(c, props.StatusLabel, props.StatusTone)
		}
		if props.Trailing != nil {
			props.Trailing()
		}
		if props.ActionLabel != "" {
			ButtonWith(c, props.ActionLabel, ButtonOptions{
				Variant: ButtonOutline,
				Size:    SizeSM,
				OnClick: props.OnAction,
			})
		}
	})

	return row
}

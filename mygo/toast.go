package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastTone selects the independent semantic status accent of ToastCard.
type ToastTone int

const (
	ToastDefault ToastTone = iota
	ToastSuccess
	ToastWarning
	ToastDanger
	ToastInfo
)

func parseToastTone(kind string) ToastTone {
	switch kind {
	case "success":
		return ToastSuccess
	case "warning", "warn":
		return ToastWarning
	case "error", "danger":
		return ToastDanger
	case "info":
		return ToastInfo
	default:
		return ToastDefault
	}
}

func toastIconAndColor(t Tokens, tone ToastTone) (*ui.SVG, style.Color) {
	switch tone {
	case ToastSuccess:
		return IconCheck, t.Success
	case ToastWarning:
		return IconAlert, t.Warning
	case ToastDanger:
		return IconAlert, t.Danger
	case ToastInfo:
		return IconInfo, t.Info
	default:
		return IconInfo, t.TextSecondary
	}
}

// ToastCard renders a standalone opaque Monochrome Zinc toast card matching
// the Vue Sonner styling (solid raised/panel fill, hairline border, status icon).
func ToastCard(c *ui.Context, title, description string, tone ToastTone, onClose func()) ui.Element {
	t := CurrentTokens(c)
	icon, fg := toastIconAndColor(t, tone)
	return ui.Row().Style(style.Of(
		style.Width(340),
		style.Padding(Space(3), Space(3)+4),
		style.Gap(Space(2)+2),
		style.Align(style.Start),
		style.Radius(RadiusControlMD),
		style.Background(t.Panel),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.22)}),
	)).Children(func() {
		ui.Icon(icon).Style(style.Of(
			style.Size(16),
			style.TextColor(fg),
			style.MarginTop(1),
			style.NoShrink(true),
		))
		ui.Column().Style(style.Of(style.Grow(1), style.Gap(2))).Children(func() {
			if title != "" {
				ui.Text(title).Style(style.Of(
					style.FontSize(t.Type.Body),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
				))
			}
			if description != "" {
				ui.Text(description).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.LineHeight(1.4),
					style.TextColor(t.TextSecondary),
				))
			}
		})
		if onClose != nil {
			IconButton(c, IconClose, "Dismiss", onClose)
		}
	})
}

// ToastViewport wires MyGo's native toast layer to TinadecUI Monochrome Zinc styling.
func ToastViewport(c *ui.Context) {
	t := CurrentTokens(c)
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(style.Of(
			style.Position(style.Absolute),
			style.Bottom(Space(4)),
			style.Right(Space(4)),
			style.Gap(Space(2)),
			style.ZIndex(999),
		))
	}, func(tp ui.ToastParts) {
		tone := parseToastTone(tp.Type)
		icon, fg := toastIconAndColor(t, tone)
		tp.Root.Style(style.Of(
			style.Width(340),
			style.Padding(Space(3), Space(3)+4),
			style.Gap(Space(2)+2),
			style.Align(style.Start),
			style.Radius(RadiusControlMD),
			style.Background(t.Panel),
			style.BorderWidth(1), style.BorderColor(t.BorderDefault),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.22)}),
		)).Children(func() {
			ui.Icon(icon).Style(style.Of(
				style.Size(16),
				style.TextColor(fg),
				style.MarginTop(1),
				style.NoShrink(true),
			))
			ui.Column().Style(style.Of(style.Grow(1), style.Gap(2))).Children(func() {
				if tp.Title != "" {
					ui.Text(tp.Title).Style(style.Of(
						style.FontSize(t.Type.Body),
						style.FontWeight(style.Medium),
						style.TextColor(t.TextPrimary),
					))
				}
				if tp.Description != "" {
					ui.Text(tp.Description).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.LineHeight(1.4),
						style.TextColor(t.TextSecondary),
					))
				}
			})
			if tp.Action != "" {
				tp.ActionButton().Style(style.Of(
					style.Padding(4, Space(2)),
					style.Radius(RadiusControl),
					style.Background(t.Accent),
					style.TextColor(t.AccentText),
					style.Cursor(style.CursorPointer),
				)).Children(func() {
					ui.Text(tp.Action).Style(style.Of(style.FontSize(t.Type.Meta), style.FontWeight(style.Medium)))
				})
			}
		})
	})
}

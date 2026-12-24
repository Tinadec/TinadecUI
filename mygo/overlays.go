package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogOptions configures Dialog.
type DialogOptions struct {
	Title       string
	Description string
	MaxWidth    float32
	ShowClose   bool
}

// Dialog renders a centered Monochrome Zinc modal dialog over a dimmed backdrop.
func Dialog(c *ui.Context, open *ui.Signal[bool], opts DialogOptions, content func()) {
	t := CurrentTokens(c)
	maxW := opts.MaxWidth
	if maxW <= 0 {
		maxW = 460
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Of(
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(Space(6)),
			style.Background(style.RGBA(0, 0, 0, 0.5)),
		))
		panel.Style(style.Of(
			style.Width(style.Fill),
			style.MaxWidth(maxW),
			style.Padding(Space(5)),
			style.Gap(Space(4)),
			style.Radius(RadiusIsland),
			style.Background(t.Panel),
			style.BorderWidth(1), style.BorderColor(t.BorderDefault),
			style.Shadow(style.BoxShadow{Y: 12, Blur: 32, Color: style.RGBA(0, 0, 0, 0.28)}),
			style.Direction(style.Vertical),
		))

		if opts.Title != "" || opts.Description != "" || opts.ShowClose {
			ui.Row().Style(style.Of(
				style.Width(style.Fill),
				style.Align(style.Start),
				style.Justify(style.SpaceBetween),
				style.Gap(Space(3)),
			)).Children(func() {
				ui.Column().Style(style.Of(style.Grow(1), style.Gap(4))).Children(func() {
					if opts.Title != "" {
						ui.Text(opts.Title).Style(style.Of(
							style.FontSize(t.Type.Section+1),
							style.FontWeight(style.Semibold),
							style.TextColor(t.TextPrimary),
						))
					}
					if opts.Description != "" {
						ui.Text(opts.Description).Style(style.Of(
							style.FontSize(t.Type.Compact),
							style.LineHeight(1.45),
							style.TextColor(t.TextSecondary),
						))
					}
				})
				if opts.ShowClose {
					IconButton(c, IconClose, "Close", func() { open.Set(false) })
				}
			})
		}
		if content != nil {
			content()
		}
	})
}

// AlertDialogOptions configures AlertDialog.
type AlertDialogOptions struct {
	Title        string
	Description  string
	CancelLabel  string
	ConfirmLabel string
	Destructive  bool
	OnConfirm    func()
	OnCancel     func()
}

// AlertDialog renders a confirmation dialog with explicit cancel and confirm actions.
func AlertDialog(c *ui.Context, open *ui.Signal[bool], opts AlertDialogOptions) {
	cancelLabel := opts.CancelLabel
	if cancelLabel == "" {
		cancelLabel = "Cancel"
	}
	confirmLabel := opts.ConfirmLabel
	if confirmLabel == "" {
		confirmLabel = "Confirm"
	}
	confirmVariant := ButtonPrimary
	if opts.Destructive {
		confirmVariant = ButtonDanger
	}

	Dialog(c, open, DialogOptions{
		Title:       opts.Title,
		Description: opts.Description,
		MaxWidth:    420,
	}, func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Justify(style.End),
			style.Gap(Space(2)),
		)).Children(func() {
			ButtonWith(c, cancelLabel, ButtonOptions{
				Variant: ButtonOutline,
				Size:    SizeSM,
				OnClick: func() {
					open.Set(false)
					if opts.OnCancel != nil {
						opts.OnCancel()
					}
				},
			})
			ButtonWith(c, confirmLabel, ButtonOptions{
				Variant: confirmVariant,
				Size:    SizeSM,
				OnClick: func() {
					open.Set(false)
					if opts.OnConfirm != nil {
						opts.OnConfirm()
					}
				},
			})
		})
	})
}

// DrawerSide controls which window edge Drawer attaches to.
type DrawerSide int

const (
	DrawerBottom DrawerSide = iota
	DrawerRight
	DrawerLeft
	DrawerTop
)

// DrawerOptions configures Drawer.
type DrawerOptions struct {
	Side        DrawerSide
	Title       string
	Description string
	Size        float32 // Width for left/right, max height for top/bottom.
}

// Drawer renders an edge-attached slide panel built on ui.DialogBase.
func Drawer(c *ui.Context, open *ui.Signal[bool], opts DrawerOptions, content func()) {
	t := CurrentTokens(c)
	sz := opts.Size
	if sz <= 0 {
		if opts.Side == DrawerLeft || opts.Side == DrawerRight {
			sz = 360
		} else {
			sz = 320
		}
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		var backdropAttrs []style.Attr
		backdropAttrs = append(backdropAttrs, style.Background(style.RGBA(0, 0, 0, 0.5)))

		panelAttrs := []style.Attr{
			style.Background(t.Panel),
			style.Padding(Space(5)),
			style.Gap(Space(3)),
			style.Direction(style.Vertical),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 28, Color: style.RGBA(0, 0, 0, 0.28)}),
		}

		switch opts.Side {
		case DrawerRight:
			backdropAttrs = append(backdropAttrs, style.Justify(style.End), style.Align(style.Stretch))
			panelAttrs = append(panelAttrs, style.Width(sz), style.Height(style.Fill), style.BorderWidth(1), style.BorderColor(t.BorderDefault))
		case DrawerLeft:
			backdropAttrs = append(backdropAttrs, style.Justify(style.Start), style.Align(style.Stretch))
			panelAttrs = append(panelAttrs, style.Width(sz), style.Height(style.Fill), style.BorderWidth(1), style.BorderColor(t.BorderDefault))
		case DrawerTop:
			backdropAttrs = append(backdropAttrs, style.Justify(style.Stretch), style.Align(style.Start))
			panelAttrs = append(panelAttrs, style.Width(style.Fill), style.MaxHeight(sz), style.Radius(RadiusIsland), style.BorderWidth(1), style.BorderColor(t.BorderDefault))
		default:
			backdropAttrs = append(backdropAttrs, style.Justify(style.Stretch), style.Align(style.End))
			panelAttrs = append(panelAttrs, style.Width(style.Fill), style.MaxHeight(sz), style.Radius(RadiusIsland), style.BorderWidth(1), style.BorderColor(t.BorderDefault))
		}

		backdrop.Style(backdropAttrs...)
		panel.Style(panelAttrs...)

		if opts.Side == DrawerBottom {
			ui.Row().Style(style.Of(style.Width(style.Fill), style.Justify(style.Center))).Children(func() {
				ui.Box().Style(style.Of(
					style.Width(48),
					style.Height(4),
					style.Radius(RadiusPill),
					style.Background(t.BorderDefault),
				))
			})
		}

		if opts.Title != "" || opts.Description != "" {
			ui.Row().Style(style.Of(
				style.Width(style.Fill),
				style.Align(style.Start),
				style.Justify(style.SpaceBetween),
				style.Gap(Space(2)),
			)).Children(func() {
				ui.Column().Style(style.Of(style.Grow(1), style.Gap(4))).Children(func() {
					if opts.Title != "" {
						ui.Text(opts.Title).Style(style.Of(
							style.FontSize(t.Type.Section),
							style.FontWeight(style.Semibold),
							style.TextColor(t.TextPrimary),
						))
					}
					if opts.Description != "" {
						ui.Text(opts.Description).Style(style.Of(
							style.FontSize(t.Type.Compact),
							style.TextColor(t.TextSecondary),
						))
					}
				})
				IconButton(c, IconClose, "Close", func() { open.Set(false) })
			})
		}

		if content != nil {
			content()
		}
	})
}

// Popover renders a floating Monochrome Zinc popover panel anchored to anchor.
func Popover(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], content func(), place ...ui.Placement) {
	t := CurrentTokens(c)
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(style.Of(
			style.Padding(Space(3)+2),
			style.Gap(Space(2)),
			style.Radius(RadiusControlMD),
			style.Background(t.Panel),
			style.BorderWidth(1), style.BorderColor(t.BorderDefault),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.16)}),
			style.Direction(style.Vertical),
		))
		if content != nil {
			content()
		}
	}, place...)
}

// Tooltip attaches a crisp high-contrast Monochrome Zinc tooltip to anchor.
func Tooltip(c *ui.Context, anchor ui.Element, text string) {
	t := CurrentTokens(c)
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(style.Of(
			style.Padding(t.ScaledHeight(4), t.ScaledHeight(Space(2)+2)),
			style.Radius(RadiusControl),
			style.Background(t.Accent),
			style.TextColor(t.AccentText),
			style.Shadow(style.BoxShadow{Y: 2, Blur: 8, Color: style.RGBA(0, 0, 0, 0.18)}),
		)).Children(func() {
			ui.Text(text).Style(style.Of(
				style.FontSize(t.Type.Meta),
				style.FontWeight(style.Medium),
				style.TextColor(t.AccentText),
			))
		})
	})
}

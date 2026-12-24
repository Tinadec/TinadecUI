package tinadecui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenuItem describes one action inside ContextMenu.
type ContextMenuItem struct {
	Label       string
	Shortcut    string
	Destructive bool
	Separator   bool
	OnSelect    func()
}

// ContextMenu attaches a Monochrome Zinc secondary-click menu to target.
func ContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], items []ContextMenuItem) {
	t := CurrentTokens(c)
	m := ui.ContextMenuBase(target, open)
	m.Popup(func(panel ui.Element) {
		panel.Style(style.Of(
			style.MinWidth(180),
			style.Padding(Space(1)),
			style.Gap(2),
			style.Radius(RadiusControlMD),
			style.Background(t.Panel),
			style.BorderWidth(1),
			style.BorderColor(t.BorderDefault),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.2)}),
			style.Direction(style.Vertical),
		))
		for _, item := range items {
			it := item
			if it.Separator {
				m.Separator().Style(style.Of(
					style.Height(1),
					style.Width(style.Fill),
					style.MarginY(2),
					style.Background(t.BorderMuted),
				))
				continue
			}
			fg := t.TextPrimary
			if it.Destructive {
				fg = t.Danger
			}
			m.Item().
				Label(it.Label).
				OnClick(func() {
					if it.OnSelect != nil {
						it.OnSelect()
					}
				}).
				Style(style.Of(
					style.Width(style.Fill),
					style.MinHeight(t.ScaledHeight(HeightSM)),
					style.Padding(4, Space(2)+2),
					style.Gap(Space(3)),
					style.Align(style.Center),
					style.Justify(style.SpaceBetween),
					style.Radius(RadiusControl),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(t.Hover)),
				)).
				Children(func() {
					ui.Text(it.Label).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.TextColor(fg),
					))
					if it.Shortcut != "" {
						ui.Text(it.Shortcut).Style(style.Of(
							style.FontSize(t.Type.Meta),
							style.TextColor(t.TextMuted),
						))
					}
				})
		}
	})
}

// Combobox renders a searchable Monochrome Zinc combobox backed by text.
func Combobox(c *ui.Context, text *ui.Signal[string], options []string, placeholder string, onSelect func(string)) ui.Element {
	t := CurrentTokens(c)
	cb := ui.ComboboxBase(text)
	cb.Input.
		Placeholder(placeholder).
		Style(style.Of(
			style.Width(style.Fill),
			style.MinHeight(t.ScaledHeight(HeightMD)),
			style.Padding(0, Space(3)),
			style.Radius(RadiusControl),
			style.Background(t.ControlSurface()),
			style.BorderWidth(1),
			style.BorderColor(t.BorderDefault),
			style.FontSize(t.Type.Body),
			style.TextColor(t.TextPrimary),
		))
	cb.Popup(func(panel ui.Element) {
		panel.Style(style.Of(
			style.Padding(Space(1)),
			style.Gap(2),
			style.MaxHeight(240),
			style.Overflow(style.Scroll),
			style.Radius(RadiusControlMD),
			style.Background(t.Panel),
			style.BorderWidth(1),
			style.BorderColor(t.BorderDefault),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.18)}),
			style.Direction(style.Vertical),
		))
		matches := func() []string {
			q := strings.ToLower(strings.TrimSpace(cb.Filter()))
			if q == "" {
				return options
			}
			out := make([]string, 0, len(options))
			for _, o := range options {
				if strings.Contains(strings.ToLower(o), q) {
					out = append(out, o)
				}
			}
			return out
		}
		ui.For(matches, func(s string) string { return s }, func(opt string) {
			cb.Item(opt).
				OnClick(func() {
					if onSelect != nil {
						onSelect(opt)
					}
				}).
				Style(style.Of(
					style.Width(style.Fill),
					style.MinHeight(t.ScaledHeight(HeightSM)),
					style.Padding(4, Space(2)+2),
					style.Radius(RadiusControl),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(t.Hover)),
					style.Checked(style.Background(t.Selected)),
				)).
				Children(func() {
					ui.Text(opt).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.TextColor(t.TextPrimary),
					))
				})
		})
		cb.Empty(func() {
			ui.Box().Style(style.Padding(Space(2), Space(3))).Children(func() {
				ui.Text("No matching options").Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.TextColor(t.TextMuted),
				))
			})
		})
	})
	return ui.Box().Style(style.Width(style.Fill))
}

// CommandItem describes an action row inside CommandPalette.
type CommandItem struct {
	Label    string
	Shortcut string
	Icon     *ui.SVG
	OnRun    func()
}

// CommandPalette renders a Monochrome Zinc filterable command list card.
func CommandPalette(c *ui.Context, query *ui.Signal[string], items []CommandItem, placeholder string) ui.Element {
	t := CurrentTokens(c)
	if placeholder == "" {
		placeholder = "Type a command or search..."
	}
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Radius(RadiusCard),
		style.Background(t.Panel),
		style.BorderWidth(1),
		style.BorderColor(t.BorderDefault),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.16)}),
		style.Overflow(style.Clip),
	)).Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.MinHeight(t.ScaledHeight(HeightLG)),
			style.Padding(0, Space(3)),
			style.Gap(Space(2)),
			style.Align(style.Center),
		)).Children(func() {
			ui.Icon(IconSearch).Style(style.Of(style.Size(15), style.TextColor(t.TextMuted), style.NoShrink(true)))
			ui.TextInput(query).
				Placeholder(placeholder).
				Style(style.Of(
					style.Grow(1),
					style.FontSize(t.Type.Body),
					style.TextColor(t.TextPrimary),
					style.Background(style.Transparent),
				))
		})
		Divider(c)
		filtered := func() []CommandItem {
			q := ""
			if query != nil {
				q = strings.ToLower(strings.TrimSpace(query.Get()))
			}
			if q == "" {
				return items
			}
			out := make([]CommandItem, 0, len(items))
			for _, it := range items {
				if strings.Contains(strings.ToLower(it.Label), q) {
					out = append(out, it)
				}
			}
			return out
		}
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.MaxHeight(260),
			style.Padding(Space(1)),
			style.Gap(2),
			style.Overflow(style.Scroll),
		)).Children(func() {
			ui.For(filtered, func(it CommandItem) string { return it.Label }, func(it CommandItem) {
				row := ui.Row().
					Label(it.Label).
					Style(style.Of(
						style.Width(style.Fill),
						style.MinHeight(t.ScaledHeight(HeightSM+2)),
						style.Padding(4, Space(2)+2),
						style.Gap(Space(2)),
						style.Align(style.Center),
						style.Justify(style.SpaceBetween),
						style.Radius(RadiusControl),
						style.Cursor(style.CursorPointer),
						style.Hover(style.Background(t.Hover)),
					)).
					Children(func() {
						ui.Row().Style(style.Of(style.Align(style.Center), style.Gap(Space(2)))).Children(func() {
							if it.Icon != nil {
								ui.Icon(it.Icon).Style(style.Of(style.Size(14), style.TextColor(t.TextSecondary)))
							}
							ui.Text(it.Label).Style(style.Of(
								style.FontSize(t.Type.Compact),
								style.TextColor(t.TextPrimary),
							))
						})
						if it.Shortcut != "" {
							Kbd(c, it.Shortcut)
						}
					})
				if it.OnRun != nil {
					row.Focusable().Role(ui.RoleButton).OnClick(it.OnRun)
				}
			})
		})
	})
}

// RangeCalendar wraps MyGo's native DateRangeInput with TinadecUI sizing and Monochrome Zinc chrome.
func RangeCalendar(c *ui.Context, r *ui.Signal[ui.DateRange]) ui.Element {
	t := CurrentTokens(c)
	return ui.DateRangeInput(r).Style(style.Of(
		style.MinHeight(t.ScaledHeight(HeightMD)),
		style.Radius(RadiusControl),
		style.Background(t.ControlSurface()),
		style.BorderWidth(1),
		style.BorderColor(t.BorderDefault),
		style.TextColor(t.TextPrimary),
		style.FontSize(t.Type.Compact),
	))
}

// Select wraps MyGo's native Select control with TinadecUI Monochrome Zinc styling.
func Select(c *ui.Context, selected *ui.Signal[string], options []string) ui.Element {
	t := CurrentTokens(c)
	return ui.Select(selected, options).Style(style.Of(
		style.MinHeight(t.ScaledHeight(HeightMD)),
		style.Radius(RadiusControl),
		style.Background(t.ControlSurface()),
		style.BorderWidth(1),
		style.BorderColor(t.BorderDefault),
		style.TextColor(t.TextPrimary),
		style.FontSize(t.Type.Compact),
	))
}

// AspectBox renders a box constrained to width and width/ratio height.
func AspectBox(c *ui.Context, width, ratio float32, content func()) ui.Element {
	t := CurrentTokens(c)
	if ratio <= 0 {
		ratio = 16.0 / 9.0
	}
	attrs := []style.Attr{
		style.Radius(RadiusCard),
		style.Background(t.Raised),
		style.BorderWidth(1),
		style.BorderColor(t.BorderCard),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Overflow(style.Clip),
	}
	if width > 0 {
		attrs = append(attrs, style.Width(width), style.Height(width/ratio))
	} else {
		attrs = append(attrs, style.Width(style.Fill), style.Height(180))
	}
	return ui.Box().Style(attrs...).Children(content)
}

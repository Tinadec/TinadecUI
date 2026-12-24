package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ItemOptions configures Item.
type ItemOptions struct {
	Icon        *ui.SVG
	Title       string
	Description string
	Trailing    func()
	Outlined    bool
	OnClick     func()
}

// Item renders a clean structured list row inspired by shadcn-vue Item.
func Item(c *ui.Context, opts ItemOptions) ui.Element {
	t := CurrentTokens(c)
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Padding(Space(2)+2, Space(3)),
		style.Gap(Space(3)),
		style.Align(style.Center),
		style.Radius(RadiusCard),
		ui.Animate(&motionMicroInteractive),
	}
	if opts.Outlined {
		attrs = append(attrs,
			style.Background(t.Panel),
			style.BorderWidth(1), style.BorderColor(t.BorderCard),
		)
	}
	if opts.OnClick != nil {
		attrs = append(attrs,
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(t.Hover)),
		)
	}

	row := ui.Row().Style(attrs...)
	if opts.OnClick != nil {
		row.Focusable().Role(ui.RoleButton).Label(opts.Title).OnClick(opts.OnClick)
	}
	return row.Children(func() {
		if opts.Icon != nil {
			ui.Box().Style(style.Of(
				style.Size(t.ScaledHeight(32)),
				style.Radius(RadiusControl),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Background(t.Raised),
				style.NoShrink(true),
			)).Children(func() {
				ui.Icon(opts.Icon).Style(style.Of(
					style.Size(16),
					style.TextColor(t.TextSecondary),
				))
			})
		}
		ui.Column().Style(style.Of(style.Grow(1), style.Gap(2))).Children(func() {
			if opts.Title != "" {
				ui.Text(opts.Title).Style(style.Of(
					style.FontSize(t.Type.Body),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
					style.MaxLines(1),
				))
			}
			if opts.Description != "" {
				ui.Text(opts.Description).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.TextColor(t.TextMuted),
					style.MaxLines(2),
				))
			}
		})
		if opts.Trailing != nil {
			opts.Trailing()
		}
	})
}

// DataTableColumn defines one header column in DataTable.
type DataTableColumn struct {
	Label string
	Width float32 // 0 means flexible Grow(1).
}

// DataTable renders a calm Monochrome Zinc tabular grid with hairline row dividers.
func DataTable(c *ui.Context, cols []DataTableColumn, rows [][]string) ui.Element {
	t := CurrentTokens(c)
	cellStyle := func(col DataTableColumn) []style.Attr {
		attrs := []style.Attr{
			style.Padding(Space(2)+1, Space(3)),
			style.Align(style.Center),
		}
		if col.Width > 0 {
			attrs = append(attrs, style.Width(col.Width), style.NoShrink(true))
		} else {
			attrs = append(attrs, style.Grow(1))
		}
		return attrs
	}

	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Radius(RadiusCard),
		style.Background(t.Panel),
		style.BorderWidth(1), style.BorderColor(t.BorderCard),
		style.Overflow(style.Clip),
	)).Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Background(t.Raised),
		)).Children(func() {
			for _, col := range cols {
				ui.Box().Style(cellStyle(col)...).Children(func() {
					ui.Text(col.Label).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.FontWeight(style.Medium),
						style.TextColor(t.TextMuted),
						style.MaxLines(1),
					))
				})
			}
		})
		for _, r := range rows {
			Divider(c)
			ui.Row().Style(style.Of(
				style.Width(style.Fill),
				style.Hover(style.Background(t.Hover)),
			)).Children(func() {
				for i, col := range cols {
					val := ""
					if i < len(r) {
						val = r[i]
					}
					ui.Box().Style(cellStyle(col)...).Children(func() {
						ui.Text(val).Style(style.Of(
							style.FontSize(t.Type.Compact),
							style.TextColor(t.TextPrimary),
							style.MaxLines(1),
						))
					})
				}
			})
		}
	})
}

// AvatarGroup renders a row of overlapping circular avatars with an optional overflow counter.
func AvatarGroup(c *ui.Context, names []string, size float32, max int) ui.Element {
	t := CurrentTokens(c)
	if size <= 0 {
		size = 32
	}
	show := names
	extra := 0
	if max > 0 && len(names) > max {
		show = names[:max]
		extra = len(names) - max
	}
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(-size * 0.25),
	)).Children(func() {
		for _, name := range show {
			ui.Box().Style(style.Of(
				style.Radius(RadiusPill),
				style.BorderWidth(2), style.BorderColor(t.Canvas),
			)).Children(func() {
				Avatar(c, name, size)
			})
		}
		if extra > 0 {
			ui.Box().Style(style.Of(
				style.Size(size),
				style.Radius(RadiusPill),
				style.Background(t.Raised),
				style.BorderWidth(2), style.BorderColor(t.Canvas),
				style.Align(style.Center),
				style.Justify(style.Center),
			)).Children(func() {
				ui.Text("+"+itoa(extra)).Style(style.Of(
					style.FontSize(t.Type.Meta),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextSecondary),
				))
			})
		}
	})
}

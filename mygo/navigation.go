package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Breadcrumb renders a horizontal navigation trail with chevron separators.
func Breadcrumb(c *ui.Context, items []string, onSelect func(index int)) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(1)),
		style.Wrap(true),
	)).Children(func() {
		for i, label := range items {
			idx := i
			last := i == len(items)-1
			fg := t.TextMuted
			weight := style.Weight(400)
			if last {
				fg = t.TextPrimary
				weight = style.Medium
			}
			el := ui.Text(label).Style(style.Of(
				style.FontSize(t.Type.Compact),
				style.FontWeight(weight),
				style.TextColor(fg),
			))
			if !last && onSelect != nil {
				el.Style(style.Of(
					style.Cursor(style.CursorPointer),
					style.Hover(style.TextColor(t.TextPrimary)),
				)).Focusable().Role(ui.RoleLink).OnClick(func() { onSelect(idx) })
			}
			if !last {
				ui.Icon(IconChevronRight).Style(style.Of(
					style.Size(12),
					style.TextColor(t.TextMuted),
				))
			}
		}
	})
}

// Pagination renders compact Monochrome Zinc page navigation controls (1-indexed page).
func Pagination(c *ui.Context, page, totalPages int, onChange func(page int)) ui.Element {
	t := CurrentTokens(c)
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	btnSz := t.ScaledHeight(HeightSM)
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(1)),
	)).Children(func() {
		prev := IconButton(c, IconChevronLeft, "Previous page", func() {
			if page > 1 && onChange != nil {
				onChange(page - 1)
			}
		})
		if page <= 1 {
			prev.Style(style.Opacity(0.4))
		}
		for p := 1; p <= totalPages; p++ {
			target := p
			active := p == page
			bg := style.Transparent
			fg := t.TextSecondary
			if active {
				bg = t.Accent
				fg = t.AccentText
			}
			btn := ui.Box().
				Label("Page "+itoa(target)).
				Style(style.Of(
					style.MinWidth(btnSz),
					style.Height(btnSz),
					style.Padding(0, Space(2)),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Radius(RadiusControl),
					style.Background(bg),
					style.TextColor(fg),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(func() style.Color {
						if active {
							return t.AccentHover
						}
						return t.Hover
					}())),
				)).
				Children(func() {
					ui.Text(itoa(target)).Style(style.Of(
						style.FontSize(t.Type.Compact),
						style.FontWeight(style.Medium),
						style.MaxLines(1),
					))
				})
			if onChange != nil {
				btn.Focusable().Role(ui.RoleButton).OnClick(func() { onChange(target) })
			}
		}
		next := IconButton(c, IconChevronRight, "Next page", func() {
			if page < totalPages && onChange != nil {
				onChange(page + 1)
			}
		})
		if page >= totalPages {
			next.Style(style.Opacity(0.4))
		}
	})
}

// Alert renders an inline semantic callout card with an icon and explicit text.
func Alert(c *ui.Context, title, description string, tone Tone) ui.Element {
	t := CurrentTokens(c)
	fg, bg, border := t.ToneColors(tone)
	icon := IconInfo
	switch tone {
	case ToneWarning, ToneDanger:
		icon = IconAlert
	case ToneSuccess:
		icon = IconCheck
	}
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Padding(Space(3), Space(3)+4),
		style.Gap(Space(2)+2),
		style.Align(style.Start),
		style.Radius(RadiusCard),
		style.Background(bg),
		style.BorderWidth(1), style.BorderColor(border),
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
					style.FontWeight(style.Semibold),
					style.TextColor(t.TextPrimary),
				))
			}
			if description != "" {
				ui.Text(description).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.LineHeight(1.45),
					style.TextColor(t.TextSecondary),
				))
			}
		})
	})
}

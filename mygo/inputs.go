package tinadecui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Kbd renders a crisp monochrome keyboard shortcut keycap.
func Kbd(c *ui.Context, label string) ui.Element {
	t := CurrentTokens(c)
	return ui.Box().Style(style.Of(
		style.MinWidth(t.ScaledHeight(20)),
		style.Height(t.ScaledHeight(20)),
		style.Padding(0, 6),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Radius(4),
		style.Background(t.Raised),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
		style.NoShrink(true),
	)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(t.Type.Meta),
			style.FontWeight(style.Medium),
			style.TextColor(t.TextSecondary),
			style.MaxLines(1),
		))
	})
}

// KbdGroup renders a compact sequence of keycaps (e.g. Ctrl + K).
func KbdGroup(c *ui.Context, keys ...string) ui.Element {
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(4),
		style.NoShrink(true),
	)).Children(func() {
		for _, k := range keys {
			Kbd(c, k)
		}
	})
}

// InputGroup wraps a text input and inline addons inside one hairline-bordered container.
func InputGroup(c *ui.Context, fn func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(t.ScaledHeight(HeightMD)),
		style.Padding(0, Space(2)),
		style.Gap(Space(2)),
		style.Align(style.Center),
		style.Radius(RadiusControl),
		style.Background(t.ControlSurface()),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
	)).Children(fn)
}

// InputGroupAddon renders a muted icon or short text prefix/suffix inside InputGroup.
func InputGroupAddon(c *ui.Context, icon *ui.SVG, text string) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(4),
		style.NoShrink(true),
	)).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.Of(
				style.Size(t.ScaledHeight(14)),
				style.TextColor(t.TextMuted),
			))
		}
		if text != "" {
			ui.Text(text).Style(style.Of(
				style.FontSize(t.Type.Compact),
				style.TextColor(t.TextMuted),
				style.MaxLines(1),
			))
		}
	})
}

// ButtonGroup joins related buttons into a compact bordered horizontal bar.
func ButtonGroup(c *ui.Context, fn func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Radius(RadiusControl),
		style.Background(t.Raised),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
		style.Overflow(style.Clip),
		style.NoShrink(true),
	)).Children(fn)
}

// PinInput renders a slot-based verification code display (length >= 1) backed by value.
func PinInput(c *ui.Context, value *ui.Signal[string], length int) ui.Element {
	t := CurrentTokens(c)
	if length <= 0 {
		length = 4
	}
	cellSz := t.ScaledHeight(36)
	return ui.Row().Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(1)+2),
	)).Children(func() {
		for i := 0; i < length; i++ {
			idx := i
			ui.Box().Style(style.Of(
				style.Size(cellSz),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Radius(RadiusControl),
				style.Background(t.ControlSurface()),
				style.BorderWidth(1), style.BorderColor(t.BorderDefault),
			)).Children(func() {
				ui.Text(func() string {
					if value == nil {
						return "○"
					}
					r := []rune(value.Get())
					if idx < len(r) {
						return string(r[idx])
					}
					return "○"
				}).Style(style.Of(
					style.FontSize(t.Type.Body),
					style.FontWeight(style.Semibold),
					style.TextColor(t.TextPrimary),
					style.MaxLines(1),
				))
			})
		}
	})
}

// TagsInput renders removable monochrome tag chips plus an inline text field to add tags.
func TagsInput(c *ui.Context, tags *ui.Signal[[]string], placeholder string) ui.Element {
	t := CurrentTokens(c)
	draft := ui.NewSignal("")
	addTag := func() {
		if tags == nil {
			return
		}
		raw := strings.TrimSpace(draft.Peek())
		if raw == "" {
			return
		}
		cur := tags.Peek()
		for _, existing := range cur {
			if existing == raw {
				draft.Set("")
				return
			}
		}
		next := make([]string, len(cur)+1)
		copy(next, cur)
		next[len(cur)] = raw
		tags.Set(next)
		draft.Set("")
	}
	removeTag := func(target string) {
		if tags == nil {
			return
		}
		cur := tags.Peek()
		next := make([]string, 0, len(cur))
		for _, item := range cur {
			if item != target {
				next = append(next, item)
			}
		}
		tags.Set(next)
	}

	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(t.ScaledHeight(HeightMD)),
		style.Padding(Space(1)+2, Space(2)),
		style.Gap(Space(1)+2),
		style.Wrap(true),
		style.Align(style.Center),
		style.Radius(RadiusControl),
		style.Background(t.ControlSurface()),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
	)).Children(func() {
		ui.For(tags, func(s string) string { return s }, func(tag string) {
			ui.Row().Style(style.Of(
				style.Padding(2, 6),
				style.Gap(4),
				style.Align(style.Center),
				style.Radius(4),
				style.Background(t.Raised),
				style.BorderWidth(1), style.BorderColor(t.BorderMuted),
			)).Children(func() {
				ui.Text(tag).Style(style.Of(
					style.FontSize(t.Type.Meta),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
					style.MaxLines(1),
				))
				ui.Box().
					Label("Remove "+tag).
					Focusable().
					Role(ui.RoleButton).
					OnClick(func() { removeTag(tag) }).
					Style(style.Of(
						style.Size(14),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Cursor(style.CursorPointer),
						style.TextColor(t.TextMuted),
						style.Hover(style.TextColor(t.TextPrimary)),
					)).
					Children(func() {
						ui.Icon(IconClose).Style(style.Size(10))
					})
			})
		})
		inp := ui.TextInput(draft).
			Placeholder(placeholder).
			OnSubmit(addTag).
			Style(style.Of(
				style.Grow(1),
				style.MinWidth(80),
				style.FontSize(t.Type.Compact),
				style.TextColor(t.TextPrimary),
				style.Background(style.Transparent),
			))
		_ = inp
	})
}

// Field renders a labeled form field with optional helper description and error message.
func Field(c *ui.Context, label, description, errText string, content func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Gap(Space(1)+2),
	)).Children(func() {
		if label != "" {
			ui.Text(label).Style(style.Of(
				style.FontSize(t.Type.Compact),
				style.FontWeight(style.Medium),
				style.TextColor(t.TextPrimary),
			))
		}
		if content != nil {
			content()
		}
		if errText != "" {
			ui.Text(errText).Style(style.Of(
				style.FontSize(t.Type.Meta),
				style.TextColor(t.Danger),
			))
		} else if description != "" {
			ui.Text(description).Style(style.Of(
				style.FontSize(t.Type.Meta),
				style.TextColor(t.TextMuted),
			))
		}
	})
}

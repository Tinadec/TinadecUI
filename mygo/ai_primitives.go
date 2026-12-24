package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeBlock renders a Monochrome Zinc code container with title header and copy button.
func CodeBlock(c *ui.Context, title, code string, onCopy func()) ui.Element {
	t := CurrentTokens(c)
	copied := ui.NewSignal(false)
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Radius(RadiusCard),
		style.Background(t.Raised),
		style.BorderWidth(1), style.BorderColor(t.BorderCard),
		style.Overflow(style.Clip),
	)).Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(Space(2), Space(3)),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.Background(t.Panel),
		)).Children(func() {
			ui.Row().Style(style.Of(style.Align(style.Center), style.Gap(Space(1)+2))).Children(func() {
				ui.Icon(IconTerminal).Style(style.Of(style.Size(14), style.TextColor(t.TextSecondary)))
				ui.Text(title).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
				))
			})
			if onCopy != nil {
				IconButton(c, IconCopy, "Copy code", func() {
					copied.Set(true)
					onCopy()
				})
			}
		})
		Divider(c)
		ui.Box().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(Space(3)),
		)).Children(func() {
			ui.Text(code).Style(style.Of(
				style.FontSize(t.Type.Compact),
				style.LineHeight(1.5),
				style.TextColor(t.TextPrimary),
			))
		})
	})
}

// TraceStep describes one line inside a collapsible AI tool execution Trace.
type TraceStep struct {
	Text string
	Tone Tone
}

// Trace renders a collapsible AI tool/reasoning execution trace panel.
func Trace(c *ui.Context, open *ui.Signal[bool], title string, steps []TraceStep) ui.Element {
	t := CurrentTokens(c)
	return ui.Column().Style(style.Width(style.Fill)).Children(func() {
		co := ui.CollapsibleBase(open)
		co.Trigger.
			Label(title).
			Style(style.Of(
				style.Width(style.Fill),
				style.Padding(Space(2), Space(2)+2),
				style.Gap(Space(2)),
				style.Align(style.Center),
				style.Radius(RadiusControl),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(t.Hover)),
			)).
			Children(func() {
				ui.Icon(IconTerminal).Style(style.Of(
					style.Size(14),
					style.TextColor(t.TextSecondary),
					style.NoShrink(true),
				))
				ui.Text(title).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
					style.Grow(1),
				))
				ui.Icon(IconChevronDown).Style(style.Of(
					style.Size(13),
					style.TextColor(t.TextMuted),
					style.NoShrink(true),
				))
			})
		co.Panel(func(panel ui.Element) {
			panel.Style(style.Of(
				style.MarginLeft(Space(4)),
				style.Padding(Space(1), Space(3)),
				style.Gap(Space(1)+2),
				style.Direction(style.Vertical),
				style.BorderWidth(1), style.BorderColor(t.BorderMuted),
			))
			for _, step := range steps {
				fg, _, _ := t.ToneColors(step.Tone)
				if step.Tone == ToneNeutral {
					fg = t.TextSecondary
				}
				ui.Text(step.Text).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.LineHeight(1.45),
					style.TextColor(fg),
				))
			}
		})
	})
}

// BubbleAlign aligns a conversation Bubble horizontally.
type BubbleAlign int

const (
	BubbleStart BubbleAlign = iota
	BubbleEnd
)

// Bubble renders a conversation message bubble obeying TinadecUI visual rules:
// user (BubbleEnd) gets a soft monochrome wash without border; assistant (BubbleStart) stays flat.
func Bubble(c *ui.Context, align BubbleAlign, header, text, meta string) ui.Element {
	t := CurrentTokens(c)
	justify := style.Start
	colAlign := style.Start
	bubbleBG := style.Transparent
	padX := float32(0)
	padY := float32(2)
	if align == BubbleEnd {
		justify = style.End
		colAlign = style.End
		bubbleBG = t.Raised
		padX = Space(3) + 2
		padY = Space(2) + 2
	}

	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Justify(justify),
	)).Children(func() {
		ui.Column().Style(style.Of(
			style.MaxWidth(540),
			style.Align(colAlign),
			style.Gap(4),
		)).Children(func() {
			if header != "" {
				ui.Text(header).Style(style.Of(
					style.FontSize(t.Type.Meta),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextMuted),
				))
			}
			ui.Box().Style(style.Of(
				style.Padding(padY, padX),
				style.Radius(RadiusCard),
				style.Background(bubbleBG),
			)).Children(func() {
				ui.Text(text).Style(style.Of(
					style.FontSize(t.Type.Body),
					style.LineHeight(1.5),
					style.TextColor(t.TextPrimary),
				))
			})
			if meta != "" {
				ui.Text(meta).Style(style.Of(
					style.FontSize(t.Type.Meta),
					style.TextColor(t.TextMuted),
				))
			}
		})
	})
}

// Marker renders a centered hairline separator line for conversation feeds (e.g. date dividers).
func Marker(c *ui.Context, label string) ui.Element {
	t := CurrentTokens(c)
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(Space(2)+2),
	)).Children(func() {
		ui.Box().Style(style.Of(style.Grow(1), style.Height(1), style.Background(t.BorderCard)))
		ui.Text(label).Style(style.Of(
			style.FontSize(t.Type.Meta),
			style.TextColor(t.TextMuted),
			style.NoShrink(true),
		))
		ui.Box().Style(style.Of(style.Grow(1), style.Height(1), style.Background(t.BorderCard)))
	})
}

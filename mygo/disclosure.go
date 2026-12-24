package tinadecui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Accordion groups vertically stacked AccordionItem disclosures separated by hairlines.
func Accordion(c *ui.Context, fn func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.BorderWidth(1), style.BorderColor(t.BorderCard),
		style.Radius(RadiusCard),
		style.Background(t.Panel),
		style.Overflow(style.Clip),
	)).Children(fn)
}

// AccordionItem renders one expandable Monochrome Zinc disclosure section.
func AccordionItem(c *ui.Context, title string, open *ui.Signal[bool], content func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Column().Style(style.Width(style.Fill)).Children(func() {
		co := ui.CollapsibleBase(open)
		co.Trigger.
			Label(title).
			Style(style.Of(
				style.Width(style.Fill),
				style.MinHeight(t.ScaledHeight(HeightMD+4)),
				style.Padding(Space(2)+2, Space(3)+2),
				style.Align(style.Center),
				style.Justify(style.SpaceBetween),
				style.Gap(Space(2)),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(t.Hover)),
			)).
			Children(func() {
				ui.Text(title).Style(style.Of(
					style.FontSize(t.Type.Body),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
					style.Grow(1),
				))
				ui.Icon(IconChevronDown).Style(style.Of(
					style.Size(14),
					style.TextColor(t.TextMuted),
					style.NoShrink(true),
				))
			})
		co.Panel(func(panel ui.Element) {
			panel.Style(style.Of(
				style.Width(style.Fill),
				style.Padding(0, Space(3)+2, Space(3)+2, Space(3)+2),
				style.Direction(style.Vertical),
				style.Gap(Space(2)),
			))
			if content != nil {
				content()
			}
		})
		Divider(c)
	})
}

// Collapsible renders a standalone disclosure control with a trigger label and body.
func Collapsible(c *ui.Context, label string, open *ui.Signal[bool], content func()) ui.Element {
	t := CurrentTokens(c)
	return ui.Column().Style(style.Width(style.Fill)).Children(func() {
		co := ui.CollapsibleBase(open)
		co.Trigger.
			Label(label).
			Style(style.Of(
				style.MinHeight(t.ScaledHeight(HeightSM)),
				style.Padding(4, Space(2)+2),
				style.Gap(Space(1)+2),
				style.Align(style.Center),
				style.Radius(RadiusControl),
				style.Cursor(style.CursorPointer),
				style.Background(t.Raised),
				style.Hover(style.Background(t.Hover)),
			)).
			Children(func() {
				ui.Icon(IconChevronDown).Style(style.Of(
					style.Size(13),
					style.TextColor(t.TextSecondary),
				))
				ui.Text(label).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.FontWeight(style.Medium),
					style.TextColor(t.TextPrimary),
				))
			})
		co.Panel(func(panel ui.Element) {
			panel.Style(style.Of(
				style.MarginTop(Space(2)),
				style.Padding(Space(3)),
				style.Radius(RadiusControlMD),
				style.Background(t.Raised),
				style.BorderWidth(1), style.BorderColor(t.BorderCard),
				style.Direction(style.Vertical),
				style.Gap(Space(1)+2),
			))
			if content != nil {
				content()
			}
		})
	})
}

// StepperStep describes one stage in Stepper.
type StepperStep struct {
	Title       string
	Description string
}

// Stepper renders a horizontal multi-step progress indicator (0-indexed active step).
func Stepper(c *ui.Context, active int, steps []StepperStep) ui.Element {
	t := CurrentTokens(c)
	dotSz := t.ScaledHeight(28)
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Start),
		style.Gap(Space(2)),
	)).Children(func() {
		for i, step := range steps {
			isDone := i < active
			isActive := i == active
			bg := t.Raised
			fg := t.TextMuted
			borderCol := t.BorderDefault
			if isDone || isActive {
				bg = t.Accent
				fg = t.AccentText
				borderCol = t.Accent
			}
			ui.Column().Style(style.Of(
				style.Grow(1),
				style.Align(style.Center),
				style.Gap(Space(1)+2),
			)).Children(func() {
				ui.Row().Style(style.Of(
					style.Width(style.Fill),
					style.Align(style.Center),
					style.Gap(Space(2)),
				)).Children(func() {
					ui.Box().Style(style.Of(
						style.Size(dotSz),
						style.Radius(RadiusPill),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Background(bg),
						style.BorderWidth(1), style.BorderColor(borderCol),
						style.NoShrink(true),
					)).Children(func() {
						if isDone {
							ui.Icon(IconCheck).Style(style.Of(style.Size(13), style.TextColor(fg)))
						} else {
							ui.Text(itoa(i+1)).Style(style.Of(
								style.FontSize(t.Type.Compact),
								style.FontWeight(style.Semibold),
								style.TextColor(fg),
							))
						}
					})
					if i < len(steps)-1 {
						lineColor := t.BorderMuted
						if isDone {
							lineColor = t.Accent
						}
						ui.Box().Style(style.Of(
							style.Grow(1),
							style.Height(2),
							style.Radius(RadiusPill),
							style.Background(lineColor),
						))
					}
				})
				ui.Text(step.Title).Style(style.Of(
					style.FontSize(t.Type.Compact),
					style.FontWeight(style.Medium),
					style.TextColor(func() style.Color {
						if isActive || isDone {
							return t.TextPrimary
						}
						return t.TextMuted
					}()),
				))
				if step.Description != "" {
					ui.Text(step.Description).Style(style.Of(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextMuted),
					))
				}
			})
		}
	})
}

package tinadecui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checkbox renders an accessible Monochrome Zinc checkbox bound to checked.
func Checkbox(c *ui.Context, checked *ui.Signal[bool], label string) ui.Element {
	t := CurrentTokens(c)
	boxSize := t.ScaledHeight(16)
	cb := ui.CheckboxBase(checked).Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(2)),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
	))
	if label != "" {
		cb.Label(label)
	}
	return cb.Children(func() {
		ui.Box().Style(style.Of(
			style.Size(boxSize),
			style.Radius(4),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.NoShrink(true),
			style.Background(func() style.Color {
				if checked != nil && checked.Get() {
					return t.Accent
				}
				return t.ControlSurface()
			}),
			style.BorderWidth(1), style.BorderColor(func() style.Color {
				if checked != nil && checked.Get() {
					return t.Accent
				}
				return t.BorderDefault
			}),
			ui.Animate(&motionMicroInteractive),
		)).Children(func() {
			ui.Show(func() bool { return checked != nil && checked.Get() }, func() {
				ui.Icon(IconCheck).Style(style.Of(
					style.Size(t.ScaledHeight(11)),
					style.TextColor(t.AccentText),
				))
			})
		})
		if label != "" {
			ui.Text(label).Style(style.Of(
				style.FontSize(t.Type.Body),
				style.TextColor(t.TextPrimary),
				style.MaxLines(1),
			))
		}
	})
}

// Switch renders an accessible Monochrome Zinc toggle switch bound to on.
func Switch(c *ui.Context, on *ui.Signal[bool], label string) ui.Element {
	t := CurrentTokens(c)
	trackW := t.ScaledHeight(34)
	trackH := t.ScaledHeight(18)
	knobSz := trackH - 4

	sw := ui.SwitchBase(on).Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(2)),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
	))
	if label != "" {
		sw.Label(label)
	}
	return sw.Children(func() {
		ui.Box().Style(style.Of(
			style.Width(trackW),
			style.Height(trackH),
			style.Radius(RadiusPill),
			style.Padding(2),
			style.Align(style.Center),
			style.Justify(func() style.Alignment {
				if on != nil && on.Get() {
					return style.End
				}
				return style.Start
			}),
			style.Background(func() style.Color {
				if on != nil && on.Get() {
					return t.Accent
				}
				return t.BorderDefault
			}),
			ui.Animate(&motionMicroInteractive),
		)).Children(func() {
			ui.Box().Style(style.Of(
				style.Size(knobSz),
				style.Radius(RadiusPill),
				style.Background(func() style.Color {
					if on != nil && on.Get() {
						return t.AccentText
					}
					return t.Canvas
				}),
				style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.2)}),
			))
		})
		if label != "" {
			ui.Text(label).Style(style.Of(
				style.FontSize(t.Type.Body),
				style.TextColor(t.TextPrimary),
				style.MaxLines(1),
			))
		}
	})
}

// RadioGroup wraps radio options with semantic grouping and comfortable spacing.
func RadioGroup(c *ui.Context, fn func()) ui.Element {
	_ = c
	return ui.RadioGroup(fn).Style(style.Of(
		style.Direction(style.Vertical),
		style.Gap(Space(2)),
	))
}

// Radio renders a single accessible Monochrome Zinc radio option.
func Radio[T comparable](c *ui.Context, selected *ui.Signal[T], value T, label string) ui.Element {
	t := CurrentTokens(c)
	outerSz := t.ScaledHeight(16)
	innerSz := max(float32(6), t.ScaledHeight(7))

	rb := ui.RadioBase(selected, value).Style(style.Of(
		style.Align(style.Center),
		style.Gap(Space(2)),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
	))
	if label != "" {
		rb.Label(label)
	}
	return rb.Children(func() {
		ui.Box().Style(style.Of(
			style.Size(outerSz),
			style.Radius(RadiusPill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.NoShrink(true),
			style.Background(t.ControlSurface()),
			style.BorderWidth(1), style.BorderColor(func() style.Color {
				if selected != nil && selected.Get() == value {
					return t.Accent
				}
				return t.BorderDefault
			}),
			ui.Animate(&motionMicroInteractive),
		)).Children(func() {
			ui.Show(func() bool { return selected != nil && selected.Get() == value }, func() {
				ui.Box().Style(style.Of(
					style.Size(innerSz),
					style.Radius(RadiusPill),
					style.Background(t.Accent),
				))
			})
		})
		if label != "" {
			ui.Text(label).Style(style.Of(
				style.FontSize(t.Type.Body),
				style.TextColor(t.TextPrimary),
				style.MaxLines(1),
			))
		}
	})
}

// Slider renders an accessible Monochrome Zinc horizontal slider bound to value.
func Slider(c *ui.Context, value *ui.Signal[float64], lo, hi float64, options ...ui.SliderOptions) ui.Element {
	t := CurrentTokens(c)
	trackH := float32(6)
	thumbSz := t.ScaledHeight(16)

	fraction := func() float32 {
		if value == nil || hi <= lo {
			return 0
		}
		f := (value.Get() - lo) / (hi - lo)
		if f < 0 {
			return 0
		}
		if f > 1 {
			return 1
		}
		return float32(f)
	}

	sl := ui.SliderBase(value, lo, hi, options...).Style(style.Of(
		style.Width(style.Fill),
		style.Height(max(thumbSz, t.ScaledHeight(20))),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
	))

	return sl.Children(func() {
		ui.Box().IgnoreInput(true).Style(style.Of(
			style.Width(style.Fill),
			style.Height(trackH),
			style.Radius(RadiusPill),
			style.Background(t.Raised),
			style.BorderWidth(1), style.BorderColor(t.BorderCard),
			style.Position(style.Relative),
		)).Children(func() {
			ui.Box().IgnoreInput(true).Style(style.Of(
				style.Position(style.Absolute),
				style.Left(0),
				style.Top(0),
				style.Bottom(0),
				style.Width(func() style.Length { return style.Percent(fraction() * 100) }),
				style.Radius(RadiusPill),
				style.Background(t.Accent),
			))
			ui.Box().IgnoreInput(true).Style(style.Of(
				style.Position(style.Absolute),
				style.Top((trackH-thumbSz)/2),
				style.Left(func() style.Length { return style.Percent(fraction() * 100) }),
				style.MarginLeft(-thumbSz/2),
				style.Size(thumbSz),
				style.Radius(RadiusPill),
				style.Background(t.Canvas),
				style.BorderWidth(1.5), style.BorderColor(t.Accent),
				style.Shadow(style.BoxShadow{Y: 1, Blur: 3, Color: style.RGBA(0, 0, 0, 0.18)}),
			))
		})
	})
}

// Progress renders a rounded Monochrome Zinc progress bar (0..1; negative = indeterminate).
func Progress(c *ui.Context, value float64) ui.Element {
	t := CurrentTokens(c)
	return ui.ProgressBar(value).Style(style.Of(
		style.Width(style.Fill),
		style.Height(6),
		style.Radius(RadiusPill),
		style.Background(t.Raised),
		style.TextColor(t.Accent),
	))
}

// NumberField renders a compact decrement / value / increment stepper control.
func NumberField(c *ui.Context, value *ui.Signal[float64], lo, hi, step float64) ui.Element {
	t := CurrentTokens(c)
	if step <= 0 {
		step = 1
	}
	h := t.ScaledHeight(HeightMD)
	adjust := func(delta float64) {
		if value == nil {
			return
		}
		next := value.Peek() + delta
		if next < lo {
			next = lo
		}
		if next > hi {
			next = hi
		}
		value.Set(math.Round(next*1e6) / 1e6)
	}

	stepBtn := func(icon *ui.SVG, label string, delta float64) ui.Element {
		return ui.Box().
			Label(label).
			Focusable().
			Role(ui.RoleButton).
			OnClick(func() { adjust(delta) }).
			Style(style.Of(
				style.Size(h),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
				style.TextColor(t.TextSecondary),
				ui.Animate(&motionMicroInteractive),
				style.Hover(style.Background(t.Hover), style.TextColor(t.TextPrimary)),
				style.Pressed(style.Background(t.Selected)),
			)).
			Children(func() {
				ui.Icon(icon).Style(style.Size(t.ScaledHeight(14)))
			})
	}

	return ui.Row().Style(style.Of(
		style.MinHeight(h),
		style.Width(style.Fill),
		style.Radius(RadiusControl),
		style.Background(t.ControlSurface()),
		style.BorderWidth(1), style.BorderColor(t.BorderDefault),
		style.Align(style.Center),
		style.Overflow(style.Clip),
	)).Children(func() {
		stepBtn(IconMinus, "Decrease", -step)
		ui.Box().Style(style.Of(style.Width(1), style.Height(style.Fill), style.Background(t.BorderMuted)))
		ui.Box().Style(style.Of(
			style.Grow(1),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(0, Space(2)),
		)).Children(func() {
			ui.Text(func() string {
				if value == nil {
					return "0"
				}
				v := value.Get()
				if math.Trunc(v) == v {
					return fmt.Sprintf("%.0f", v)
				}
				return fmt.Sprintf("%.2f", v)
			}).Style(style.Of(
				style.FontSize(t.Type.Body),
				style.FontWeight(style.Medium),
				style.TextColor(t.TextPrimary),
				style.MaxLines(1),
			))
		})
		ui.Box().Style(style.Of(style.Width(1), style.Height(style.Fill), style.Background(t.BorderMuted)))
		stepBtn(IconPlus, "Increase", step)
	})
}

// Skeleton renders a subtle monochrome placeholder block with configurable dimensions.
func Skeleton(c *ui.Context, width, height, radius float32) ui.Element {
	t := CurrentTokens(c)
	if radius <= 0 {
		radius = RadiusControl
	}
	attrs := []style.Attr{
		style.Height(height),
		style.Radius(radius),
		style.Background(t.Hover),
	}
	if width > 0 {
		attrs = append(attrs, style.Width(width))
	} else {
		attrs = append(attrs, style.Width(style.Fill))
	}
	return ui.Box().Style(attrs...)
}

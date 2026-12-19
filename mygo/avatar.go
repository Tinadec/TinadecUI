package tinadecui

import (
	"reflect"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hasImageSource reports whether src is non-nil (including guarding against typed-nil pointers).
func hasImageSource(src ui.ImageSource) bool {
	if src == nil {
		return false
	}
	switch v := src.(type) {
	case *ui.Bitmap:
		return v != nil
	case *ui.SVG:
		return v != nil
	default:
		rv := reflect.ValueOf(src)
		return rv.Kind() != reflect.Ptr || !rv.IsNil()
	}
}

// imageFromSource creates a *ui.ImageElement from a dynamic ui.ImageSource interface.
func imageFromSource(src ui.ImageSource) *ui.ImageElement {
	switch v := src.(type) {
	case *ui.Bitmap:
		return ui.Image(v)
	case *ui.SVG:
		return ui.Image(v)
	default:
		return ui.Image(func() ui.ImageSource { return src })
	}
}

// Initials extracts a concise 1-2 character monogram for an avatar circle.
// CJK names return the first rune; multi-word Latin names return two initials.
func Initials(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "?"
	}
	if at := strings.IndexByte(name, '@'); at > 0 {
		name = name[:at]
	}
	fields := strings.Fields(name)
	if len(fields) >= 2 && fields[0] != "" && fields[1] != "" {
		r0 := []rune(fields[0])
		r1 := []rune(fields[1])
		if r0[0] > 0x2E80 {
			return string(r0[:1])
		}
		return strings.ToUpper(string(r0[:1]) + string(r1[:1]))
	}
	r := []rune(name)
	if len(r) == 0 {
		return "?"
	}
	if r[0] > 0x2E80 {
		return string(r[:1])
	}
	if len(r) >= 2 {
		return strings.ToUpper(string(r[:2]))
	}
	return strings.ToUpper(string(r[:1]))
}

// AvatarProps configures AvatarWith.
type AvatarProps struct {
	Name    string
	Image   ui.ImageSource
	Size    float32
	Tone    Tone
	Solid   bool // true fills with Accent + AccentText
	Tooltip string
}

// Avatar renders a crisp circular monogram avatar in Tinadec monochrome zinc.
func Avatar(c *ui.Context, name string, size float32) ui.Element {
	return AvatarWith(c, AvatarProps{Name: name, Size: size})
}

// AvatarWith renders an avatar with optional bitmap image, customizable size, tone, and solid emphasis.
func AvatarWith(c *ui.Context, props AvatarProps) ui.Element {
	t := CurrentTokens(c)
	size := props.Size
	if size <= 0 {
		size = 32
	}

	fg, bg, _ := t.ToneColors(props.Tone)
	if props.Solid {
		bg = t.Accent
		fg = t.AccentText
	} else if props.Tone == ToneNeutral {
		bg = t.Raised
		fg = t.TextPrimary
	}

	el := ui.Box().
		Style(style.Of(
			style.Size(size),
			style.Radius(size/2),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.NoShrink(true),
			style.Overflow(style.Clip),
			style.Background(bg),
		)).
		Children(func() {
			if hasImageSource(props.Image) {
				imageFromSource(props.Image).
					Fit(ui.Cover).
					Style(style.Of(
						style.Width(style.Fill),
						style.Height(style.Fill),
						style.Radius(size/2),
					))
			} else {
				ui.Text(Initials(props.Name)).Style(style.Of(
					style.FontSize(max(9, size*0.38)),
					style.FontWeight(style.Semibold),
					style.TextColor(fg),
					style.SingleLine(true),
				))
			}
		})
	if props.Tooltip != "" {
		el.Tooltip(props.Tooltip).Label(props.Tooltip)
	} else if props.Name != "" {
		el.Label(props.Name)
	}
	return el
}

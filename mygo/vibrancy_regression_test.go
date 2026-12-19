package tinadecui_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tinadecui "github.com/Tinadec/TinadecUI/mygo"
)

// Regression test: WithScopedTokens used by Store cards/detail pages must never
// overwrite c.Root().Background with an opaque panel color when window vibrancy
// is enabled (previously c.SetTheme inside WithScopedTokens painted c.root.bg
// opaque white/dark and killed Acrylic/Mica backdrop on the Store page).
func TestWithScopedTokensPreservesVibrantRootBackground(t *testing.T) {
	for _, mode := range []tinadecui.Mode{tinadecui.ModeLight, tinadecui.ModeDark} {
		tt := ui.NewTester(func() {
			c := ui.Current()
			base := tinadecui.EmeraldTokensWithVibrancy(mode, true)
			tinadecui.ApplyTheme(c, base)
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24))).Children(func() {
				scoped := base.WithSeedAccent(style.Hex("#2563eb"))
				tinadecui.WithScopedTokens(c, scoped, func() {
					ui.Box().Style(style.Of(style.Width(style.Px(120)), style.Height(style.Px(40)), style.Background(tinadecui.CurrentTokens(c).Accent)))
				})
			})
		}, 320, 200)
		tt.SetVibrancy(true)
		tt.SetDark(mode == tinadecui.ModeDark)
		tt.Frame()

		// Sample outside the 120x40 inner card: the root canvas must remain fully transparent (A == 0).
		px := tt.Image().RGBAAt(280, 160)
		if px.A != 0 {
			t.Fatalf("mode=%s vibrant backdrop leaked opaque pixel %+v after WithScopedTokens, want A=0", mode, px)
		}
	}
}

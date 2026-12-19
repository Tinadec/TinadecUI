package tinadecui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func makeSolidImage(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func encodePNGBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestExtractBrandSeedPriorityAndFallbacks(t *testing.T) {
	emerald := style.Hex("#10b981")
	vividBlue := makeSolidImage(64, 36, color.RGBA{R: 37, G: 99, B: 235, A: 255})
	vividOrange := makeSolidImage(48, 48, color.RGBA{R: 234, G: 88, B: 12, A: 255})
	grayImg := makeSolidImage(64, 36, color.RGBA{R: 128, G: 128, B: 128, A: 255})

	// 1. Vivid Banner wins over vivid Icon (Poster-First).
	seed, ok := ExtractBrandSeed(vividBlue, vividOrange, emerald)
	if !ok || seed.B < 180 || seed.R > 80 {
		t.Fatalf("expected banner blue seed, got %+v ok=%v", seed, ok)
	}

	// 2. Grayscale Banner falls back to vivid Icon.
	seed, ok = ExtractBrandSeed(grayImg, vividOrange, emerald)
	if !ok || seed.R < 190 || seed.B > 60 {
		t.Fatalf("expected icon orange fallback seed, got %+v ok=%v", seed, ok)
	}

	// 3. Both grayscale falls back to global Emerald with ok=false.
	seed, ok = ExtractBrandSeed(grayImg, grayImg, emerald)
	if ok || seed != emerald {
		t.Fatalf("expected emerald fallback when both grayscale, got %+v ok=%v", seed, ok)
	}

	// 4. Bytes helper decodes PNGs cleanly.
	seed, ok = ExtractBrandSeedFromBytes(encodePNGBytes(t, vividBlue), encodePNGBytes(t, vividOrange), emerald)
	if !ok || seed.B < 180 {
		t.Fatalf("ExtractBrandSeedFromBytes failed: %+v ok=%v", seed, ok)
	}
}

func TestDeriveSeedAccentWCAGAndOpaqueSoft(t *testing.T) {
	seeds := []style.Color{
		style.Hex("#0ea5e9"), // sky blue
		style.Hex("#facc15"), // bright yellow (hardest for white text contrast!)
		style.Hex("#10b981"), // emerald
		style.Hex("#ec4899"), // rose pink
		style.Hex("#7c3aed"), // violet
		style.Hex("#1e1b4b"), // very dark indigo
		style.Hex("#ef4444"), // crimson red
	}

	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, seed := range seeds {
			acc := DeriveSeedAccent(seed, mode)
			if acc.Primary.A != 255 || acc.Hover.A != 255 || acc.Pressed.A != 255 || acc.Soft.A != 255 || acc.SoftText.A != 255 {
				t.Errorf("mode=%v seed=%+v produced non-opaque derived color: %+v", mode, seed, acc)
			}
			// Primary CTA text contrast must meet WCAG AA (>= 4.5:1)
			ctaRatio := ContrastRatio(acc.Primary, acc.Text)
			if ctaRatio < 4.5 {
				t.Errorf("mode=%v seed=%+v CTA contrast %.2f < 4.5 (primary=%+v text=%+v)", mode, seed, ctaRatio, acc.Primary, acc.Text)
			}
			// AccentSoftText on AccentSoft badge/pill must meet WCAG AA (>= 4.5:1)
			inkRatio := ContrastRatio(acc.SoftText, acc.Soft)
			if inkRatio < 4.5 {
				t.Errorf("mode=%v seed=%+v SoftText-on-Soft contrast %.2f < 4.5 (softText=%+v soft=%+v)", mode, seed, inkRatio, acc.SoftText, acc.Soft)
			}
		}
	}
}

func TestWithScopedTokensIsolationAndFramelessRealLogo(t *testing.T) {
	var outerAccentBefore, innerAccent, outerAccentAfter style.Color
	customSeed := style.Hex("#e11d48") // rose red distinct from Emerald

	// Transparent-corner icon (center vivid blue circle/square, corners fully alpha=0)
	logoImg := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 16; y < 48; y++ {
		for x := 16; x < 48; x++ {
			logoImg.SetRGBA(x, y, color.RGBA{R: 37, G: 99, B: 235, A: 255})
		}
	}
	logoBmp := ui.NewBitmap(logoImg)
	bannerBmp := makeTestBitmap(160, 90, color.RGBA{R: 225, G: 29, B: 72, A: 255})

	tt := ui.NewTester(func() {
		c := ui.Current()
		base := EmeraldTokensWithVibrancy(ModeLight, true)
		ApplyTheme(c, base)
		outerAccentBefore = CurrentTokens(c).Accent

		ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)), style.Background(base.Panel))).Children(func() {
			WithScopedTokens(c, base.WithSeedAccent(customSeed), func() {
				innerAccent = CurrentTokens(c).Accent
				SplitEditorialHero(c, SplitEditorialHeroProps{
					ID:             "scoped-app",
					AvailableWidth: 860,
					Badge:          "今日精选",
					Title:          "ScopedApp",
					Tagline:        "动态主题作用域隔离验证",
					IconImage:      logoBmp,
					BannerImage:    bannerBmp,
					AmbientColor:   customSeed,
					ActionLabel:    "获取",
				}).Key("scoped-hero")
			})
			outerAccentAfter = CurrentTokens(c).Accent
			// Global sibling button must still use Emerald!
			Button(c, "全局按钮", ButtonPrimary, nil).Key("global-btn")
		})
	}, 920, 480)
	tt.Frame()

	if outerAccentBefore != outerAccentAfter {
		t.Fatalf("WithScopedTokens leaked accent outside scope: before=%+v after=%+v", outerAccentBefore, outerAccentAfter)
	}
	if innerAccent == outerAccentBefore {
		t.Fatalf("WithScopedTokens did not apply dynamic seed accent inside scope: %+v", innerAccent)
	}
	if !tt.HasText("ScopedApp") || !tt.HasText("全局按钮") {
		t.Fatal("scoped hero or global sibling button failed to render")
	}
}

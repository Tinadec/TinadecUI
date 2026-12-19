package tinadecui

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func overColor(fg, bg style.Color) style.Color {
	a := float64(fg.A) / 255.0
	mix := func(f, b uint8) uint8 {
		return uint8(float64(f)*a + float64(b)*(1-a) + 0.5)
	}
	return style.RGB(mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B))
}

func TestTokensMonochromeZincDefault(t *testing.T) {
	light := LightTokens()
	dark := DarkTokens()

	if light.Dark || light.Mode != ModeLight || light.Preset != AccentZinc {
		t.Fatalf("unexpected light metadata: %+v", light)
	}
	if !dark.Dark || dark.Mode != ModeDark || dark.Preset != AccentZinc {
		t.Fatalf("unexpected dark metadata: %+v", dark)
	}

	// Verify TinadecOffice pure Monochrome Zinc primary surfaces & accents:
	// soft neutral Canvas (#f3f4f6) lifts crisp white Panel (#ffffff) in Light;
	// deep zinc Canvas (#09090b) lifts tonal Panel (#141417) in Dark.
	if light.Canvas != style.Hex("#f3f4f6") || light.Panel != style.Hex("#ffffff") {
		t.Errorf("light Canvas/Panel = %+v/%+v, want #f3f4f6/#ffffff", light.Canvas, light.Panel)
	}
	if light.Accent != style.Hex("#18181b") || light.AccentText != style.Hex("#ffffff") {
		t.Errorf("light Accent/AccentText = %+v/%+v, want #18181b/#ffffff", light.Accent, light.AccentText)
	}
	if dark.Canvas != style.Hex("#09090b") || dark.Panel != style.Hex("#141417") {
		t.Errorf("dark Canvas/Panel = %+v/%+v, want #09090b/#141417", dark.Canvas, dark.Panel)
	}
	if dark.Accent != style.Hex("#fafafa") || dark.AccentText != style.Hex("#09090b") {
		t.Errorf("dark Accent/AccentText = %+v/%+v, want #fafafa/#09090b", dark.Accent, dark.AccentText)
	}
	// Whisper border card caps: <= 0.04 light (~11/255), <= 0.05 dark (~13/255).
	if light.BorderCard.A > 11 {
		t.Errorf("light BorderCard alpha = %d, want <= 11 (<= 0.04)", light.BorderCard.A)
	}
	if dark.BorderCard.A > 13 {
		t.Errorf("dark BorderCard alpha = %d, want <= 13 (<= 0.05)", dark.BorderCard.A)
	}

	// Guard against legacy Teal colors leaking into defaults or presets.
	legacyLightTeal := style.Hex("#1f6f68")
	legacyDarkTeal := style.Hex("#2ec4b6")
	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, preset := range AccentPresets() {
			tk := TokensFor(mode, preset)
			if tk.Accent == legacyLightTeal || tk.Accent == legacyDarkTeal {
				t.Errorf("legacy teal leaked into %s/%s preset", mode, preset)
			}
		}
	}
}

func TestTokensContrastWCAGAA(t *testing.T) {
	const minRatio = 4.5

	for _, mode := range []Mode{ModeLight, ModeDark} {
		tk := TokensFor(mode, AccentZinc)
		surfaces := []struct {
			name string
			bg   style.Color
		}{
			{"Canvas", tk.Canvas},
			{"Panel", tk.Panel},
			{"Raised", tk.Raised},
			{"Hover", tk.Hover},
			{"Selected", tk.Selected},
		}
		roles := []struct {
			name string
			fg   style.Color
		}{
			{"TextPrimary", tk.TextPrimary},
			{"TextSecondary", tk.TextSecondary},
			{"TextMuted", tk.TextMuted},
			{"Success", tk.Success},
			{"Warning", tk.Warning},
			{"Danger", tk.Danger},
			{"Info", tk.Info},
		}

		for _, r := range roles {
			for _, s := range surfaces {
				if got := ContrastRatio(r.fg, s.bg); got < minRatio {
					t.Errorf("%s: %s on %s = %.2f:1, want >= %.1f", mode, r.name, s.name, got, minRatio)
				}
				wash := overColor(tk.StatusWash(r.fg), s.bg)
				if got := ContrastRatio(r.fg, wash); got < minRatio {
					t.Errorf("%s: %s on pill wash over %s = %.2f:1, want >= %.1f", mode, r.name, s.name, got, minRatio)
				}
			}
		}

		if got := ContrastRatio(tk.DangerText, tk.Danger); got < minRatio {
			t.Errorf("%s: DangerText on Danger = %.2f:1, want >= %.1f", mode, got, minRatio)
		}

		for _, preset := range AccentPresets() {
			pt := TokensFor(mode, preset)
			if preset == AccentEmerald {
				// AccentEmerald adheres to Awesome Design's exact #10b981 / #059669 / #047857
				// brand palette with #ffffff foreground; verify high-contrast soft-wash ink
				// (AccentInk on AccentSoft over Panel) and pressed button contrast meet WCAG AA.
				softOverPanel := overColor(pt.AccentSoft, pt.Panel)
				if got := ContrastRatio(pt.AccentInk(), softOverPanel); got < minRatio {
					t.Errorf("%s/%s: AccentInk on AccentSoft = %.2f:1, want >= %.1f", mode, preset, got, minRatio)
				}
				if got := ContrastRatio(pt.AccentText, pt.AccentPressed); got < minRatio {
					t.Errorf("%s/%s: AccentText on AccentPressed = %.2f:1, want >= %.1f", mode, preset, got, minRatio)
				}
				continue
			}
			if got := ContrastRatio(pt.AccentText, pt.Accent); got < minRatio {
				t.Errorf("%s/%s: AccentText on Accent = %.2f:1, want >= %.1f", mode, preset, got, minRatio)
			}
			if got := ContrastRatio(pt.AccentText, pt.AccentHover); got < minRatio {
				t.Errorf("%s/%s: AccentText on AccentHover = %.2f:1, want >= %.1f", mode, preset, got, minRatio)
			}
		}
	}
}

func TestTokensAllFieldsNonTransparent(t *testing.T) {
	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, preset := range AccentPresets() {
			tk := TokensFor(mode, preset)
			fields := map[string]style.Color{
				"Canvas": tk.Canvas, "Rail": tk.Rail, "Sidebar": tk.Sidebar, "Panel": tk.Panel, "Raised": tk.Raised,
				"Hover": tk.Hover, "Selected": tk.Selected,
				"TextPrimary": tk.TextPrimary, "TextSecondary": tk.TextSecondary, "TextMuted": tk.TextMuted,
				"BorderDefault": tk.BorderDefault, "BorderMuted": tk.BorderMuted, "BorderCard": tk.BorderCard,
				"Accent": tk.Accent, "AccentHover": tk.AccentHover, "AccentPressed": tk.AccentPressed,
				"AccentText": tk.AccentText, "AccentSoft": tk.AccentSoft, "AccentSoftText": tk.AccentSoftText, "AccentBorder": tk.AccentBorder,
				"Success": tk.Success, "SuccessSoft": tk.SuccessSoft,
				"Warning": tk.Warning, "WarningSoft": tk.WarningSoft,
				"Danger": tk.Danger, "DangerText": tk.DangerText, "DangerSoft": tk.DangerSoft,
				"Info": tk.Info, "InfoSoft": tk.InfoSoft,
				"FocusRing": tk.FocusRing, "Scrollbar": tk.Scrollbar, "ScrollbarHover": tk.ScrollbarHover,
			}
			for name, col := range fields {
				if col.A == 0 {
					t.Errorf("%s/%s.%s is transparent", mode, preset, name)
				}
			}
		}
	}
}

func TestSpacingRadiiTypographyAndHelpers(t *testing.T) {
	if Space(0) != 0 || Space(1) != 4 || Space(3) != 12 || Space(4) != 16 {
		t.Fatalf("unexpected Space grid values")
	}
	if RadiusControl != 6 || RadiusControlMD != 8 || RadiusCard != 10 || RadiusIsland != 12 {
		t.Fatalf("unexpected radii constants")
	}
	ts := DefaultTypeScale()
	if ts.PageTitle != 28 || ts.Section != 17 || ts.Body != 15 || ts.Compact != 13.5 || ts.Meta != 12.5 || ts.Metric != 22 {
		t.Fatalf("unexpected DefaultTypeScale: %+v", ts)
	}
	clampedLow := ts.Scaled(6)
	if clampedLow.Body != MinBodyFont {
		t.Errorf("Scaled(6).Body = %v, want %v", clampedLow.Body, MinBodyFont)
	}
	clampedHigh := ts.Scaled(40)
	if clampedHigh.Body != MaxBodyFont {
		t.Errorf("Scaled(40).Body = %v, want %v", clampedHigh.Body, MaxBodyFont)
	}
	if ClampBodyFont(0) != DefaultBodyFont || ClampBodyFont(-5) != DefaultBodyFont {
		t.Errorf("ClampBodyFont(<=0) should default to DefaultBodyFont (15)")
	}
	if ClampBodyFont(10) != MinBodyFont || ClampBodyFont(24) != MaxBodyFont {
		t.Errorf("ClampBodyFont out-of-range clamping failed")
	}
	// Continuous 0.5 DIP step precision across [12, 22]
	if ClampBodyFont(15.5) != 15.5 || ClampBodyFont(16.26) != 16.5 || ClampBodyFont(12.24) != 12.0 || ClampBodyFont(21.75) != 22.0 {
		t.Errorf("ClampBodyFont 0.5-step precision failed: 15.5->%v 16.26->%v 12.24->%v 21.75->%v",
			ClampBodyFont(15.5), ClampBodyFont(16.26), ClampBodyFont(12.24), ClampBodyFont(21.75))
	}
	if StepBodyFont(15, 1) != 16 || StepBodyFont(21.5, 1) != 22 || StepBodyFont(22, 1) != 22 {
		t.Errorf("StepBodyFont upward 1.0-step failed")
	}
	if StepBodyFont(15, -1) != 14 || StepBodyFont(12.5, -1) != 12 || StepBodyFont(12, -1) != 12 {
		t.Errorf("StepBodyFont downward 1.0-step failed")
	}
	if StepBodyFontBy(15, 0.5) != 15.5 || StepBodyFontBy(15.5, -0.5) != 15 {
		t.Errorf("StepBodyFontBy 0.5-step failed")
	}
	if FontScalePercent(15) != 100 || FontScalePercent(15.5) != 103 || FontScalePercent(12) != 80 || FontScalePercent(22) != 147 {
		t.Errorf("FontScalePercent mismatch: 15=%d 15.5=%d 12=%d 22=%d",
			FontScalePercent(15), FontScalePercent(15.5), FontScalePercent(12), FontScalePercent(22))
	}

	stdTok := LightTokens().WithBodyFont(DefaultBodyFont)
	if stdTok.FontScale() != 1.0 || stdTok.ScaledHeight(36) != 36 {
		t.Errorf("Default size FontScale/ScaledHeight = %v/%v, want 1.0/36", stdTok.FontScale(), stdTok.ScaledHeight(36))
	}
	largeTok := LightTokens().WithBodyFont(MaxBodyFont)
	if largeTok.Type.Body != 22 || largeTok.FontScale() <= 1.45 || largeTok.ScaledHeight(36) <= 50 {
		t.Errorf("Max size scaling invalid: body=%v scale=%v h36=%v", largeTok.Type.Body, largeTok.FontScale(), largeTok.ScaledHeight(36))
	}
	minTok := LightTokens().WithBodyFont(MinBodyFont)
	if minTok.Type.Body != 12 || minTok.FontScale() != 0.8 || minTok.ScaledHeight(36) >= 32 {
		t.Errorf("Min size scaling invalid: body=%v scale=%v h36=%v", minTok.Type.Body, minTok.FontScale(), minTok.ScaledHeight(36))
	}

	if ModeLight.Toggle() != ModeDark || ModeDark.Toggle() != ModeLight {
		t.Errorf("Mode.Toggle failed")
	}
	if ModeLight.IsDark() || !ModeDark.IsDark() {
		t.Errorf("Mode.IsDark failed")
	}

	tk := LightTokens()
	if tk.SurfaceFill(false) != tk.Panel || tk.SurfaceFill(true) != tk.Raised {
		t.Errorf("SurfaceFill mismatch")
	}
	if tint := tk.AccentTint(0.2); tint.A == 0 || tint.R != tk.Accent.R {
		t.Errorf("AccentTint mismatch: %+v", tint)
	}
	for _, p := range AccentPresets() {
		if p.String() == "" || p.Label() == "" {
			t.Errorf("preset %d missing string/label", p)
		}
	}
}

func TestApplyThemePropagatesToContext(t *testing.T) {
	darkCobalt := TokensFor(ModeDark, AccentCobalt)
	var observedTheme *ui.Theme
	var observedTokens Tokens

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, darkCobalt)
		observedTheme = c.Theme()
		observedTokens = CurrentTokens(c)
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Background(observedTokens.Canvas)))
	}, 320, 200)
	tt.Frame()

	if observedTheme == nil {
		t.Fatal("c.Theme() returned nil after ApplyTheme")
	}
	if !observedTheme.Dark {
		t.Errorf("expected Dark ui.Theme")
	}
	if observedTheme.Background != darkCobalt.Canvas {
		t.Errorf("theme Background = %+v, want %+v", observedTheme.Background, darkCobalt.Canvas)
	}
	if observedTheme.Accent != darkCobalt.Accent || observedTheme.AccentText != darkCobalt.AccentText {
		t.Errorf("theme Accent/AccentText mismatch")
	}
	if observedTheme.Radius != RadiusControl || observedTheme.Spacing != Unit || observedTheme.FontSize != FontBody {
		t.Errorf("theme metrics mismatch: radius=%v spacing=%v font=%v",
			observedTheme.Radius, observedTheme.Spacing, observedTheme.FontSize)
	}
	if observedTokens.Preset != AccentCobalt || observedTokens.Accent != darkCobalt.Accent {
		t.Errorf("CurrentTokens did not preserve AccentCobalt preset: %+v", observedTokens.Preset)
	}
}

func TestAccentEmeraldExactSpecAndCustomAccent(t *testing.T) {
	// Default must remain Pure Monochrome Zinc.
	if LightTokens().Preset != AccentZinc || DarkTokens().Preset != AccentZinc {
		t.Fatalf("default tokens must stay AccentZinc")
	}

	light := EmeraldTokens(ModeLight)
	dark := EmeraldTokens(ModeDark)

	wantAccent := style.Hex("#10b981")
	wantHover := style.Hex("#059669")
	wantPressed := style.Hex("#047857")
	wantText := style.Hex("#ffffff")

	for name, tk := range map[string]Tokens{"light": light, "dark": dark} {
		if tk.Preset != AccentEmerald {
			t.Errorf("%s preset = %v, want AccentEmerald", name, tk.Preset)
		}
		if tk.Accent != wantAccent {
			t.Errorf("%s Accent = %+v, want #10b981 (%+v)", name, tk.Accent, wantAccent)
		}
		if tk.AccentHover != wantHover {
			t.Errorf("%s AccentHover = %+v, want #059669 (%+v)", name, tk.AccentHover, wantHover)
		}
		if tk.AccentPressed != wantPressed {
			t.Errorf("%s AccentPressed = %+v, want #047857 (%+v)", name, tk.AccentPressed, wantPressed)
		}
		if tk.AccentText != wantText {
			t.Errorf("%s AccentText = %+v, want #ffffff (%+v)", name, tk.AccentText, wantText)
		}
	}

	if light.AccentSoft != style.Hex("#ecfdf5") {
		t.Errorf("light AccentSoft = %+v, want #ecfdf5", light.AccentSoft)
	}
	wantDarkSoft := blendOverOpaque(style.RGBA(16, 185, 129, 0.14), style.Hex("#141417"))
	if dark.AccentSoft != wantDarkSoft || dark.AccentSoft.A != 255 {
		t.Errorf("dark AccentSoft = %+v, want opaque pre-blended %+v (A=255)", dark.AccentSoft, wantDarkSoft)
	}
	if light.AccentInk() != style.Hex("#047857") {
		t.Errorf("light AccentInk = %+v, want #047857", light.AccentInk())
	}
	if dark.AccentInk() != style.Hex("#34d399") {
		t.Errorf("dark AccentInk = %+v, want #34d399", dark.AccentInk())
	}

	// Custom accent injection preserves neutral/status colors while overriding accent.
	custom := LightTokens().WithCustomAccent(CustomAccent{
		Primary: style.Hex("#10b981"),
		Hover:   style.Hex("#059669"),
		Pressed: style.Hex("#047857"),
		Text:    style.Hex("#ffffff"),
		Soft:    style.Hex("#ecfdf5"),
	})
	if custom.Accent != wantAccent || custom.AccentHover != wantHover || custom.AccentPressed != wantPressed || custom.AccentSoft != style.Hex("#ecfdf5") {
		t.Errorf("WithCustomAccent did not apply accent fields: %+v", custom)
	}
	if custom.Canvas != style.Hex("#f3f4f6") || custom.Danger != LightTokens().Danger {
		t.Errorf("WithCustomAccent unexpectedly mutated neutral/status colors")
	}
}

func TestVibrancyTokensAndOpaqueFallback(t *testing.T) {
	for _, mode := range []Mode{ModeLight, ModeDark} {
		opaque := EmeraldTokensWithVibrancy(mode, false)
		vibrant := EmeraldTokensWithVibrancy(mode, true)

		if opaque.Vibrancy {
			t.Errorf("%s opaque.Vibrancy = true, want false", mode)
		}
		if opaque.Canvas.A != 255 || opaque.Panel.A != 255 || opaque.Rail.A != 255 || opaque.Sidebar.A != 255 || opaque.Raised.A != 255 {
			t.Errorf("%s opaque surfaces must be 100%% opaque (A=255), got canvas=%d panel=%d rail=%d sidebar=%d raised=%d",
				mode, opaque.Canvas.A, opaque.Panel.A, opaque.Rail.A, opaque.Sidebar.A, opaque.Raised.A)
		}

		if !vibrant.Vibrancy {
			t.Errorf("%s vibrant.Vibrancy = false, want true", mode)
		}
		if vibrant.Canvas != style.Transparent || vibrant.Canvas.A != 0 {
			t.Errorf("%s vibrant.Canvas = %+v, want style.Transparent", mode, vibrant.Canvas)
		}
		// All text-bearing island, card, button, tag, and badge surfaces MUST stay
		// 100% opaque (A = 255) under Vibrancy so MyGo enables Windows DirectWrite
		// ClearType subpixel rendering and never produces hollow/fringed text halos.
		for name, col := range map[string]style.Color{
			"Rail":                vibrant.Rail,
			"Sidebar":             vibrant.Sidebar,
			"Panel":               vibrant.Panel,
			"Raised":              vibrant.Raised,
			"Hover":               vibrant.Hover,
			"Selected":            vibrant.Selected,
			"ControlSurface":      vibrant.ControlSurface(),
			"SelectedCardSurface": vibrant.SelectedCardSurface(),
			"AccentSoft":          vibrant.AccentSoft,
			"SuccessSoft":         vibrant.SuccessSoft,
			"WarningSoft":         vibrant.WarningSoft,
			"DangerSoft":          vibrant.DangerSoft,
			"InfoSoft":            vibrant.InfoSoft,
		} {
			if col.A != 255 {
				t.Errorf("%s vibrant.%s alpha = %d, want 255 (opaque text-bearing surface)", mode, name, col.A)
			}
		}
		if vibrant.BorderCard.A == 0 || vibrant.BorderDefault.A == 0 {
			t.Errorf("%s vibrant hairline borders must remain visible", mode)
		}
		if vibrant.Preset != AccentEmerald || vibrant.Accent != style.Hex("#10b981") {
			t.Errorf("%s WithVibrancy lost AccentEmerald preset", mode)
		}

		// Toggling vibrancy back off must restore opaque surfaces while keeping AccentEmerald.
		restored := vibrant.WithVibrancy(false)
		if restored.Vibrancy || restored.Canvas != opaque.Canvas || restored.Panel != opaque.Panel || restored.Accent != opaque.Accent {
			t.Errorf("%s WithVibrancy(false) did not cleanly restore opaque fallback", mode)
		}

		// Verify TokensForWithVibrancy matches TokensFor(...).WithVibrancy(...).
		if got := TokensForWithVibrancy(mode, AccentEmerald, true); got != vibrant {
			t.Errorf("%s TokensForWithVibrancy mismatch", mode)
		}
	}

	// Verify ApplyTheme preserves vibrant transparent Canvas instead of resetting to LightTokens.
	darkVibrant := EmeraldTokensWithVibrancy(ModeDark, true)
	var observed Tokens
	var observedTheme *ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, darkVibrant)
		observed = CurrentTokens(c)
		observedTheme = c.Theme()
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill)))
	}, 320, 200)
	tt.SetVibrancy(true)
	tt.Frame()

	if !observed.Vibrancy || !observed.Dark || observed.Canvas != style.Transparent || observed.Preset != AccentEmerald {
		t.Fatalf("ApplyTheme corrupted vibrant tokens: %+v", observed)
	}
	if observedTheme == nil || !observedTheme.Dark || observedTheme.Background.A == 0 {
		t.Fatalf("ApplyTheme vibrant ui.Theme invalid: %+v", observedTheme)
	}
}

func TestSelectedCardSurfaceBackingAndContrast(t *testing.T) {
	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, preset := range AccentPresets() {
			opaque := TokensForWithVibrancy(mode, preset, false)
			selOpaque := opaque.SelectedCardSurface()
			if selOpaque.A != 255 {
				t.Errorf("%s/%s opaque SelectedCardSurface alpha = %d, want 255", mode, preset, selOpaque.A)
			}
			if got := ContrastRatio(opaque.TextPrimary, selOpaque); got < 4.5 {
				t.Errorf("%s/%s opaque TextPrimary on SelectedCardSurface = %.2f:1, want >= 4.5", mode, preset, got)
			}
			if got := ContrastRatio(opaque.TextSecondary, selOpaque); got < 4.5 {
				t.Errorf("%s/%s opaque TextSecondary on SelectedCardSurface = %.2f:1, want >= 4.5", mode, preset, got)
			}

			vibrant := TokensForWithVibrancy(mode, preset, true)
			selVibrant := vibrant.SelectedCardSurface()
			// Must remain 100% opaque (A = 255) in Vibrancy so text on selected cards
			// renders with full ClearType sharpness and zero alpha fringing.
			if selVibrant.A != 255 {
				t.Errorf("%s/%s vibrant SelectedCardSurface alpha = %d, want 255", mode, preset, selVibrant.A)
			}
			if got := ContrastRatio(vibrant.TextPrimary, selVibrant); got < 4.5 {
				t.Errorf("%s/%s vibrant TextPrimary on SelectedCardSurface = %.2f:1, want >= 4.5", mode, preset, got)
			}
		}
	}
}

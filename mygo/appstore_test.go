package tinadecui

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestContinuousFontRangeRendersWithoutClipping(t *testing.T) {
	sizes := []float32{12, 13.5, 15, 17.5, 20, 22}
	prevBtnH := float32(0)
	prevHeaderH := float32(0)
	prevTabH := float32(0)
	prevNavH := float32(0)
	prevPillH := float32(0)

	for _, sz := range sizes {
		var headerEl, btnEl, tabEl, navEl, pillEl, badgeEl ui.Element
		sel := 0
		query := ""

		tt := ui.NewTester(func() {
			c := ui.Current()
			tok := EmeraldTokens(ModeLight).WithBodyFont(sz)
			ApplyTheme(c, tok)

			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
				headerEl = HeaderBar(c, HeaderBarProps{
					Title:    "探索应用",
					Subtitle: "精选实用桌面效率工具",
					Trailing: func() {
						SearchInput(c, SearchInputProps{Query: &query, Placeholder: "搜索应用", Width: 220})
					},
				})

				ui.Row().Style(style.Of(style.Gap(Space(3)), style.Align(style.Center))).Children(func() {
					btnEl = Button(c, "立即获取", ButtonPrimary, func() {})
					tabEl = SegmentedTabs(c, &sel, "浅色", "深色")
					pillEl = TagPill(c, "课表看板", true, func() {})
					badgeEl = Badge(c, "已安装", ToneSuccess)
				})

				navEl = NavRow(c, SubSidebarItem{ID: "explore", Label: "探索发现", Icon: IconCompass, Count: 12}, true, func() {})
			})
		}, 1080, 680)

		tt.Frame()
		headerRect := headerEl.Bounds()
		btnRect := btnEl.Bounds()
		tabRect := tabEl.Bounds()
		pillRect := pillEl.Bounds()
		badgeRect := badgeEl.Bounds()
		navRect := navEl.Bounds()

		// Every control must fit its continuous font size comfortably across 12..22 DIP.
		if btnRect.H < sz+8 {
			t.Errorf("size %.1f: Button height %.1f too small for body font %.1f", sz, btnRect.H, sz)
		}
		if headerRect.H < sz*2+6 {
			t.Errorf("size %.1f: HeaderBar height %.1f too small for title+subtitle", sz, headerRect.H)
		}
		if tabRect.H < sz+6 {
			t.Errorf("size %.1f: SegmentedTabs height %.1f too small", sz, tabRect.H)
		}
		if navRect.H < sz+8 {
			t.Errorf("size %.1f: NavRow height %.1f too small", sz, navRect.H)
		}
		if pillRect.H < sz+5 {
			t.Errorf("size %.1f: TagPill height %.1f too small", sz, pillRect.H)
		}
		if badgeRect.H < sz*0.78+5 {
			t.Errorf("size %.1f: Badge height %.1f too small", sz, badgeRect.H)
		}

		// Controls must grow monotonically as body font increases 12 -> 22.
		if prevBtnH > 0 {
			if btnRect.H <= prevBtnH {
				t.Errorf("size %.1f: Button height %.1f did not grow over previous %.1f", sz, btnRect.H, prevBtnH)
			}
			if headerRect.H <= prevHeaderH {
				t.Errorf("size %.1f: HeaderBar height %.1f did not grow over previous %.1f", sz, headerRect.H, prevHeaderH)
			}
			if tabRect.H <= prevTabH {
				t.Errorf("size %.1f: SegmentedTabs height %.1f did not grow over previous %.1f", sz, tabRect.H, prevTabH)
			}
			if navRect.H <= prevNavH {
				t.Errorf("size %.1f: NavRow height %.1f did not grow over previous %.1f", sz, navRect.H, prevNavH)
			}
			if pillRect.H <= prevPillH {
				t.Errorf("size %.1f: TagPill height %.1f did not grow over previous %.1f", sz, pillRect.H, prevPillH)
			}
		}
		prevBtnH = btnRect.H
		prevHeaderH = headerRect.H
		prevTabH = tabRect.H
		prevNavH = navRect.H
		prevPillH = pillRect.H
	}
}

func TestHeroBannerCarouselSwitchAndActions(t *testing.T) {
	heroIdx := ui.NewSignal(0)
	openedID := ""
	actionID := ""
	bannerA := makeTestBitmap(160, 90, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	iconA := makeTestBitmap(64, 64, color.RGBA{R: 37, G: 99, B: 235, A: 255})

	items := []HeroBannerItem{
		{
			ID:          "classisland",
			Badge:       "今日精选",
			Title:       "ClassIsland",
			Tagline:     "灵动课表看板与智能提醒",
			Tags:        []string{"课表", "桌面组件", "开源"},
			IconImage:   iconA,
			BannerImage: bannerA,
			ActionLabel: "获取",
			OnOpen:      func() { openedID = "classisland" },
			OnAction:    func() { actionID = "classisland" },
		},
		{
			ID:           "inkcanvas",
			Badge:        "编辑推荐",
			Title:        "Ink Canvas",
			Tagline:      "顺滑精准的屏幕批注与画板",
			Tags:         []string{"批注", "效率工具"},
			AmbientColor: style.Hex("#1e3a8a"),
			ActionLabel:  "下载",
			OnOpen:       func() { openedID = "inkcanvas" },
			OnAction:     func() { actionID = "inkcanvas" },
		},
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			ui.DynamicOn(heroIdx.Get, func(idx int) {
				HeroBannerCarousel(c, HeroBannerCarouselProps{
					Items:          items,
					Index:          idx,
					AvailableWidth: 928,
					OnChange:       func(i int) { heroIdx.Set(i) },
				})
			})
		})
	}, 960, 480)
	tt.Frame()

	// Verify foreground CTA paints ABOVE the banner & dark scrim (not buried by z-order):
	// center pixel of Emerald "获取" button must remain bright Emerald (G > 140), not darkened by scrim.
	if ctaRect, ok := tt.Find("获取"); !ok {
		t.Fatal("HeroBannerCarousel CTA '获取' bounds not found")
	} else {
		img := tt.Image()
		cx := int(ctaRect.X + ctaRect.W/2)
		cy := int(ctaRect.Y + ctaRect.H/2)
		px := img.RGBAAt(cx, cy)
		if px.G < 140 || px.B < 90 {
			t.Fatalf("HeroBannerCarousel CTA pixel at (%d,%d) = %+v, expected bright Emerald painted ABOVE scrim", cx, cy, px)
		}
	}

	// Click CTA on first slide
	if err := tt.Click("获取"); err != nil {
		t.Fatalf("HeroBannerCarousel primary CTA '获取' not clickable: %v", err)
	}
	if actionID != "classisland" {
		t.Fatalf("CTA actionID = %q, want classisland", actionID)
	}

	// Click banner identity to open detail
	if err := tt.Click("ClassIsland"); err != nil {
		t.Fatalf("HeroBannerCarousel card 'ClassIsland' not clickable: %v", err)
	}
	if openedID != "classisland" {
		t.Fatalf("openedID = %q, want classisland", openedID)
	}

	// Switch to next slide via next arrow
	if err := tt.Click("下一个精选"); err != nil {
		t.Fatalf("HeroBannerCarousel next arrow not clickable: %v", err)
	}
	if heroIdx.Peek() != 1 {
		t.Fatalf("heroIdx after next = %d, want 1", heroIdx.Peek())
	}
	tt.Frame()

	// Switch back via dot indicator
	if err := tt.Click("切换到 ClassIsland"); err != nil {
		t.Fatalf("HeroBannerCarousel dot indicator not clickable: %v", err)
	}
	if heroIdx.Peek() != 0 {
		t.Fatalf("heroIdx after dot click = %d, want 0", heroIdx.Peek())
	}
}

func TestTagRibbonSingleMultiSelectAndClear(t *testing.T) {
	selected := []string{}
	rev := ui.NewSignal(0)
	toggle := func(id string) {
		defer rev.Set(rev.Peek() + 1)
		for i, s := range selected {
			if s == id {
				selected = append(selected[:i], selected[i+1:]...)
				return
			}
		}
		selected = append(selected, id)
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			ui.DynamicOn(rev.Get, func(int) {
				TagRibbon(c, TagRibbonProps{
					Items: []TagRibbonItem{
						{ID: "课表看板", Label: "课表看板", Count: 5},
						{ID: "屏幕批注", Label: "屏幕批注", Count: 8},
						{ID: "插件生态", Label: "插件生态", Count: 3},
					},
					Selected:    selected,
					MultiSelect: true,
					OnToggle:    toggle,
					OnSelectAll: func() { selected = nil; rev.Set(rev.Peek() + 1) },
				})
			})
		})
	}, 860, 200)
	tt.Frame()

	if err := tt.Click("课表看板"); err != nil {
		t.Fatalf("TagRibbon tag '课表看板' not clickable: %v", err)
	}
	if err := tt.Click("插件生态"); err != nil {
		t.Fatalf("TagRibbon tag '插件生态' not clickable: %v", err)
	}
	if len(selected) != 2 || selected[0] != "课表看板" || selected[1] != "插件生态" {
		t.Fatalf("selected tags = %v, want [课表看板 插件生态]", selected)
	}

	tt.Frame()
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatalf("TagRibbon '清除筛选' chip did not appear or was not clickable: %v", err)
	}
	if len(selected) != 0 {
		t.Fatalf("selected tags after clear = %v, want empty", selected)
	}
}

func TestMasonryGridColumnBalancingAndReflow(t *testing.T) {
	// Responsive column count checks across sidebar resize widths
	if cols := MasonryColumnCount(540, 256, 16, 2, 4); cols != 2 {
		t.Errorf("width 540 cols = %d, want 2", cols)
	}
	if cols := MasonryColumnCount(840, 256, 16, 2, 4); cols != 3 {
		t.Errorf("width 840 cols = %d, want 3", cols)
	}
	if cols := MasonryColumnCount(1160, 256, 16, 2, 4); cols != 4 {
		t.Errorf("width 1160 cols = %d, want 4", cols)
	}
	// Very narrow clamps to minCols
	if cols := MasonryColumnCount(320, 256, 16, 2, 4); cols != 2 {
		t.Errorf("width 320 cols = %d, want 2", cols)
	}

	// Shortest-column balancing verification:
	// Item 0 (360) -> col 0 (360)
	// Item 1 (180) -> col 1 (180)
	// Item 2 (190) -> col 2 (190)
	// Item 3 (180) -> shortest is col 1 (180) -> col 1 becomes 376
	// Item 4 (180) -> shortest is col 2 (190) -> col 2 becomes 386
	// Item 5 (180) -> shortest is col 0 (360) -> col 0 becomes 556
	buckets := DistributeMasonry([]float32{360, 180, 190, 180, 180, 180}, 3, 16)
	if len(buckets) != 3 {
		t.Fatalf("len(buckets) = %d, want 3", len(buckets))
	}
	if len(buckets[0]) != 2 || buckets[0][0] != 0 || buckets[0][1] != 5 {
		t.Errorf("col 0 = %v, want [0 5]", buckets[0])
	}
	if len(buckets[1]) != 2 || buckets[1][0] != 1 || buckets[1][1] != 3 {
		t.Errorf("col 1 = %v, want [1 3]", buckets[1])
	}
	if len(buckets[2]) != 2 || buckets[2][0] != 2 || buckets[2][1] != 4 {
		t.Errorf("col 2 = %v, want [2 4]", buckets[2])
	}

	// Live headless rendering of mixed Rich Cover Card + Clean Light Card
	banner := makeTestBitmap(160, 90, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	selectedApp := ""
	clickedTag := ""
	actedApp := ""

	cards := []EditorialAppCardProps{
		{
			ID:          "app-cover",
			Title:       "ClassIsland",
			Tagline:     "灵动课表看板",
			Tags:        []string{"课表看板", "灵动岛"},
			Version:     "v2.0.3.2",
			BannerImage: banner,
			ActionLabel: "获取",
			OnSelect:    func() { selectedApp = "app-cover" },
			OnAction:    func() { actedApp = "app-cover" },
			OnTagClick:  func(tag string) { clickedTag = tag },
		},
		{
			ID:          "app-clean",
			Title:       "TimerIn",
			Tagline:     "极简考试倒计时",
			Description: "轻量化无打扰的课堂倒计时与番茄钟工具，专为触控黑板设计。",
			Tags:        []string{"倒计时", "低占用"},
			Version:     "v1.4.0",
			ActionLabel: "下载",
			OnSelect:    func() { selectedApp = "app-clean" },
			OnAction:    func() { actedApp = "app-clean" },
			OnTagClick:  func(tag string) { clickedTag = tag },
		},
	}

	tok := EmeraldTokens(ModeLight)
	if EditorialAppCardEstimatedHeight(cards[0], 280, tok) <= EditorialAppCardEstimatedHeight(cards[1], 280, tok) {
		t.Errorf("expected visual cover card estimate to exceed clean light card estimate")
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, tok)
		items := make([]MasonryItem, len(cards))
		for i, card := range cards {
			card := card
			items[i] = MasonryItem{
				Key:             card.ID,
				EstimatedHeight: EditorialAppCardEstimatedHeight(card, 300, tok),
				Render: func() {
					EditorialAppCard(c, card)
				},
			}
		}
		ui.ScrollView().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			MasonryGrid(c, MasonryGridProps{
				AvailableWidth: 920,
				Items:          items,
			})
		})
	}, 960, 700)
	tt.Frame()

	if err := tt.Click("ClassIsland"); err != nil {
		t.Fatalf("EditorialAppCard Rich Cover card not clickable: %v", err)
	}
	if selectedApp != "app-cover" {
		t.Fatalf("selectedApp = %q, want app-cover", selectedApp)
	}
	if err := tt.Click("灵动岛"); err != nil {
		t.Fatalf("EditorialAppCard tag pill not clickable: %v", err)
	}
	if clickedTag != "灵动岛" {
		t.Fatalf("clickedTag = %q, want 灵动岛", clickedTag)
	}
	if err := tt.Click("下载"); err != nil {
		t.Fatalf("EditorialAppCard Clean Light card CTA not clickable: %v", err)
	}
	if actedApp != "app-clean" {
		t.Fatalf("actedApp = %q, want app-clean", actedApp)
	}
}

func TestScreenshotsCarouselAndLightboxOverlay(t *testing.T) {
	shot1 := makeTestBitmap(160, 90, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	shot2 := makeTestBitmap(160, 90, color.RGBA{R: 59, G: 130, B: 246, A: 255})
	shot3 := makeTestBitmap(160, 90, color.RGBA{R: 245, G: 158, B: 11, A: 255})

	shots := []ScreenshotItem{
		{ID: "s1", Image: shot1, Title: "主界面", Caption: "课表主界面总览"},
		{ID: "s2", Image: shot2, Title: "提醒弹窗", Caption: "上下课灵动提醒"},
		{ID: "s3", Image: shot3, Title: "插件市场", Caption: "丰富的教学插件扩展"},
	}

	lbOpen := ui.NewSignal(false)
	lbIdx := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeDark))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			ScreenshotsCarousel(c, ScreenshotsCarouselProps{
				Items: shots,
				OnSelect: func(i int) {
					lbIdx.Set(i)
					lbOpen.Set(true)
				},
			})
		})
		ui.DynamicOn(func() [2]int {
			o := 0
			if lbOpen.Get() {
				o = 1
			}
			return [2]int{o, lbIdx.Get()}
		}, func(v [2]int) {
			LightboxOverlay(c, LightboxOverlayProps{
				Open:     v[0] == 1,
				Items:    shots,
				Index:    v[1],
				OnClose:  func() { lbOpen.Set(false) },
				OnChange: func(i int) { lbIdx.Set(i) },
			})
		})
	}, 1080, 720)
	tt.Frame()

	// Click first screenshot to open lightbox
	if err := tt.Click("主界面"); err != nil {
		t.Fatalf("ScreenshotsCarousel tile '主界面' not clickable: %v", err)
	}
	if !lbOpen.Peek() || lbIdx.Peek() != 0 {
		t.Fatalf("after clicking screenshot: open=%v idx=%d, want true/0", lbOpen.Peek(), lbIdx.Peek())
	}
	tt.Frame()

	// Click Next -> index 1
	if err := tt.Click("下一张"); err != nil {
		t.Fatalf("LightboxOverlay '下一张' button not clickable: %v", err)
	}
	if lbIdx.Peek() != 1 {
		t.Fatalf("lbIdx after next = %d, want 1", lbIdx.Peek())
	}
	tt.Frame()

	// Click Prev -> index 0, Prev again wraps to index 2
	if err := tt.Click("上一张"); err != nil {
		t.Fatalf("LightboxOverlay '上一张' button not clickable: %v", err)
	}
	if lbIdx.Peek() != 0 {
		t.Fatalf("lbIdx after prev = %d, want 0", lbIdx.Peek())
	}
	tt.Frame()
	if err := tt.Click("上一张"); err != nil {
		t.Fatalf("LightboxOverlay wrap '上一张' not clickable: %v", err)
	}
	if lbIdx.Peek() != 2 {
		t.Fatalf("lbIdx after wrap prev = %d, want 2", lbIdx.Peek())
	}
	tt.Frame()

	// Close button dismisses lightbox
	if err := tt.Click("关闭预览 (Esc)"); err != nil {
		t.Fatalf("LightboxOverlay close button not clickable: %v", err)
	}
	if lbOpen.Peek() {
		t.Fatal("LightboxOverlay did not close on close button click")
	}
	tt.Frame()

	// Re-open on screenshot 2 and dismiss via Escape key
	lbOpen.Set(true)
	lbIdx.Set(1)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if lbOpen.Peek() {
		t.Fatal("LightboxOverlay did not close on Escape key")
	}

	// Re-open and dismiss via backdrop click at outer top-left corner
	lbOpen.Set(true)
	lbIdx.Set(0)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if lbOpen.Peek() {
		t.Fatal("LightboxOverlay did not close on backdrop click")
	}
}

func TestRichMarkdownStripsRawSyntaxAndHandlesLinks(t *testing.T) {
	md := `## 核心特性

支持 **多周轮换**、*上下课灵动提醒*、~~旧版手动配置~~ 与 ` + "`ClassIsland`" + ` 插件生态。

- 支持 [官方文档](https://docs.classisland.tech) 快速查阅
- 内置 **自动化** 触发规则

1. 下载安装包
2. 导入课表模板

> 轻量灵活的现代课表工具。
`

	blocks := ParseMarkdownBlocks(md)
	if len(blocks) < 6 {
		t.Fatalf("expected >= 6 parsed markdown blocks, got %d", len(blocks))
	}
	if blocks[0].Kind != MarkdownHeading || blocks[0].Level != 2 || blocks[0].PlainText() != "核心特性" {
		t.Errorf("unexpected heading block: %+v", blocks[0])
	}

	// Verify inline styles parsed on paragraph
	var sawBold, sawItalic, sawStrike, sawCode bool
	for _, sp := range blocks[1].Spans {
		if sp.Bold && sp.Text == "多周轮换" {
			sawBold = true
		}
		if sp.Italic && sp.Text == "上下课灵动提醒" {
			sawItalic = true
		}
		if sp.Strike && sp.Text == "旧版手动配置" {
			sawStrike = true
		}
		if sp.Code && sp.Text == "ClassIsland" {
			sawCode = true
		}
	}
	if !sawBold || !sawItalic || !sawStrike || !sawCode {
		t.Errorf("missing inline styles: bold=%v italic=%v strike=%v code=%v spans=%+v", sawBold, sawItalic, sawStrike, sawCode, blocks[1].Spans)
	}

	// Verify raw markdown syntax NEVER leaks into StripMarkdown
	plain := StripMarkdown(md)
	for _, rawToken := range []string{"##", "**", "~~", "`", "](https://"} {
		if strings.Contains(plain, rawToken) {
			t.Errorf("raw markdown token %q leaked into stripped output:\n%s", rawToken, plain)
		}
	}
	if !strings.Contains(plain, "官方文档") || !strings.Contains(plain, "ClassIsland") {
		t.Errorf("expected readable content preserved in StripMarkdown:\n%s", plain)
	}

	// Render RichMarkdown inside MyGo Tester and verify link callback fires
	clickedURL := ""
	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.ScrollView().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			RichMarkdown(c, md, RichMarkdownProps{
				OnLinkClick: func(u string) { clickedURL = u },
			})
		})
	}, 720, 600)
	tt.Frame()

	// Assert no raw Markdown syntax appears in any rendered text node
	renderedAll := strings.Join(tt.Texts(), "\n")
	for _, rawToken := range []string{"##", "**", "~~", "`", "](https://"} {
		if strings.Contains(renderedAll, rawToken) {
			t.Errorf("raw markdown token %q leaked into rendered UI text:\n%s", rawToken, renderedAll)
		}
	}

	if err := tt.Click("官方文档"); err != nil {
		t.Fatalf("RichMarkdown inline link '官方文档' was not clickable: %v", err)
	}
	if clickedURL != "https://docs.classisland.tech" {
		t.Fatalf("clickedURL = %q, want https://docs.classisland.tech", clickedURL)
	}
}

func TestDominantAmbientColorExtractionAndContrast(t *testing.T) {
	solid := func(c color.RGBA) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, 48, 48))
		for y := 0; y < 48; y++ {
			for x := 0; x < 48; x++ {
				img.SetRGBA(x, y, c)
			}
		}
		return img
	}

	blueImg := solid(color.RGBA{R: 37, G: 99, B: 235, A: 255})
	greenImg := solid(color.RGBA{R: 16, G: 185, B: 129, A: 255})
	grayImg := solid(color.RGBA{R: 140, G: 140, B: 140, A: 255})

	lightTok := LightTokens()
	darkTok := DarkTokens()

	blueLight := DominantAmbientColor(blueImg, false)
	greenLight := DominantAmbientColor(greenImg, false)
	if blueLight == greenLight {
		t.Errorf("expected distinct ambient colors for blue vs green icons: %+v", blueLight)
	}
	if blueLight.B <= blueLight.R {
		t.Errorf("blue icon light ambient should lean cool/blue, got %+v", blueLight)
	}
	if greenLight.G <= greenLight.R {
		t.Errorf("green icon light ambient should lean green, got %+v", greenLight)
	}

	// Light ambient must keep dark TextPrimary WCAG AA >= 4.5:1; Dark ambient must keep light TextPrimary >= 4.5:1
	if ratio := ContrastRatio(lightTok.TextPrimary, blueLight); ratio < 4.5 {
		t.Errorf("Light TextPrimary on blue ambient contrast = %.2f:1, want >= 4.5", ratio)
	}
	blueDark := DominantAmbientColor(blueImg, true)
	if ratio := ContrastRatio(darkTok.TextPrimary, blueDark); ratio < 4.5 {
		t.Errorf("Dark TextPrimary on blue ambient contrast = %.2f:1, want >= 4.5", ratio)
	}

	// Monochrome & nil images return graceful neutral fallback
	if DominantAmbientColor(nil, false) != defaultAmbientColor(false) {
		t.Errorf("nil image did not return light fallback")
	}
	if DominantAmbientColor(grayImg, true) != defaultAmbientColor(true) {
		t.Errorf("monochrome gray image did not return dark fallback")
	}

	// PNG and JPEG bytes helpers work cleanly
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, greenImg); err != nil {
		t.Fatalf("png.Encode failed: %v", err)
	}
	if got := DominantAmbientColorFromBytes(pngBuf.Bytes(), false); got != greenLight {
		t.Errorf("DominantAmbientColorFromBytes(PNG) = %+v, want %+v", got, greenLight)
	}

	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, blueImg, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("jpeg.Encode failed: %v", err)
	}
	jpgCol := DominantAmbientColorFromBytes(jpgBuf.Bytes(), false)
	if jpgCol.B <= jpgCol.R {
		t.Errorf("DominantAmbientColorFromBytes(JPEG blue) should lean blue, got %+v", jpgCol)
	}
	if DominantAmbientColorFromBytes([]byte("not-an-image"), true) != defaultAmbientColor(true) {
		t.Errorf("invalid image bytes did not fall back cleanly")
	}

	// AmbientHeaderGradient builds valid 3-stop Oklab gradient
	grad := AmbientHeaderGradient(blueLight, lightTok.Panel, false)
	if !grad.Oklab || len(grad.Stops) != 3 {
		t.Errorf("unexpected AmbientHeaderGradient: %+v", grad)
	}
}

func TestSplitEditorialHeroWideAndNarrowExact16x9Geometry(t *testing.T) {
	if SplitHeroIsWide(719) || !SplitHeroIsWide(720) || !SplitHeroIsWide(980) {
		t.Fatalf("SplitHeroIsWide breakpoint should be 720 DIP")
	}

	// Wide geometry: ~44% left info + ~56% right exact 16:9 banner
	leftW, bannerW, bannerH := SplitHeroWideColumns(940, Space(5), Space(5))
	if leftW < 340 || bannerW < 460 {
		t.Fatalf("unexpected wide split columns: leftW=%.1f bannerW=%.1f", leftW, bannerW)
	}
	wantWideRatio := float64(bannerW) / float64(bannerH)
	if wantWideRatio < 1.76 || wantWideRatio > 1.795 {
		t.Fatalf("wide banner aspect ratio = %.4f (%.0fx%.0f), want exact 16:9 (~1.778)", wantWideRatio, bannerW, bannerH)
	}

	// Narrow / Split-Drawer geometry: full-width exact 16:9 banner on top
	nBannerW, nBannerH := SplitHeroNarrowBanner(420, Space(3)+2)
	wantNarrowRatio := float64(nBannerW) / float64(nBannerH)
	if wantNarrowRatio < 1.76 || wantNarrowRatio > 1.795 {
		t.Fatalf("narrow banner aspect ratio = %.4f (%.0fx%.0f), want exact 16:9 (~1.778)", wantNarrowRatio, nBannerW, nBannerH)
	}

	banner16x9 := makeTestBitmap(160, 90, color.RGBA{R: 220, G: 38, B: 38, A: 255})
	iconImg := makeTestBitmap(64, 64, color.RGBA{R: 37, G: 99, B: 235, A: 255})

	// Wide render: banner sits to the right of identity with zero text overlap
	var wideBannerRect, wideInfoRect ui.Rect
	ttWide := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokensWithVibrancy(ModeLight, true))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			SplitEditorialHero(c, SplitEditorialHeroProps{
				ID:             "classisland",
				AvailableWidth: 920,
				Badge:          "今日精选",
				Title:          "ClassIsland",
				Tagline:        "灵动岛风格课表看板",
				Tags:           []string{"课表", "插件扩展"},
				IconImage:      iconImg,
				BannerImage:    banner16x9,
				ActionLabel:    "获取",
				OnOpen:         func() {},
			}).Key("test-wide")
		})
	}, 960, 480)
	ttWide.Frame()
	if r, ok := ttWide.Find("ClassIsland"); !ok {
		t.Fatal("wide SplitEditorialHero missing ClassIsland identity")
	} else {
		wideInfoRect = r
	}
	if wideInfoRect.W <= 0 || wideInfoRect.X+wideInfoRect.W > 520 {
		t.Errorf("wide SplitEditorialHero info column expected on left half, got %+v", wideInfoRect)
	}
	// Right-side banner pixels must be pure red (painted ABOVE ambient gradient, zero text/scrim overlap!)
	wideImg := ttWide.Image()
	bx, by := 720, 160
	px := wideImg.RGBAAt(bx, by)
	if px.R < 190 || px.G > 80 || px.A != 255 {
		t.Errorf("wide SplitEditorialHero right banner pixel (%d,%d) = %+v, expected clean opaque red banner painted above ambient gradient", bx, by, px)
	}
	_ = wideBannerRect

	// Narrow render (Split Drawer width 420): banner stacks ABOVE identity with zero overlap
	ttNarrow := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokensWithVibrancy(ModeLight, true))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(3)))).Children(func() {
			SplitEditorialHero(c, SplitEditorialHeroProps{
				ID:             "classisland",
				AvailableWidth: 420,
				Title:          "ClassIsland",
				Tagline:        "灵动岛风格课表看板",
				Tags:           []string{"课表", "插件扩展"},
				IconImage:      iconImg,
				BannerImage:    banner16x9,
				ActionLabel:    "获取",
				OnOpen:         func() {},
			}).Key("test-narrow")
		})
	}, 450, 560)
	ttNarrow.Frame()
	narrowInfoRect, ok := ttNarrow.Find("ClassIsland")
	if !ok {
		t.Fatal("narrow SplitEditorialHero missing ClassIsland identity")
	}
	// Banner height at width 420 is ~220px, so identity must start well below y=220
	if narrowInfoRect.Y < 200 {
		t.Errorf("narrow SplitEditorialHero expected identity stacked BELOW 16:9 banner, got Y=%.1f", narrowInfoRect.Y)
	}
	narrowImg := ttNarrow.Image()
	npx := narrowImg.RGBAAt(225, 110)
	if npx.R < 190 || npx.G > 80 || npx.A != 255 {
		t.Errorf("narrow SplitEditorialHero top banner pixel (225,110) = %+v, expected clean opaque red banner painted above ambient gradient", npx)
	}
}

func TestScreenshotsCarouselNaturalAspectRatio(t *testing.T) {
	shot16x9 := makeTestBitmap(160, 90, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	shotWide := makeTestBitmap(1280, 432, color.RGBA{R: 59, G: 130, B: 246, A: 255})

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
			ScreenshotsCarousel(c, ScreenshotsCarouselProps{
				ItemHeight: 180,
				Items: []ScreenshotItem{
					{ID: "s16x9", Image: shot16x9, Title: "标准16比9"},
					{ID: "swide", Image: shotWide, Title: "超宽横幅"},
				},
				OnSelect: func(int) {},
			})
		})
	}, 1200, 320)
	tt.Frame()

	r16, ok1 := tt.Find("标准16比9")
	rWide, ok2 := tt.Find("超宽横幅")
	if !ok1 || !ok2 {
		t.Fatalf("ScreenshotsCarousel tiles missing: ok1=%v ok2=%v", ok1, ok2)
	}
	// 180 * 16/9 = 320 DIP width; panoramic wide tile must be wider than 16:9 tile.
	if r16.W < 316 || r16.W > 324 {
		t.Errorf("16:9 screenshot tile width = %.1f, want ~320 for height 180", r16.W)
	}
	if rWide.W <= r16.W+80 {
		t.Errorf("wide panoramic screenshot tile width = %.1f, expected substantially wider than 16:9 tile %.1f", rWide.W, r16.W)
	}
}

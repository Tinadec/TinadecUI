package tinadecui

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func makeTestBitmap(w, h int, c color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func TestShellStateAndGeometryInvariants(t *testing.T) {
	st := NewShellState("store")
	if st.ActiveSection != "store" || st.SidebarCollapsed || st.InspectorOpen {
		t.Fatalf("unexpected initial ShellState: %+v", st)
	}

	st.SelectSection("dev")
	if st.ActiveSection != "dev" {
		t.Fatalf("SelectSection failed: %q", st.ActiveSection)
	}
	st.SelectSection("")
	if st.ActiveSection != "dev" {
		t.Fatalf("empty SelectSection should keep previous section")
	}

	fullW := st.MainContentWidth(1280)
	st.ToggleSidebar()
	if !st.SidebarCollapsed {
		t.Fatal("ToggleSidebar did not collapse")
	}
	collapsedW := st.MainContentWidth(1280)
	if collapsedW <= fullW {
		t.Fatalf("collapsing sidebar should expand main width: %v -> %v", fullW, collapsedW)
	}

	st.OpenInspector()
	if !st.InspectorOpen {
		t.Fatal("OpenInspector did not open")
	}
	withInspectorW := st.MainContentWidth(1280)
	if withInspectorW >= collapsedW {
		t.Fatalf("opening inspector should narrow main width: %v -> %v", collapsedW, withInspectorW)
	}

	st.CloseInspector()
	if st.InspectorOpen {
		t.Fatal("CloseInspector did not close")
	}
	st.ToggleInspector()
	if !st.InspectorOpen {
		t.Fatal("ToggleInspector did not open")
	}

	// Extremely narrow window must clamp to 0 (never negative).
	if narrow := st.MainContentWidth(100); narrow != 0 {
		t.Fatalf("narrow window MainContentWidth = %v, want 0", narrow)
	}

	sub := SubSidebarState{}
	if sub.EffectiveWidth() != SubSidebarWidth {
		t.Fatalf("default SubSidebarState width = %v, want %v", sub.EffectiveWidth(), SubSidebarWidth)
	}
	sub.Toggle()
	if sub.EffectiveWidth() != 0 {
		t.Fatalf("collapsed SubSidebarState width = %v, want 0", sub.EffectiveWidth())
	}
}

func TestInitialsAndFeedCoverGeometry(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "?"},
		{"   ", "?"},
		{"Ada Lovelace", "AL"},
		{"tinadec", "TI"},
		{"lin@tinadec.dev", "LI"},
		{"课表助手", "课"},
		{"小王 老师", "小"},
	}
	for _, tc := range cases {
		if got := Initials(tc.in); got != tc.want {
			t.Errorf("Initials(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if h := FeedCoverHeight(240, 0.8); h != 300 {
		t.Errorf("FeedCoverHeight(240, 0.8) = %v, want 300", h)
	}
	if h := FeedCoverHeight(240, 10); h != 110 {
		t.Errorf("FeedCoverHeight wide aspect clamp = %v, want 110", h)
	}
	if h := FeedCoverHeight(240, 0.1); h != 340 {
		t.Errorf("FeedCoverHeight tall aspect clamp = %v, want 340", h)
	}
}

func TestShellRailSidebarInspectorInteraction(t *testing.T) {
	state := NewShellState("store")
	activeCat := "featured"
	themeMode := ModeLight
	query := ""
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.DynamicOn(rev.Get, func(int) {
			ApplyTheme(c, TokensFor(themeMode, AccentZinc))
			Shell(c, ShellProps{
				InspectorOpen: state.InspectorOpen,
				Rail: func() {
					NavRail(c, NavRailProps{
						BrandText: "IWB",
						ActiveID:  state.ActiveSection,
						Items: []NavRailItem{
							{ID: "store", Label: "Awesome Store", Icon: IconStore, Shortcut: "Ctrl+1"},
							{ID: "dev", Label: "Awesome Dev", Icon: IconCode, Shortcut: "Ctrl+2"},
							{ID: "daily", Label: "Awesome Daily", Icon: IconCompass, Shortcut: "Ctrl+3"},
						},
						OnSelect: func(id string) { state.SelectSection(id); bump() },
						Bottom: func() {
							RailActionButton(c, IconMoon, "切换主题", themeMode.IsDark(), func() {
								themeMode = themeMode.Toggle()
								bump()
							})
						},
					})
				},
				Sidebar: func() {
					SubSidebar(c, SubSidebarProps{
						Title:     "Store",
						Collapsed: state.SidebarCollapsed,
						ActiveID:  activeCat,
						OnToggle:  func() { state.ToggleSidebar(); bump() },
						OnSelect:  func(id string) { activeCat = id; bump() },
						Groups: []SubSidebarGroup{
							{
								Title: "目录",
								Items: []SubSidebarItem{
									{ID: "featured", Label: "全部精选", Icon: IconSparkles, Count: 8},
									{ID: "plugins", Label: "教学插件", Icon: IconPackage, Count: 4},
									{ID: "locked", Label: "维护中", Icon: IconShield, Disabled: true},
								},
							},
						},
					})
				},
				Main: func() {
					Island(c, func() {
						HeaderBar(c, HeaderBarProps{
							Title:             "Awesome Store",
							Subtitle:          "纯净单色工作台",
							ShowSidebarToggle: true,
							SidebarCollapsed:  state.SidebarCollapsed,
							OnToggleSidebar:   func() { state.ToggleSidebar(); bump() },
							Trailing: func() {
								SearchInput(c, SearchInputProps{
									Query:       &query,
									Placeholder: "搜索应用或插件",
									Width:       200,
								})
								Button(c, "打开检查器", ButtonPrimary, func() { state.OpenInspector(); bump() })
							},
						})
						ui.Column().Style(style.Of(style.Width(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
							OverviewReceipt(c, []ReceiptItem{
								{Label: "活跃项目", Value: "12", Detail: "全部正常", Tone: ToneSuccess},
								{Label: "S3 节点", Value: "6/6", Detail: "同步完成", Tone: ToneNeutral},
							})
							SectionCard(c, "精选推荐", "来自 S3 分发通道", nil, func() {
								KeyValue(c, "镜像源", "s3://awesome-iwb-cn")
							})
						})
					})
				},
				Inspector: func() {
					InspectorPanel(c, InspectorPanelProps{
						Title:    "插件详情",
						Subtitle: "v1.4.2",
						Open:     state.InspectorOpen,
						OnClose:  func() { state.CloseInspector(); bump() },
						Body: func() {
							KeyValue(c, "分发状态", "已签名")
						},
					})
				},
			})
		})
	}, 1280, 760)
	tt.Frame()

	// Switch section via NavRail click
	if err := tt.Click("Awesome Dev"); err != nil {
		t.Fatalf("click NavRail item: %v", err)
	}
	tt.Frame()
	if state.ActiveSection != "dev" {
		t.Fatalf("ActiveSection = %q, want dev", state.ActiveSection)
	}

	// Switch theme via NavRail bottom action
	if err := tt.Click("切换主题"); err != nil {
		t.Fatalf("click theme toggle: %v", err)
	}
	tt.Frame()
	if themeMode != ModeDark {
		t.Fatalf("themeMode = %v, want ModeDark", themeMode)
	}

	// Click SubSidebar row
	if err := tt.Click("教学插件"); err != nil {
		t.Fatalf("click sidebar row: %v", err)
	}
	tt.Frame()
	if activeCat != "plugins" {
		t.Fatalf("activeCat = %q, want plugins", activeCat)
	}

	// Open and close InspectorPanel (advance frames so SpringPanel slide-in settles)
	if err := tt.Click("打开检查器"); err != nil {
		t.Fatalf("click open inspector: %v", err)
	}
	tt.Frame()
	if !state.InspectorOpen {
		t.Fatal("InspectorPanel did not open")
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("关闭检查器"); err != nil {
		t.Fatalf("click close inspector: %v", err)
	}
	tt.Frame()
	if state.InspectorOpen {
		t.Fatal("InspectorPanel did not close")
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	// Collapse SubSidebar
	if err := tt.Click("折叠侧边栏"); err != nil {
		t.Fatalf("click collapse sidebar: %v", err)
	}
	tt.Frame()
	if !state.SidebarCollapsed {
		t.Fatal("SubSidebar did not collapse")
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
}

func TestButtonsTabsAndEmptyState(t *testing.T) {
	clicked := map[string]int{}
	tab := 0
	emptyTriggered := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, LightTokens())
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
			ui.Row().Style(style.Of(style.Gap(Space(2)))).Children(func() {
				Button(c, "主按钮", ButtonPrimary, func() { clicked["primary"]++ })
				Button(c, "次按钮", ButtonSecondary, func() { clicked["secondary"]++ })
				Button(c, "幽灵按钮", ButtonGhost, func() { clicked["ghost"]++ })
				Button(c, "描边按钮", ButtonOutline, func() { clicked["outline"]++ })
				Button(c, "危险按钮", ButtonDanger, func() { clicked["danger"]++ })
				ButtonWith(c, "禁用按钮", ButtonOptions{
					Variant:  ButtonPrimary,
					Disabled: true,
					OnClick:  func() { clicked["disabled"]++ },
				})
			})
			SegmentedTabs(c, &tab, "全部", "已安装", "待更新")
			EmptyState(c, EmptyStateProps{
				Icon:        IconPackage,
				Title:       "暂无插件",
				Description: "尝试更换筛选条件或刷新目录",
				ActionLabel: "重置筛选",
				OnAction:    func() { emptyTriggered++ },
			})
		})
	}, 900, 500)
	tt.Frame()

	for _, pair := range [][2]string{
		{"主按钮", "primary"},
		{"次按钮", "secondary"},
		{"幽灵按钮", "ghost"},
		{"描边按钮", "outline"},
		{"危险按钮", "danger"},
	} {
		if err := tt.Click(pair[0]); err != nil {
			t.Fatalf("click %s: %v", pair[0], err)
		}
		tt.Frame()
		if clicked[pair[1]] != 1 {
			t.Errorf("%s clicked %d times, want 1", pair[0], clicked[pair[1]])
		}
	}

	// Disabled button should not trigger OnClick
	_ = tt.Click("禁用按钮")
	tt.Frame()
	if clicked["disabled"] != 0 {
		t.Errorf("disabled button fired %d times", clicked["disabled"])
	}

	// SegmentedTabs switches selection
	if err := tt.Click("已安装"); err != nil {
		t.Fatalf("click segment: %v", err)
	}
	tt.Frame()
	if tab != 1 {
		t.Errorf("SegmentedTabs index = %d, want 1", tab)
	}

	// EmptyState action fires
	if err := tt.Click("重置筛选"); err != nil {
		t.Fatalf("click empty action: %v", err)
	}
	tt.Frame()
	if emptyTriggered != 1 {
		t.Errorf("empty action fired %d times, want 1", emptyTriggered)
	}
}

func TestStoreCardResourceRowAndFeedCardInteractions(t *testing.T) {
	storeSelected := 0
	storeInstalled := 0
	rowSelected := 0
	rowTriggered := 0
	feedOpened := 0
	feedLikes := 12
	feedLiked := false
	feedBookmarks := 5
	feedBookmarked := false
	clickedTag := ""

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, DarkTokens())
		ui.ScrollView().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(4)))).Children(func() {
			StoreCard(c, StoreCardProps{
				ID:            "ink-pen",
				Title:         "矢量板书增强包",
				Subtitle:      "批注工具",
				Description:   "支持压感笔锋平滑与低延迟擦除。",
				Version:       "v2.1.0",
				SizeLabel:     "14.2 MB",
				Tags:          []string{"批注", "压感"},
				StatusLabel:   "S3 就绪",
				StatusTone:    ToneSuccess,
				ActionLabel:   "安装",
				ActionVariant: ButtonPrimary,
				Icon:          IconEdit,
				OnSelect:      func() { storeSelected++ },
				OnAction:      func() { storeInstalled++ },
			})

			ResourceRow(c, ResourceRowProps{
				ID:          "pipe-main",
				Title:       "release-win-amd64",
				Subtitle:    "MyGo CGO_ENABLED=0 签名构建",
				Meta:        "sha256:9f82a1 · 2 分钟前",
				StatusLabel: "通过",
				StatusTone:  ToneSuccess,
				Tags:        []string{"stable"},
				Icon:        IconTerminal,
				ActionLabel: "触发构建",
				OnSelect:    func() { rowSelected++ },
				OnAction:    func() { rowTriggered++ },
			})

			FeedCard(c, FeedCardProps{
				ID:          "post-1",
				Title:       "护眼配色实战指南",
				Summary:     "对比纯单色锌灰在强光环境下的清晰度表现。",
				CoverStyle:  CoverGraphite,
				CoverBadge:  "图文",
				CoverLabel:  "DISPLAY THEME",
				CoverIcon:   IconSparkles,
				CoverHeight: 150,
				Tags:        []string{"板书技巧", "护眼"},
				AuthorName:  "林老师",
				Likes:       feedLikes,
				Liked:       feedLiked,
				Bookmarks:   feedBookmarks,
				Bookmarked:  feedBookmarked,
				OnOpen:      func() { feedOpened++ },
				OnLike: func() {
					feedLiked = !feedLiked
					if feedLiked {
						feedLikes++
					} else {
						feedLikes--
					}
				},
				OnBookmark: func() {
					feedBookmarked = !feedBookmarked
					if feedBookmarked {
						feedBookmarks++
					} else {
						feedBookmarks--
					}
				},
				OnTagClick: func(tag string) { clickedTag = tag },
			})
		})
	}, 640, 900)
	tt.Frame()

	// StoreCard: independent select vs action
	if err := tt.Click("矢量板书增强包"); err != nil {
		t.Fatalf("click store card: %v", err)
	}
	tt.Frame()
	if err := tt.Click("安装"); err != nil {
		t.Fatalf("click store action: %v", err)
	}
	tt.Frame()
	if storeSelected != 1 || storeInstalled != 1 {
		t.Errorf("StoreCard counts = selected:%d installed:%d, want 1/1", storeSelected, storeInstalled)
	}

	// ResourceRow: independent select vs action
	if err := tt.Click("release-win-amd64"); err != nil {
		t.Fatalf("click resource row: %v", err)
	}
	tt.Frame()
	if err := tt.Click("触发构建"); err != nil {
		t.Fatalf("click resource action: %v", err)
	}
	tt.Frame()
	if rowSelected != 1 || rowTriggered != 1 {
		t.Errorf("ResourceRow counts = selected:%d triggered:%d, want 1/1", rowSelected, rowTriggered)
	}

	// FeedCard: open, like, bookmark, tag click all independent
	if err := tt.Click("护眼配色实战指南"); err != nil {
		t.Fatalf("click feed card: %v", err)
	}
	tt.Frame()
	if err := tt.Click("点赞 护眼配色实战指南"); err != nil {
		t.Fatalf("click feed like: %v", err)
	}
	tt.Frame()
	if err := tt.Click("收藏 护眼配色实战指南"); err != nil {
		t.Fatalf("click feed bookmark: %v", err)
	}
	tt.Frame()
	if err := tt.Click("#板书技巧"); err != nil {
		t.Fatalf("click feed tag: %v", err)
	}
	tt.Frame()

	if feedOpened != 1 {
		t.Errorf("feedOpened = %d, want 1", feedOpened)
	}
	if !feedLiked || feedLikes != 13 {
		t.Errorf("feed like state = %v/%d, want true/13", feedLiked, feedLikes)
	}
	if !feedBookmarked || feedBookmarks != 6 {
		t.Errorf("feed bookmark state = %v/%d, want true/6", feedBookmarked, feedBookmarks)
	}
	if clickedTag != "板书技巧" {
		t.Errorf("clickedTag = %q, want 板书技巧", clickedTag)
	}
}

func TestNavRailNoVerticalIndicatorAndBrandImage(t *testing.T) {
	brandBmp := makeTestBitmap(32, 32, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	active := "store"

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		Shell(c, ShellProps{
			Rail: func() {
				NavRail(c, NavRailProps{
					BrandImage:   brandBmp,
					BrandTooltip: "Awesome IWB",
					ActiveID:     active,
					Items: []NavRailItem{
						{ID: "store", Label: "Awesome Store", Icon: IconStore},
						{ID: "dev", Label: "Awesome Dev", Icon: IconCode},
						{ID: "daily", Label: "Awesome Daily", Icon: IconCompass},
					},
					OnSelect: func(id string) { active = id },
				})
			},
			Main: func() {
				Island(c, func() {
					ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill)))
				})
			},
		})
	}, 400, 480)
	tt.Frame()

	// Real BrandImage must NOT render a fake "IWB" text fallback box.
	for _, txt := range tt.Texts() {
		if txt == "IWB" {
			t.Fatalf("NavRail with BrandImage unexpectedly rendered fallback text 'IWB' (texts=%v)", tt.Texts())
		}
	}

	// Verify active NavRail button is centered horizontally inside the 64px rail
	// (no 3px vertical bar painted at the left edge of the rail beside the active button).
	rect, ok := tt.Find("Awesome Store")
	if !ok {
		t.Fatalf("could not find active NavRail button 'Awesome Store'")
	}
	if rect.W != 40 || rect.H != 40 {
		t.Errorf("active NavRail button size = %.0fx%.0f, want 40x40", rect.W, rect.H)
	}
	// Rail starts at x = Padding(8) = 8, width = 64 -> center x = 40; button x should be 8 + (64-40)/2 = 20.
	if rect.X < 19 || rect.X > 21 {
		t.Errorf("active NavRail button X = %.1f, want ~20 (centered with no left indicator bar)", rect.X)
	}
	// Check rendered pixels between rail left border (x=10) and button left edge (x=18) at button vertical midpoint:
	// there must be ZERO bright emerald (#10b981) vertical indicator pixels.
	frame := tt.Image()
	midY := int(rect.Y + rect.H/2)
	for x := 10; x <= 17; x++ {
		px := frame.RGBAAt(x, midY)
		if px.R < 60 && px.G > 140 && px.B > 90 {
			t.Fatalf("detected unexpected emerald vertical indicator pixel at (%d,%d): %+v", x, midY, px)
		}
	}

	// Clicking another item switches active state cleanly.
	if err := tt.Click("Awesome Daily"); err != nil {
		t.Fatalf("click Awesome Daily: %v", err)
	}
	tt.Frame()
	if active != "daily" {
		t.Errorf("active = %q, want daily", active)
	}

	// HideBrand with nil BrandImage must also never fall back to "IWB".
	var nilBmp *ui.Bitmap
	ttHidden := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeDark))
		NavRail(c, NavRailProps{
			BrandImage: nilBmp, // typed-nil safety check
			HideBrand:  true,
			ActiveID:   "store",
			Items:      []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
		})
	}, 120, 300)
	ttHidden.Frame()
	if ttHidden.HasText("IWB") {
		t.Fatalf("NavRail with HideBrand unexpectedly rendered 'IWB'")
	}
}

func TestShellTitleBarSlotAndVibrancy(t *testing.T) {
	brandBmp := makeTestBitmap(24, 24, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	fontLogoBmp := makeTestBitmap(120, 20, color.RGBA{R: 250, G: 250, B: 250, A: 255})
	titleActionClicks := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokensWithVibrancy(ModeDark, true))
		ui.DynamicOn(c.TitleBar().Get, func(ui.TitleBar) {
			Shell(c, ShellProps{
				TitleBarHeight: 44,
				Translucent:    true,
				TitleBar: func() {
					TitleBarStrip(c, TitleBarStripProps{
						BrandImage:     brandBmp,
						FontLogo:       fontLogoBmp,
						FontLogoWidth:  120,
						FontLogoHeight: 18,
						Trailing: func() {
							ButtonWith(c, "刷新目录", ButtonOptions{
								Variant: ButtonPrimary,
								Size:    SizeSM,
								OnClick: func() { titleActionClicks++ },
							})
						},
					})
				},
				Rail: func() {
					NavRail(c, NavRailProps{
						HideBrand: true,
						ActiveID:  "store",
						Items:     []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
					})
				},
				Main: func() {
					Island(c, func() {
						ui.Text("主内容区")
					})
				},
			})
		})
	}, 960, 600)
	tt.SetVibrancy(true)
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
	tt.Frame()

	// Verify trailing control in TitleBar avoids Windows caption buttons (Right=138).
	btnRect, ok := tt.Find("刷新目录")
	if !ok {
		t.Fatalf("could not find TitleBar trailing button '刷新目录'")
	}
	if btnRect.X+btnRect.W > 960-138 {
		t.Errorf("TitleBar trailing button overlaps right window controls: right=%.1f > %.1f", btnRect.X+btnRect.W, float32(960-138))
	}
	if btnRect.Y+btnRect.H > 46 {
		t.Errorf("TitleBar trailing button positioned outside top 44px strip: bottom=%.1f", btnRect.Y+btnRect.H)
	}

	if err := tt.Click("刷新目录"); err != nil {
		t.Fatalf("click TitleBar trailing button: %v", err)
	}
	tt.Frame()
	if titleActionClicks != 1 {
		t.Errorf("titleActionClicks = %d, want 1", titleActionClicks)
	}
}

func TestCardsAndAvatarRealImageRenderingAndFallback(t *testing.T) {
	iconBmp := makeTestBitmap(48, 48, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	coverBmp := makeTestBitmap(320, 180, color.RGBA{R: 5, G: 150, B: 105, A: 255})
	avatarBmp := makeTestBitmap(32, 32, color.RGBA{R: 52, G: 211, B: 153, A: 255})
	var typedNilBmp *ui.Bitmap

	storeClicked := 0
	rowClicked := 0
	feedClicked := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.ScrollView().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
			StoreCard(c, StoreCardProps{
				ID:            "classisland",
				Title:         "ClassIsland",
				Subtitle:      "课表与看板类软件",
				Description:   "轻量灵动的桌面课表信息显示工具。",
				Version:       "v1.5.4",
				IconImage:     iconBmp,
				Selected:      true,
				ActionLabel:   "查看",
				ActionVariant: ButtonPrimary,
				OnSelect:      func() { storeClicked++ },
			})

			ResourceRow(c, ResourceRowProps{
				ID:          "inkcanvas",
				Title:       "Ink Canvas",
				Subtitle:    "屏幕批注软件",
				IconImage:   iconBmp,
				Selected:    true,
				StatusLabel: "开源",
				StatusTone:  ToneAccent,
				OnSelect:    func() { rowClicked++ },
			})

			FeedCard(c, FeedCardProps{
				ID:           "story-classisland",
				Title:        "ClassIsland：让课表信息更优雅",
				Summary:      "真实封面位图渲染测试。",
				CoverImage:   coverBmp,
				CoverBadge:   "专题故事",
				CoverLabel:   "CLASSISLAND",
				CoverHeight:  160,
				AuthorName:   "Awesome IWB",
				AuthorAvatar: avatarBmp,
				OnOpen:       func() { feedClicked++ },
			})

			// Typed-nil *ui.Bitmap must fall back cleanly without panicking.
			StoreCard(c, StoreCardProps{
				ID:        "fallback",
				Title:     "回退图标卡",
				IconImage: typedNilBmp,
				Monogram:  "FB",
			})
			AvatarWith(c, AvatarProps{Name: "ClassIsland", Image: avatarBmp, Size: 28})
			AvatarWith(c, AvatarProps{Name: "回退头像", Image: typedNilBmp, Size: 28})
		})
	}, 640, 860)
	tt.Frame()

	if err := tt.Click("ClassIsland"); err != nil {
		t.Fatalf("click StoreCard with IconImage: %v", err)
	}
	if err := tt.Click("Ink Canvas"); err != nil {
		t.Fatalf("click ResourceRow with IconImage: %v", err)
	}
	if err := tt.Click("ClassIsland：让课表信息更优雅"); err != nil {
		t.Fatalf("click FeedCard with CoverImage: %v", err)
	}
	tt.Frame()

	if storeClicked != 1 || rowClicked != 1 || feedClicked != 1 {
		t.Errorf("clicks = store:%d row:%d feed:%d, want 1/1/1", storeClicked, rowClicked, feedClicked)
	}
	if !tt.HasText("FB") {
		t.Errorf("typed-nil IconImage did not fall back to Monogram 'FB'")
	}
}

func TestOverviewReceiptNoValueTruncationAndFeedCoverFitContain(t *testing.T) {
	// 1. OverviewReceipt: item.Value must not be crushed beside a long Detail string.
	ttReceipt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(3)))).Children(func() {
			OverviewReceipt(c, []ReceiptItem{
				{Label: "真实项目", Value: "87", Detail: "已入库开源项目", Tone: ToneSuccess},
				{Label: "版本记录", Value: "72", Detail: "最近同步正常", Tone: ToneAccent},
				{Label: "服务状态", Value: "待接入", Detail: "services/api 与 services/s3-distributor 待接入", Tone: ToneWarning},
			})
		})
	}, 720, 140)
	ttReceipt.Frame()

	valRect, ok := ttReceipt.Find("待接入")
	if !ok {
		t.Fatalf("could not find OverviewReceipt value '待接入'")
	}
	// Three CJK glyphs at 18px bold need > 46px width; if crushed to "待接...", width shrinks significantly.
	if valRect.W < 46 {
		t.Errorf("OverviewReceipt value '待接入' was crushed to width %.1f, want >= 46", valRect.W)
	}

	// 2. FeedCard CoverFit: ui.Contain must preserve wide banner aspect ratio on CoverBackground (letterboxing top/bottom).
	wideBanner := makeTestBitmap(960, 324, color.RGBA{R: 16, G: 185, B: 129, A: 255})
	backdrop := style.Hex("#090b10")
	ttContain := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(2)))).Children(func() {
			FeedCard(c, FeedCardProps{
				ID:              "wide-contain",
				Title:           "ClassIsland 专题",
				CoverImage:      wideBanner,
				CoverFit:        ui.Contain,
				CoverBackground: backdrop,
				CoverHeight:     240,
				AuthorName:      "Awesome IWB",
			})
		})
	}, 360, 420)
	ttContain.Frame()

	img := ttContain.Image()
	// At x=180, y=18 (inside top letterbox strip of the 240px-tall cover over a 344px-wide card, where 960x324 scaled to 344w is ~116px tall -> ~62px top/bottom bars):
	topPx := img.RGBAAt(180, 18)
	if topPx.R > 25 || topPx.G > 25 || topPx.B > 30 {
		t.Errorf("CoverFit=ui.Contain top letterbox pixel = %+v, want dark CoverBackground #090b10", topPx)
	}
	// At vertical center of the cover (y ≈ 8 + 120 = 128), banner green should be visible:
	midPx := img.RGBAAt(180, 129)
	if midPx.G < 140 {
		t.Errorf("CoverFit=ui.Contain center banner pixel = %+v, want emerald banner pixel", midPx)
	}
}

func TestImmersiveCanvasAndSoftShadowFloatingIslands(t *testing.T) {
	// Render Shell with borderless floating NavRail + SubSidebar + InspectorPanel
	// and an immersive transparent center stage containing floating cards + TonalSection.
	for _, tc := range []struct {
		name       string
		mode       Mode
		wantCanvas color.RGBA
		wantPanel  color.RGBA
	}{
		{"light", ModeLight, color.RGBA{R: 0xf3, G: 0xf4, B: 0xf6, A: 255}, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}},
		{"dark", ModeDark, color.RGBA{R: 0x09, G: 0x09, B: 0x0b, A: 255}, color.RGBA{R: 0x14, G: 0x14, B: 0x17, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				c := ui.Current()
				ApplyTheme(c, EmeraldTokens(tc.mode))
				Shell(c, ShellProps{
					InspectorOpen: true,
					Rail: func() {
						NavRail(c, NavRailProps{
							HideBrand: true,
							ActiveID:  "store",
							Items:     []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
						})
					},
					Sidebar: func() {
						SubSidebar(c, SubSidebarProps{
							Title:    "Sidebar",
							ActiveID: "all",
							Groups: []SubSidebarGroup{
								{Title: "分类", Items: []SubSidebarItem{{ID: "all", Label: "全部", Count: 5}}},
							},
						})
					},
					Main: func() {
						ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Transparent))).Children(func() {
							HeaderBar(c, HeaderBarProps{Title: "Immersive Stage"})
							ui.Column().Style(style.Of(style.Width(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
								SectionCard(c, "Floating Card", "Shadow lifted", nil, func() {
									ui.Text("Content")
								})
							})
						})
					},
					Inspector: func() {
						InspectorPanel(c, InspectorPanelProps{
							Title: "Inspector",
							Open:  true,
							Body: func() {
								TonalSection(c, "Tonal Block", "Nested inside island", nil, func() {
									KeyValue(c, "Key", "Value")
								})
							},
						})
					},
				})
			}, 1100, 640)
			tt.Frame()

			img := tt.Image()
			// Verify NavRail interior (x=40, y=500, below buttons) renders Panel surface.
			railPx := img.RGBAAt(40, 500)
			if railPx != tc.wantPanel {
				t.Errorf("%s NavRail interior pixel = %+v, want Panel %+v", tc.name, railPx, tc.wantPanel)
			}
			// Verify immersive center stage empty area below the single card (x=540, y=500)
			// renders pure Canvas background (no outer Island box!).
			stagePx := img.RGBAAt(540, 500)
			if stagePx != tc.wantCanvas {
				t.Errorf("%s immersive center stage pixel = %+v, want Canvas %+v", tc.name, stagePx, tc.wantCanvas)
			}
		})
	}
}

package tinadecui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSubSidebarSmoothExpandCollapse(t *testing.T) {
	collapsed := ui.NewSignal(false)
	activeID := ui.NewSignal("all")

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		Shell(c, ShellProps{
			SidebarCollapsedFn: collapsed.Get,
			Rail: func() {
				NavRail(c, NavRailProps{
					HideBrand: true,
					ActiveID:  "store",
					Items:     []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
				})
			},
			Sidebar: func() {
				SubSidebar(c, SubSidebarProps{
					Title:       "分类目录",
					CollapsedFn: collapsed.Get,
					ActiveID:    activeID.Peek(),
					OnSelect:    func(id string) { activeID.Set(id) },
					Groups: []SubSidebarGroup{
						{
							Title: "发现",
							Items: []SubSidebarItem{
								{ID: "all", Label: "全部精选", Icon: IconSparkles, Count: 87},
								{ID: "wb", Label: "批注工具", Icon: IconEdit, Count: 24},
							},
						},
					},
				})
			},
			Main: func() {
				ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Label("stage-probe").Children(func() {
					ui.Text("主舞台")
				})
			},
		})
	}, 1280, 720)
	tt.Frame()

	expandedStage, ok := tt.Find("stage-probe")
	if !ok {
		t.Fatal("could not find stage-probe when sidebar expanded")
	}

	// Trigger collapse: animation must request frames and smoothly widen main stage.
	collapsed.Set(true)
	tt.Frame()
	if !(tt.Animating() || tt.FrameRequested()) {
		t.Fatal("expected pending animation frames when collapsing SubSidebar")
	}

	tt.Advance(90 * time.Millisecond)
	tt.Frame()
	midStage, ok := tt.Find("stage-probe")
	if !ok {
		t.Fatal("could not find stage-probe mid-collapse")
	}
	if !(midStage.W > expandedStage.W+5 && midStage.W < expandedStage.W+SubSidebarWidth) {
		t.Errorf("mid-collapse stage width = %.1f, want strictly between %.1f and %.1f (smooth interpolation)",
			midStage.W, expandedStage.W+5, expandedStage.W+SubSidebarWidth)
	}

	// Settle fully collapsed: main stage reclaims full SubSidebarWidth + inter-island gap.
	tt.Advance(550 * time.Millisecond)
	tt.Frame()
	collapsedStage, ok := tt.Find("stage-probe")
	if !ok {
		t.Fatal("could not find stage-probe once collapsed")
	}
	wantGain := SubSidebarWidth + Space(2)
	if diff := (collapsedStage.W - expandedStage.W) - wantGain; diff < -2 || diff > 2 {
		t.Errorf("collapsed stage width gain = %.1f, want ~%.1f", collapsedStage.W-expandedStage.W, wantGain)
	}

	// Re-expand smoothly and verify it returns to exact expanded stage width.
	collapsed.Set(false)
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	tt.Frame()
	reExpandingStage, _ := tt.Find("stage-probe")
	if !(reExpandingStage.W < collapsedStage.W-5 && reExpandingStage.W > expandedStage.W+5) {
		t.Errorf("mid-expand stage width = %.1f, want strictly between %.1f and %.1f",
			reExpandingStage.W, expandedStage.W+5, collapsedStage.W-5)
	}

	tt.Advance(550 * time.Millisecond)
	tt.Frame()
	restoredStage, _ := tt.Find("stage-probe")
	if diff := restoredStage.W - expandedStage.W; diff < -1 || diff > 1 {
		t.Errorf("restored stage width = %.1f, want %.1f", restoredStage.W, expandedStage.W)
	}

	// ReduceMotion snaps width immediately without waiting for spring frames.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	collapsed.Set(true)
	tt.Frame()
	instantStage, _ := tt.Find("stage-probe")
	if diff := (instantStage.W - expandedStage.W) - wantGain; diff < -2 || diff > 2 {
		t.Errorf("ReduceMotion collapse width gain = %.1f, want instant ~%.1f", instantStage.W-expandedStage.W, wantGain)
	}
}

func TestInspectorPanelSlideInAndOut(t *testing.T) {
	t.Run("inside-shell", func(t *testing.T) {
		open := ui.NewSignal(false)
		closeClicks := 0

		tt := ui.NewTester(func() {
			c := ui.Current()
			ApplyTheme(c, EmeraldTokens(ModeLight))
			Shell(c, ShellProps{
				InspectorOpenFn: open.Get,
				Rail: func() {
					NavRail(c, NavRailProps{
						HideBrand: true,
						ActiveID:  "store",
						Items:     []NavRailItem{{ID: "store", Label: "Store", Icon: IconStore}},
					})
				},
				Main: func() {
					ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Label("main-probe").Children(func() {
						ui.Text("主区")
					})
				},
				Inspector: func() {
					InspectorPanel(c, InspectorPanelProps{
						Title:    "项目详情",
						Subtitle: "v2.0.0",
						OpenFn:   open.Get,
						OnClose:  func() { closeClicks++; open.Set(false) },
						Body: func() {
							KeyValue(c, "许可证", "MIT")
						},
					}).Key("insp-detail")
				},
			})
		}, 1280, 720)
		tt.Frame()

		closedMain, ok := tt.Find("main-probe")
		if !ok {
			t.Fatal("could not find main-probe when inspector closed")
		}

		// Slide inspector open: verify smooth mid-animation interpolation.
		open.Set(true)
		tt.Frame()
		if !(tt.Animating() || tt.FrameRequested()) {
			t.Fatal("expected pending animation frames when opening InspectorPanel")
		}

		tt.Advance(90 * time.Millisecond)
		tt.Frame()
		midMain, _ := tt.Find("main-probe")
		if !(midMain.W < closedMain.W-5 && midMain.W > closedMain.W-InspectorWidth) {
			t.Errorf("mid-open main width = %.1f, want strictly between %.1f and %.1f",
				midMain.W, closedMain.W-InspectorWidth, closedMain.W-5)
		}

		// Settle fully open: close button is interactive and main stage narrowed by InspectorWidth + gap.
		tt.Advance(550 * time.Millisecond)
		tt.Frame()
		openMain, _ := tt.Find("main-probe")
		wantDelta := InspectorWidth + Space(2)
		if diff := (closedMain.W - openMain.W) - wantDelta; diff < -2 || diff > 2 {
			t.Errorf("open inspector main width delta = %.1f, want ~%.1f", closedMain.W-openMain.W, wantDelta)
		}

		// Clicking close button triggers smooth slide-out.
		if err := tt.Click("关闭检查器"); err != nil {
			t.Fatalf("click close inspector once settled: %v", err)
		}
		tt.Frame()
		if open.Peek() || closeClicks != 1 {
			t.Fatalf("close click did not close inspector: open=%v clicks=%d", open.Peek(), closeClicks)
		}

		tt.Advance(90 * time.Millisecond)
		tt.Frame()
		closingMain, _ := tt.Find("main-probe")
		if !(closingMain.W > openMain.W+5 && closingMain.W < closedMain.W-5) {
			t.Errorf("mid-close main width = %.1f, want strictly between %.1f and %.1f",
				closingMain.W, openMain.W+5, closedMain.W-5)
		}

		tt.Advance(550 * time.Millisecond)
		tt.Frame()
		finalMain, _ := tt.Find("main-probe")
		if diff := finalMain.W - closedMain.W; diff < -1 || diff > 1 {
			t.Errorf("after slide-out main width = %.1f, want %.1f", finalMain.W, closedMain.W)
		}
	})

	t.Run("standalone", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			c := ui.Current()
			ApplyTheme(c, EmeraldTokens(ModeDark))
			ui.Row().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
				ui.Box().Style(style.Of(style.Grow(1), style.Height(style.Fill))).Label("standalone-main")
				InspectorPanel(c, InspectorPanelProps{
					Title:  "独立检查器",
					OpenFn: open.Get,
					Body:   func() { ui.Text("内容") },
				}).Key("standalone-insp")
			})
		}, 900, 600)
		tt.Frame()

		openMain, _ := tt.Find("standalone-main")
		open.Set(false)
		tt.Frame()
		tt.Advance(90 * time.Millisecond)
		tt.Frame()
		midMain, _ := tt.Find("standalone-main")
		if !(midMain.W > openMain.W+5 && midMain.W < 900-5) {
			t.Errorf("standalone mid-close main width = %.1f, want between %.1f and 895", midMain.W, openMain.W+5)
		}
		tt.Advance(550 * time.Millisecond)
		tt.Frame()
		closedMain, _ := tt.Find("standalone-main")
		if closedMain.W < 898 {
			t.Errorf("standalone closed main width = %.1f, want ~900", closedMain.W)
		}
	})
}

func TestNavRailAndSegmentedTabsMatchTransitions(t *testing.T) {
	section := "store"
	modeTab := 0
	vibTab := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Row().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(3)), style.Gap(Space(4)))).Children(func() {
			NavRail(c, NavRailProps{
				HideBrand: true,
				ActiveID:  section,
				Items: []NavRailItem{
					{ID: "store", Label: "Store", Icon: IconStore},
					{ID: "dev", Label: "Dev", Icon: IconCode},
					{ID: "daily", Label: "Daily", Icon: IconCompass},
				},
				OnSelect: func(id string) { section = id },
			})
			ui.Column().Style(style.Of(style.Grow(1), style.Gap(Space(3)))).Children(func() {
				SegmentedTabsControlled(c, modeTab, []string{"浅色 Light", "深色 Dark"}, func(i int) {
					modeTab = i
				}).Key("mode-tabs")
				SegmentedTabsControlled(c, vibTab, []string{"亚克力模糊", "云母", "不透明"}, func(i int) {
					vibTab = i
				}).Key("vib-tabs")
			})
		})
	}, 800, 400)
	tt.Frame()

	// Switch NavRail active item -> Match pill glides smoothly across multiple frames.
	if err := tt.Click("Daily"); err != nil {
		t.Fatalf("click Daily: %v", err)
	}
	tt.Frame()
	if section != "daily" {
		t.Fatalf("section = %q, want daily", section)
	}
	if !(tt.Animating() || tt.FrameRequested()) {
		t.Errorf("expected Match glide animation frames on NavRail switch")
	}
	for _, dt := range []time.Duration{20 * time.Millisecond, 60 * time.Millisecond, 120 * time.Millisecond, 300 * time.Millisecond} {
		tt.Advance(dt)
		tt.Frame()
	}

	// Switch both independent SegmentedTabs controls and advance through spring glide.
	if err := tt.Click("深色 Dark"); err != nil {
		t.Fatalf("click mode tab: %v", err)
	}
	tt.Frame()
	if modeTab != 1 {
		t.Fatalf("modeTab = %d, want 1", modeTab)
	}
	if !(tt.Animating() || tt.FrameRequested()) {
		t.Errorf("expected Match glide animation frames on SegmentedTabs switch")
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if err := tt.Click("不透明"); err != nil {
		t.Fatalf("click vibrancy tab: %v", err)
	}
	tt.Frame()
	if vibTab != 2 {
		t.Fatalf("vibTab = %d, want 2", vibTab)
	}
	for _, dt := range []time.Duration{30 * time.Millisecond, 90 * time.Millisecond, 350 * time.Millisecond} {
		tt.Advance(dt)
		tt.Frame()
	}
}

func TestStageTransitionSmoothSwitch(t *testing.T) {
	stageKey := ui.NewSignal("store/featured")
	clicks := map[string]int{}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
			ui.DynamicOn(stageKey.Get, func(key string) {
				HeaderBar(c, HeaderBarProps{
					Title:    "Stage " + key,
					Subtitle: "Smooth content crossfade",
				})
				StageTransition(c, key, func() {
					ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
						Button(c, "Action "+key, ButtonPrimary, func() {
							clicks[key]++
						})
					})
				})
			})
		})
	}, 900, 560)
	tt.Frame()

	for _, next := range []string{"store/whiteboard", "dev/overview", "daily/feed", "store/featured"} {
		stageKey.Set(next)
		tt.Frame()
		if !(tt.Animating() || tt.FrameRequested()) {
			t.Errorf("StageTransition(%q) did not schedule animation frames", next)
		}
		// New stage content must be immediately clickable without waiting for exit ghost.
		if err := tt.Click("Action " + next); err != nil {
			t.Fatalf("click inside newly entered stage %q: %v", next, err)
		}
		tt.Frame()
		if clicks[next] != 1 {
			t.Errorf("clicks[%q] = %d, want 1", next, clicks[next])
		}
		// Step through enter + exit animation frames cleanly with zero panics.
		for _, dt := range []time.Duration{25 * time.Millisecond, 75 * time.Millisecond, 150 * time.Millisecond, 300 * time.Millisecond} {
			tt.Advance(dt)
			tt.Frame()
		}
	}
}

func TestMicroInteractionsHoverPressAndDarkModeSettle(t *testing.T) {
	dark := ui.NewSignal(false)
	likes := ui.NewSignal(12)
	liked := ui.NewSignal(false)
	activeTag := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		c := ui.Current()
		type microState struct {
			dark      bool
			likes     int
			liked     bool
			activeTag bool
		}
		ui.DynamicOn(func() microState {
			return microState{dark.Get(), likes.Get(), liked.Get(), activeTag.Get()}
		}, func(st microState) {
			mode := ModeLight
			if st.dark {
				mode = ModeDark
			}
			curLikes := st.likes
			curLiked := st.liked
			curActiveTag := st.activeTag
			ApplyTheme(c, EmeraldTokens(mode))
			Shell(c, ShellProps{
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
							{Title: "分类", Items: []SubSidebarItem{{ID: "all", Label: "全部", Count: curLikes}}},
						},
					})
				},
				Main: func() {
					ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)), style.Gap(Space(3)))).Children(func() {
						ui.Row().Style(style.Of(style.Gap(Space(2)))).Children(func() {
							Button(c, "主操作", ButtonPrimary, func() {})
							IconButton(c, IconSettings, "图标按钮", func() {})
							TagPill(c, "#翡翠绿", curActiveTag, func() { activeTag.Set(!activeTag.Peek()) })
						})
						StoreCard(c, StoreCardProps{
							ID:          "card-1",
							Title:       "交互测试卡片",
							Description: "验证悬停抬起与 Oklab 颜色过渡。",
							ActionLabel: "安装",
							OnSelect:    func() {},
							OnAction:    func() {},
						})
						FeedCard(c, FeedCardProps{
							ID:          "feed-1",
							Title:       "社区动态卡片",
							CoverHeight: 110,
							AuthorName:  "林老师",
							Likes:       curLikes,
							Liked:       curLiked,
							OnOpen:      func() {},
							OnLike: func() {
								liked.Set(!liked.Peek())
								likes.Set(likes.Peek() + 1)
							},
						})
					})
				},
			})
		})
	}, 1280, 760)
	tt.Frame()

	// Exercise hover & press micro-interactions on Button, StoreCard, TagPill, FeedCard Like.
	for _, target := range []string{"主操作", "交互测试卡片", "#翡翠绿", "点赞 社区动态卡片"} {
		rect, ok := tt.Find(target)
		if !ok {
			t.Fatalf("could not find %q", target)
		}
		cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
		pt := ui.Point{X: cx, Y: cy}
		tt.MoveTo(pt)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		tt.Press(pt, 0)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
	}
	if !liked.Peek() || likes.Peek() != 13 || !activeTag.Peek() {
		t.Errorf("post-interaction state: liked=%v likes=%d activeTag=%v", liked.Peek(), likes.Peek(), activeTag.Peek())
	}

	// Verify Light -> Dark Oklab color transition settles cleanly to exact #141417 / #09090b within 250ms.
	dark.Set(true)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	img := tt.Image()
	sidePx := img.RGBAAt(180, 680)
	if sidePx.R != 0x14 || sidePx.G != 0x14 || sidePx.B != 0x17 {
		t.Errorf("dark SubSidebar pixel after 250ms = %+v, want #141417", sidePx)
	}
}

func TestActivePillsPaintBehindForegroundContent(t *testing.T) {
	tab := 0
	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		Shell(c, ShellProps{
			Rail: func() {
				NavRail(c, NavRailProps{
					HideBrand: true,
					ActiveID:  "store",
					Items: []NavRailItem{
						{ID: "store", Label: "Store", Icon: IconStore},
						{ID: "dev", Label: "Dev", Icon: IconCode},
					},
				})
			},
			Sidebar: func() {
				SubSidebar(c, SubSidebarProps{
					Title:    "目录",
					ActiveID: "all",
					Groups: []SubSidebarGroup{
						{
							Title: "分类",
							Items: []SubSidebarItem{
								{ID: "all", Label: "全部精选", Icon: IconSparkles, Count: 87},
							},
						},
					},
				})
			},
			Main: func() {
				ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
					SegmentedTabs(c, &tab, "浅色 Light", "深色 Dark")
				})
			},
		})
	}, 900, 400)
	tt.Frame()
	img := tt.Image()

	// 1. Active NavRail icon (#047857) must paint above #ecfdf5 pill (dark emerald ink pixels present).
	railRect, ok := tt.Find("Store")
	if !ok {
		t.Fatal("could not find active NavRail Store button")
	}
	railInk := 0
	for y := int(railRect.Y) + 4; y < int(railRect.Y+railRect.H)-4; y++ {
		for x := int(railRect.X) + 4; x < int(railRect.X+railRect.W)-4; x++ {
			px := img.RGBAAt(x, y)
			if px.R < 150 && px.G < 180 {
				railInk++
			}
		}
	}
	if railInk == 0 {
		t.Errorf("active NavRail icon appears hidden beneath active pill in rect %+v", railRect)
	}

	// 2. Active SubSidebar NavRow text ("全部精选") must paint above #ecfdf5 pill.
	rowRect, ok := tt.Find("全部精选")
	if !ok {
		t.Fatal("could not find active SubSidebar row 全部精选")
	}
	rowInk := 0
	for y := int(rowRect.Y); y < int(rowRect.Y+rowRect.H); y++ {
		for x := int(rowRect.X); x < int(rowRect.X+rowRect.W); x++ {
			px := img.RGBAAt(x, y)
			if px.R < 150 && px.G < 180 {
				rowInk++
			}
		}
	}
	if rowInk == 0 {
		t.Errorf("active SubSidebar NavRow text appears hidden beneath active pill in rect %+v", rowRect)
	}

	// 3. Active SegmentedTabs label (#ffffff white text) must paint above #10b981 emerald thumb.
	tabRect, ok := tt.Find("浅色 Light")
	if !ok {
		t.Fatal("could not find active SegmentedTabs label 浅色 Light")
	}
	tabWhite := 0
	for y := int(tabRect.Y); y < int(tabRect.Y+tabRect.H); y++ {
		for x := int(tabRect.X); x < int(tabRect.X+tabRect.W); x++ {
			px := img.RGBAAt(x, y)
			if px.R > 160 && px.G > 200 && px.B > 170 {
				tabWhite++
			}
		}
	}
	if tabWhite == 0 {
		t.Errorf("active SegmentedTabs label appears hidden beneath active emerald thumb in rect %+v", tabRect)
	}
}

package tinadecui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStageLayerTransitionAndFocusStageView(t *testing.T) {
	focusOpen := ui.NewSignal(false)
	drawerSwitched := 0
	backClicks := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Background(CurrentTokens(c).Canvas))).Children(func() {
			ui.DynamicOn(focusOpen.Get, func(isOpen bool) {
				StageLayerTransition(c, isOpen, "detail-1",
					func() {
						ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(Space(4)))).Children(func() {
							Button(c, "打开详情", ButtonPrimary, func() { focusOpen.Set(true) }).Key("open-detail")
						})
					},
					func() {
						FocusStageView(c, FocusStageViewProps{
							Title:            "ClassIsland",
							Subtitle:         "v2.0.0",
							BackLabel:        "返回",
							OnBack:           func() { backClicks++; focusOpen.Set(false) },
							OnSwitchToDrawer: func() { drawerSwitched++ },
							MaxContentWidth:  760,
							Body: func() {
								ui.Text("聚焦大岛详情内容")
							},
						}).Key("focus-card")
					},
				).Key("stage-layer")
			})
		})
	}, 1100, 720)
	tt.Frame()

	// Base stage visible initially; Focus card absent.
	if !tt.HasText("打开详情") {
		t.Fatal("base stage button missing initially")
	}
	if tt.HasText("聚焦大岛详情内容") {
		t.Fatal("focus content should not render while closed")
	}

	// Push Focus Layer: triggers transition frames and reveals Large Island Card.
	if err := tt.Click("打开详情"); err != nil {
		t.Fatalf("click open detail: %v", err)
	}
	tt.Frame()
	if !focusOpen.Peek() {
		t.Fatal("focusOpen did not become true")
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("聚焦大岛详情内容") {
		t.Fatal("focus content missing after push")
	}

	// Switch-to-drawer icon button fires callback.
	if err := tt.Click("切换为侧边分栏"); err != nil {
		t.Fatalf("click switch to drawer: %v", err)
	}
	tt.Frame()
	if drawerSwitched != 1 {
		t.Fatalf("drawerSwitched = %d, want 1", drawerSwitched)
	}

	// Back button pops Focus Layer and restores base stage cleanly.
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("click back: %v", err)
	}
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if focusOpen.Peek() || backClicks != 1 {
		t.Fatalf("back button failed: focusOpen=%v backClicks=%d", focusOpen.Peek(), backClicks)
	}
	if !tt.HasText("打开详情") {
		t.Fatal("base stage did not return after Back")
	}
}

func TestFocusPairedIslandViewNavigation(t *testing.T) {
	active := ui.NewSignal("appearance")
	backClicks := 0
	drawerClicks := 0

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, EmeraldTokens(ModeLight))
		ui.Box().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Background(CurrentTokens(c).Canvas))).Children(func() {
			ui.DynamicOn(active.Get, func(cur string) {
				FocusPairedIslandView(c, FocusPairedIslandProps{
					NavTitle: "应用设置",
					ActiveID: cur,
					OnSelect: func(id string) { active.Set(id) },
					Groups: []SubSidebarGroup{
						{
							Title: "偏好设置",
							Items: []SubSidebarItem{
								{ID: "appearance", Label: "外观与体验", Icon: IconPalette},
								{ID: "layout", Label: "界面与布局", Icon: IconSidebar},
							},
						},
					},
					ContentTitle:     cur,
					OnBack:           func() { backClicks++ },
					OnSwitchToDrawer: func() { drawerClicks++ },
					Body: func() {
						ui.Text("当前分区: " + cur)
					},
				}).Key("paired-settings")
			})
		})
	}, 1100, 720)
	tt.Frame()

	if !tt.HasText("当前分区: appearance") {
		t.Fatal("initial paired island body missing")
	}
	if err := tt.Click("界面与布局"); err != nil {
		t.Fatalf("click layout nav: %v", err)
	}
	tt.Frame()
	if active.Peek() != "layout" || !tt.HasText("当前分区: layout") {
		t.Fatalf("paired island nav did not switch: active=%q", active.Peek())
	}
	if err := tt.Click("切换为侧边分栏"); err != nil {
		t.Fatalf("click switch to drawer: %v", err)
	}
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("click back: %v", err)
	}
	tt.Frame()
	if drawerClicks != 1 || backClicks != 1 {
		t.Fatalf("callbacks = (drawer=%d, back=%d), want (1, 1)", drawerClicks, backClicks)
	}
}

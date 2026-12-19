package tinadecui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSurfaceMaterialModesAndParsing(t *testing.T) {
	if got := ParseSurfaceMaterial(""); got != SurfaceMaterialNone {
		t.Fatalf("ParseSurfaceMaterial empty = %v, want None", got)
	}
	if got := ParseSurfaceMaterial("frosted"); got != SurfaceMaterialFrosted {
		t.Fatalf("ParseSurfaceMaterial frosted = %v, want Frosted", got)
	}
	if got := ParseSurfaceMaterial("liquid_glass"); got != SurfaceMaterialLiquidGlass {
		t.Fatalf("ParseSurfaceMaterial liquid_glass = %v, want LiquidGlass", got)
	}

	tokNone := EmeraldTokens(ModeLight)
	if tokNone.SurfaceMaterial != SurfaceMaterialNone {
		t.Fatalf("default SurfaceMaterial = %v, want None", tokNone.SurfaceMaterial)
	}
	for _, role := range []SurfaceRole{SurfaceChrome, SurfaceHeader, SurfaceCard, SurfaceFloating} {
		if m := MaterialFor(tokNone, role); m != nil {
			t.Fatalf("MaterialFor(None, %v) = %v, want nil", role, m)
		}
	}

	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, sm := range []SurfaceMaterial{SurfaceMaterialFrosted, SurfaceMaterialLiquidGlass} {
			tok := EmeraldTokens(mode).WithSurfaceMaterial(sm)
			for _, role := range []SurfaceRole{SurfaceChrome, SurfaceHeader, SurfaceCard, SurfaceFloating} {
				if m := MaterialFor(tok, role); m == nil {
					t.Fatalf("MaterialFor(mode=%v, sm=%v, role=%v) = nil, want non-nil", mode, sm, role)
				}
			}
		}
	}
}

func TestSurfaceMaterialRendersCleanlyInShell(t *testing.T) {
	for _, mode := range []Mode{ModeLight, ModeDark} {
		for _, sm := range AllSurfaceMaterials {
			tok := EmeraldTokensWithVibrancy(mode, true).WithSurfaceMaterial(sm)
			tt := ui.NewTester(func() {
				c := ui.Current()
				ApplyTheme(c, tok)
				Shell(c, ShellProps{
					Translucent: true,
					Rail: func() {
						NavRail(c, NavRailProps{
							HideBrand: true,
							ActiveID:  "store",
							Items: []NavRailItem{
								{ID: "store", Label: "Store", Icon: IconStore},
							},
						})
					},
					Sidebar: func() {
						SubSidebar(c, SubSidebarProps{
							Title:    "分类",
							ActiveID: "all",
							Groups: []SubSidebarGroup{
								{Items: []SubSidebarItem{{ID: "all", Label: "全部", Icon: IconSparkles}}},
							},
						})
					},
					Main: func() {
						HeaderBar(c, HeaderBarProps{Title: "探索"})
						SectionCard(c, "材质预览", sm.Label(), nil, func() {
							ui.Text("内容")
						})
					},
					InspectorOpen: true,
					Inspector: func() {
						InspectorPanel(c, InspectorPanelProps{
							Title: "详情",
							Open:  true,
							Body:  func() { ui.Text("侧栏详情") },
						})
					},
				})
			}, 1200, 760)
			tt.SetVibrancy(true)
			tt.Frame()
			if !tt.HasText("材质预览") || !tt.HasText("详情") {
				t.Fatalf("mode=%v sm=%v failed to render shell content", mode, sm)
			}
		}
	}
}

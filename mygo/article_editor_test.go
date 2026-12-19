package tinadecui_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	tinadecui "github.com/Tinadec/TinadecUI/mygo"
)

func TestComputeArticleMetricsBilingual(t *testing.T) {
	md := "# ClassIsland 实测\n\n让每一块班级大屏都有 **Smart** 灵动体验。\n\n![封面](story:feature-classisland/cover.png)\n"
	m := tinadecui.ComputeArticleMetrics(md)
	if m.Words < 15 {
		t.Fatalf("Words = %d, expected >= 15 for bilingual content", m.Words)
	}
	if m.Images != 1 {
		t.Fatalf("Images = %d, want 1", m.Images)
	}
	if m.ReadMinutes != 1 {
		t.Fatalf("ReadMinutes = %d, want 1", m.ReadMinutes)
	}
	status := tinadecui.FormatArticleMetricsStatus(m)
	if !strings.Contains(status, "字") || !strings.Contains(status, "1 张图片") {
		t.Fatalf("unexpected formatted status: %q", status)
	}
}

func TestHydrateMarkdownAttachmentsAndInsertHelpers(t *testing.T) {
	md := "# 标题\n\n![实景截图](story:feature-classisland/demo1.png)\n\n正文内容。"
	hydrated := tinadecui.HydrateMarkdownAttachments(md, nil)
	outMD := hydrated.Markdown()
	if !strings.Contains(outMD, "![实景截图](story:feature-classisland/demo1.png)") {
		t.Fatalf("round-trip markdown lost image attachment: %q", outMD)
	}

	doc := richtext.NewDocument(richtext.NewText("第一段"))
	tinadecui.InsertBlockImage(doc, "课堂实拍", "banner:classisland-classisland", nil)
	if !strings.Contains(doc.Text().Markdown(), "![课堂实拍](banner:classisland-classisland)") {
		t.Fatalf("InsertBlockImage did not serialize image: %q", doc.Text().Markdown())
	}

	tinadecui.InsertMarkdownTable(doc)
	if !strings.Contains(doc.Text().Markdown(), "| 特性 | 说明 | 状态 |") {
		t.Fatalf("InsertMarkdownTable did not insert GFM table: %q", doc.Text().Markdown())
	}
}

func TestRichArticleToolbarFormatsDocumentAndKeepsFocus(t *testing.T) {
	doc := richtext.NewDocument(richtext.NewText("Hello World"))
	doc.SetSelection(0, 5)
	linkOpen := false
	linkURL := ""
	copied := false
	insertedImg := false

	tt := ui.NewTester(func() {
		c := ui.Current()
		tok := tinadecui.TokensFor(tinadecui.ModeLight, tinadecui.AccentEmerald)
		tinadecui.ApplyTheme(c, tok)
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Gap(8))).Children(func() {
			ui.DynamicOn(doc.Version, func(uint64) {
				tinadecui.RichArticleToolbar(c, doc, tinadecui.RichArticleToolbarProps{
					LinkOpen: &linkOpen,
					LinkURL:  &linkURL,
					OnOpenLink: func() {
						linkURL = doc.Formatting().Link
						linkOpen = true
					},
					OnInsertImage: func() { insertedImg = true },
					OnCopyMarkdown: func() {
						copied = true
					},
				})
			})
			richtext.Editor(doc, richtext.EditorOptions{
				Label: "正文编辑器",
				Theme: tinadecui.RichtextTheme(tok),
			}).Key("editor").Style(style.Of(style.Grow(1)))
		})
	}, 960, 540)
	tt.Frame()

	if err := tt.Click("粗体"); err != nil {
		t.Fatalf("click bold: %v", err)
	}
	if doc.Formatting().Bold != richtext.FormatOn {
		t.Fatalf("expected Bold FormatOn after toolbar click, got %v", doc.Formatting().Bold)
	}
	if !strings.Contains(doc.Text().Markdown(), "**Hello**") {
		t.Fatalf("expected bold markdown, got %q", doc.Text().Markdown())
	}

	if err := tt.Click("H2"); err != nil {
		t.Fatalf("click H2: %v", err)
	}
	if doc.Formatting().Paragraph.Heading != 2 {
		t.Fatalf("expected Heading 2, got %d", doc.Formatting().Paragraph.Heading)
	}

	if err := tt.Click("撤销"); err != nil {
		t.Fatalf("click undo: %v", err)
	}
	if doc.Formatting().Paragraph.Heading != 0 {
		t.Fatalf("expected undo to restore heading 0, got %d", doc.Formatting().Paragraph.Heading)
	}

	if err := tt.Click("插入图片"); err != nil {
		t.Fatalf("click insert image: %v", err)
	}
	if !insertedImg {
		t.Fatal("expected OnInsertImage callback to fire")
	}

	if err := tt.Click("复制 Markdown"); err != nil {
		t.Fatalf("click copy markdown: %v", err)
	}
	if !copied {
		t.Fatal("expected OnCopyMarkdown callback to fire")
	}
}

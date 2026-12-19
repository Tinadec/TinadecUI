package tinadecui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"
)

// ArticleMetrics summarizes word/character count, paragraph count, image count,
// and estimated reading time for a Markdown article.
type ArticleMetrics struct {
	Words       int // CJK runes + Latin/alphanumeric words
	Chars       int // non-whitespace runes
	Paragraphs  int
	Images      int
	ReadMinutes int
}

// ComputeArticleMetrics computes accurate bilingual (Chinese + English) article
// metrics from raw Markdown source.
func ComputeArticleMetrics(source string) ArticleMetrics {
	raw := strings.ReplaceAll(source, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	imgCount := 0
	for i := 0; i+1 < len(raw); i++ {
		if raw[i] == '!' && raw[i+1] == '[' {
			if _, _, nextIdx, ok := parseBracketLink(raw, i+1); ok {
				imgCount++
				i = nextIdx - 1
			}
		}
	}

	plain := StripMarkdown(raw)
	words := 0
	chars := 0
	inWord := false
	for _, r := range plain {
		if unicode.IsSpace(r) {
			inWord = false
			continue
		}
		chars++
		if isCJK(r) {
			words++
			inWord = false
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				words++
				inWord = true
			}
		} else {
			inWord = false
		}
	}

	paras := 0
	for _, blk := range ParseMarkdownBlocks(raw) {
		if blk.Kind != MarkdownDivider {
			paras++
		}
	}

	readMin := 0
	if words > 0 {
		// ~300 CJK chars/words per minute for comfortable reading
		readMin = max(1, (words+299)/300)
	}
	return ArticleMetrics{
		Words:       words,
		Chars:       chars,
		Paragraphs:  paras,
		Images:      imgCount,
		ReadMinutes: readMin,
	}
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0x3040 && r <= 0x30FF) ||
		(r >= 0xAC00 && r <= 0xD7AF)
}

// RichtextTheme adapts TinadecUI Tokens to a MyGo native richtext.Theme so the
// rich article editor matches Monochrome Zinc / AccentEmerald, light/dark mode,
// and continuous font scaling.
func RichtextTheme(t Tokens) *richtext.Theme {
	accentInk := t.AccentInk()
	codeBG := t.Raised
	if t.Mode.IsDark() {
		codeBG = t.TextPrimary.Alpha(0.08)
	}
	th := &richtext.Theme{
		Text:                  t.TextPrimary,
		Muted:                 t.TextMuted,
		Link:                  accentInk,
		Caret:                 t.Accent,
		Selection:             t.Accent.Alpha(0.22),
		CodeFont:              "monospace",
		CodeSize:              0.90,
		Code:                  t.TextPrimary,
		CodeBackground:        codeBG,
		CodeBlockBackground:   codeBG,
		CodeBlockRadius:       0.45,
		CodeBlockPadding:      [2]float32{0.9, 0.65},
		TableHeaderWeight:     600,
		TableBorder:           t.BorderDefault,
		TableHeaderBackground: codeBG,
		TableCellPadding:      [2]float32{0.65, 0.45},
		TableSpacing:          0.7,
		ParagraphSpacing:      0.55,
		Indent:                1.65,
		Marker:                accentInk,
		Checkbox:              t.Accent,
		Checkmark:             t.AccentText,
		QuoteBar:              t.Accent,
		QuoteText:             t.TextSecondary,
		QuoteBarWidth:         3,
		Padding:               [2]float32{0, 0},
	}
	sizes := [6]float32{1.75, 1.42, 1.2, 1.08, 1.0, 0.92}
	weights := [6]int{700, 700, 600, 600, 600, 600}
	for i := range th.Headings {
		th.Headings[i] = richtext.HeadingStyle{
			Size:       sizes[i],
			Weight:     weights[i],
			Color:      t.TextPrimary,
			Top:        0.7,
			Bottom:     0.28,
			LineHeight: 1.32,
		}
	}
	return th
}

// MarkdownTheme adapts TinadecUI Tokens to a MyGo native markdown.Theme for
// synchronized live preview and Daily article reading views.
func MarkdownTheme(t Tokens) *markdown.Theme {
	accentInk := t.AccentInk()
	codeBG := t.Raised
	if t.Mode.IsDark() {
		codeBG = t.TextPrimary.Alpha(0.07)
	}
	th := &markdown.Theme{
		FontSize:            t.Type.Body,
		LineHeight:          1.68,
		CodeFont:            "monospace",
		CodeLineHeight:      1.5,
		Text:                t.TextPrimary,
		Muted:               t.TextMuted,
		Link:                accentInk,
		Strong:              t.TextPrimary,
		StrongWeight:        700,
		Code:                t.TextPrimary,
		CodeBackground:      codeBG,
		CodeSize:            0.90,
		InlineCodeSize:      0.90,
		BlockSpacing:        0.85,
		ItemSpacing:         0.32,
		ListIndent:          1.65,
		QuoteBar:            t.Accent,
		QuoteText:           t.TextSecondary,
		QuoteBarWidth:       3,
		Rule:                t.BorderDefault,
		CodeBlockBackground: codeBG,
		CodeBlockBorder:     t.BorderDefault,
		CodeBlockRadius:     RadiusControlMD,
		CodeBlockPadding:    0.85,
		TableBorder:         t.BorderDefault,
		TableHeader:         codeBG,
		TableCellPadding:    [2]float32{0.65, 0.45},
		TableMaxColumn:      24,
		Checkbox:            t.Accent,
	}
	sizes := [6]float32{1.72, 1.40, 1.18, 1.06, 1.0, 0.92}
	weights := [6]style.Weight{700, 700, 600, 600, 600, 600}
	for i := range th.Headings {
		th.Headings[i] = markdown.HeadingStyle{
			Size:   sizes[i],
			Weight: weights[i],
			Color:  t.TextPrimary,
			Top:    1.25,
			Bottom: 0.45,
		}
	}
	return th
}

// MakeImageAttachment creates a rich block-capable image attachment for
// richtext.Document that renders a crisp preview card with caption inside the
// editor while serializing cleanly to ![name](url) in Markdown.
func MakeImageAttachment(name, url string, resolve func(url string) ui.ImageSource) *richtext.Attachment {
	caption := strings.TrimSpace(name)
	if caption == "" {
		caption = "文章配图"
	}
	cleanURL := strings.TrimSpace(url)
	var img ui.ImageSource
	if resolve != nil && cleanURL != "" {
		img = resolve(cleanURL)
	}
	return &richtext.Attachment{
		Name:   caption,
		URL:    cleanURL,
		Image:  img,
		Width:  640,
		Height: 248,
		Element: func(width float32) ui.Element {
			t := CurrentTokens(ui.Current())
			curImg := img
			if curImg == nil && resolve != nil && cleanURL != "" {
				curImg = resolve(cleanURL)
			}
			return ui.Column().Style(
				style.Width(width),
				style.Padding(Space(2)),
				style.Gap(Space(2)),
				style.Radius(RadiusCard),
				style.Background(t.Raised),
			).Children(func() {
				if curImg != nil {
					ui.Box().Style(
						style.Width(style.Fill),
						style.Height(210),
						style.Radius(RadiusControlMD),
						style.Overflow(style.Clip),
						style.Background(style.Hex("#090b10")),
					).Children(func() {
						ui.Image(func() ui.ImageSource { return curImg }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
					})
				} else {
					ui.Row().Style(
						style.Width(style.Fill),
						style.Height(72),
						style.Padding(Space(3)),
						style.Gap(Space(2)),
						style.Radius(RadiusControlMD),
						style.Background(t.Panel),
						style.Align(style.Center),
					).Children(func() {
						ui.Icon(IconImage).Style(style.Size(18), style.TextColor(t.TextMuted))
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(caption).Style(
								style.FontSize(t.Type.Compact),
								style.FontWeight(500),
								style.TextColor(t.TextPrimary),
								style.MaxLines(1),
							)
							ui.Text(cleanURL).Style(
								style.FontSize(t.Type.Meta),
								style.TextColor(t.TextMuted),
								style.MaxLines(1),
							)
						})
					})
				}
				ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(0, Space(1)),
					style.Gap(Space(2)),
					style.Align(style.Center),
				).Children(func() {
					ui.Icon(IconImage).Style(style.Size(13), style.TextColor(t.TextMuted), style.Shrink(0))
					ui.Text(caption).Style(
						style.FontSize(t.Type.Meta),
						style.TextColor(t.TextSecondary),
						style.Grow(1),
						style.MinWidth(0),
						style.MaxLines(1),
					)
				})
			})
		},
	}
}

// HydrateMarkdownAttachments parses Markdown into richtext.Text and upgrades
// every image attachment (![alt](url)) with a rich visual block preview using
// resolve so images render natively inside richtext.Editor.
func HydrateMarkdownAttachments(source string, resolve func(url string) ui.ImageSource) richtext.Text {
	raw := richtext.ParseMarkdown(source)
	var paras []richtext.Paragraph
	changed := false
	for _, p := range raw.Paragraphs() {
		runs := make([]richtext.Run, len(p.Runs))
		for i, r := range p.Runs {
			if r.Attributes.Attachment != nil {
				at := r.Attributes.Attachment
				r.Attributes.Attachment = MakeImageAttachment(at.Name, at.URL, resolve)
				changed = true
			}
			runs[i] = r
		}
		paras = append(paras, richtext.Paragraph{
			Style: p.Style,
			Runs:  runs,
		})
	}
	if !changed {
		return raw
	}
	return richtext.TextOf(paras...)
}

// InsertBlockImage inserts an image as its own block paragraph at the current
// selection (adding a trailing empty paragraph so the author can keep typing).
func InsertBlockImage(doc *richtext.Document, name, url string, resolve func(url string) ui.ImageSource) {
	if doc == nil || strings.TrimSpace(url) == "" {
		return
	}
	at := MakeImageAttachment(name, url, resolve)
	block := richtext.TextOf(
		richtext.Paragraph{
			Runs: []richtext.Run{{
				Text:       string(richtext.ObjectReplacement),
				Attributes: richtext.Attributes{Attachment: at},
			}},
		},
		richtext.Paragraph{},
	)
	_, caret := doc.Selection()
	txt := doc.Text()
	ps, pe := txt.ParagraphRange(caret)
	if caret > ps && caret == pe {
		// Start the image on a fresh paragraph if currently at the end of a non-empty line.
		doc.InsertText("\n")
	}
	doc.Insert(block)
}

// InsertMarkdownTable inserts a clean starter 3-column GFM table at the caret.
func InsertMarkdownTable(doc *richtext.Document) {
	if doc == nil {
		return
	}
	tableMD := "| 特性 | 说明 | 状态 |\n| --- | --- | --- |\n| 核心亮点 | 在此处填写说明 | 已支持 |\n| 适用场景 | 班级一体机 / 课间展示 | 推荐 |\n"
	parsed := richtext.ParseMarkdown(tableMD)
	_, caret := doc.Selection()
	txt := doc.Text()
	ps, _ := txt.ParagraphRange(caret)
	if caret > ps {
		doc.InsertText("\n")
	}
	doc.Insert(parsed)
	doc.InsertText("\n")
}

// RichArticleToolbarProps configures RichArticleToolbar.
type RichArticleToolbarProps struct {
	LinkOpen       *bool
	LinkURL        *string
	OnOpenLink     func()
	OnInsertImage  func()
	OnInsertTable  func()
	OnCopyMarkdown func()
}

// RichArticleToolbar renders a Tinadec Monochrome Zinc formatting toolbar for a
// richtext.Document. All buttons use KeepFocus() so formatting actions preserve
// the editor selection and caret cleanly (mirroring MyGo Notes).
func RichArticleToolbar(c *ui.Context, doc *richtext.Document, props RichArticleToolbarProps) ui.Element {
	t := CurrentTokens(c)
	f := doc.Formatting()

	toolBtn := func(label, tip string, icon *ui.SVG, active, disabled bool, run func()) ui.Element {
		targetBG := style.Transparent
		targetFG := t.TextSecondary
		if active && !disabled {
			targetBG = t.AccentSoft
			targetFG = t.AccentInk()
		}

		btn := ui.Row().Style(
			style.MinWidth(t.ScaledHeight(26)),
			style.Height(t.ScaledHeight(26)),
			style.Padding(0, Space(1)+1),
			style.Radius(RadiusControl),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Gap(2),
			style.Background(targetBG),
			style.TextColor(targetFG),
			ui.Animate(&MotionColors),
		).KeepFocus().Role(ui.RoleButton).Label(label).Tooltip(tip)

		if disabled {
			btn.Style(style.Opacity(0.38))
		} else {
			btn.Style(style.Cursor(style.CursorPointer))
			if !active {
				btn.Style(
					style.Hover(style.Background(t.Hover), style.TextColor(t.TextPrimary)),
					style.Pressed(style.Background(t.Selected), style.TextColor(t.TextPrimary)),
				)
			}
		}

		btn.Children(func() {
			if icon != nil {
				iconSize := t.ScaledHeight(14)
				ui.Icon(icon).Style(style.Size(iconSize))
			} else {
				ui.Text(label).Style(
					style.FontSize(t.Type.Compact-0.5),
					style.FontWeight(600),
					style.SingleLine(true),
				)
			}
		})
		if !disabled && run != nil {
			btn.OnClick(run)
		}
		return btn
	}

	sep := func() {
		ui.Box().Style(
			style.Width(1),
			style.Height(16),
			style.Background(t.BorderDefault),
			style.Shrink(0),
		)
	}

	headingChoice := func(text, tip string, level int) {
		active := !f.ParagraphsMixed && f.Paragraph.Heading == level && f.Paragraph.List == richtext.NoList && !f.Paragraph.CodeBlock
		toolBtn(text, tip, nil, active, false, func() {
			if active && level > 0 {
				doc.SetHeading(0)
			} else {
				doc.SetHeading(level)
			}
		})
	}

	return ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(Space(1), Space(2)),
		style.Gap(2),
		style.Wrap(true),
		style.Align(style.Center),
		style.Radius(RadiusControlMD),
		style.Background(t.Raised),
	).Children(func() {
		// Undo / Redo
		toolBtn("撤销", "撤销 (Ctrl+Z)", IconUndo, false, !doc.CanUndo(), doc.Undo)
		toolBtn("重做", "重做 (Ctrl+Shift+Z)", IconRedo, false, !doc.CanRedo(), doc.Redo)
		sep()

		// Headings / Body
		headingChoice("正文", "正文段落", 0)
		headingChoice("H1", "一级标题 (# )", 1)
		headingChoice("H2", "二级标题 (## )", 2)
		headingChoice("H3", "三级标题 (### )", 3)
		sep()

		// Inline marks
		toolBtn("粗体", "粗体 (Ctrl+B)", IconBold, f.Bold == richtext.FormatOn, false, doc.ToggleBold)
		toolBtn("斜体", "斜体 (Ctrl+I)", IconItalic, f.Italic == richtext.FormatOn, false, doc.ToggleItalic)
		toolBtn("下划线", "下划线 (Ctrl+U)", IconUnderline, f.Underline == richtext.FormatOn, false, doc.ToggleUnderline)
		toolBtn("删除线", "删除线 (Ctrl+Shift+X)", IconStrikethrough, f.Strikethrough == richtext.FormatOn, false, doc.ToggleStrikethrough)
		toolBtn("行内代码", "行内代码 (Ctrl+E)", IconCode, f.Code == richtext.FormatOn, false, doc.ToggleCode)

		linkBtn := toolBtn("链接", "插入或编辑链接 (Ctrl+K)", IconLink, f.Link != "", false, func() {
			if props.OnOpenLink != nil {
				props.OnOpenLink()
			}
		})
		if props.LinkOpen != nil && props.LinkURL != nil {
			openSig := ui.NewSignal(*props.LinkOpen)
			urlSig := ui.NewSignal(*props.LinkURL)
			ui.Effect(func() {
				*props.LinkOpen = openSig.Get()
			})
			ui.Effect(func() {
				*props.LinkURL = urlSig.Get()
			})
			ui.Popover(linkBtn, openSig, func(panel ui.Element) {
				ui.Row().Style(style.Gap(Space(2)), style.Align(style.Center)).Children(func() {
					applyLink := func() {
						url := strings.TrimSpace(urlSig.Peek())
						*props.LinkURL = urlSig.Peek()
						doc.SetLink(url)
						*props.LinkOpen = false
						openSig.Set(false)
					}
					ui.TextInput(urlSig).
						Placeholder("https://example.com").
						OnSubmit(applyLink).
						Style(style.Width(240)).
						AutoFocus().
						Label("链接地址")
					ButtonWith(c, "应用", ButtonOptions{
						Variant: ButtonPrimary,
						Size:    SizeSM,
						OnClick: applyLink,
					})
					if f.Link != "" {
						ButtonWith(c, "移除", ButtonOptions{
							Variant: ButtonGhost,
							Size:    SizeSM,
							OnClick: func() {
								doc.SetLink("")
								*props.LinkOpen = false
								openSig.Set(false)
							},
						})
					}
				})
			})
		}
		sep()

		// Blocks: Lists, Quote, CodeBlock, Table
		toolBtn("无序列表", "无序列表 (- )", IconList, f.Paragraph.List == richtext.Bullets, false, func() {
			doc.ToggleList(richtext.Bullets)
		})
		toolBtn("有序列表", "有序列表 (1. )", IconListOrdered, f.Paragraph.List == richtext.Numbers, false, func() {
			doc.ToggleList(richtext.Numbers)
		})
		toolBtn("任务清单", "任务清单 (- [ ] )", IconCheckSquare, f.Paragraph.List == richtext.Tasks, false, func() {
			doc.ToggleList(richtext.Tasks)
		})
		toolBtn("引用块", "引用 (> )", IconQuote, f.Paragraph.Quote, false, doc.ToggleQuote)
		toolBtn("代码块", "代码块 (```)", IconTerminal, f.Paragraph.CodeBlock, false, doc.ToggleCodeBlock)
		toolBtn("插入表格", "插入 3 列 Markdown 表格", IconTable, f.Paragraph.Row != richtext.NoRow, false, func() {
			if props.OnInsertTable != nil {
				props.OnInsertTable()
			} else {
				InsertMarkdownTable(doc)
			}
		})
		sep()

		// Media & Markdown export
		if props.OnInsertImage != nil {
			toolBtn("插入图片", "插入本地图片或专题配图", IconImage, false, false, props.OnInsertImage)
		}
		if props.OnCopyMarkdown != nil {
			toolBtn("复制 Markdown", "复制文章 Markdown 源码到剪贴板", IconCopy, false, false, props.OnCopyMarkdown)
		}
	})
}

// FormatArticleMetricsStatus returns a concise Chinese status string for the
// editor footer (e.g. "128 字 · 预计阅读 1 分钟 · 2 张图片").
func FormatArticleMetricsStatus(m ArticleMetrics) string {
	parts := []string{fmt.Sprintf("%d 字", m.Words)}
	if m.ReadMinutes > 0 {
		parts = append(parts, fmt.Sprintf("预计阅读 %d 分钟", m.ReadMinutes))
	}
	if m.Paragraphs > 0 {
		parts = append(parts, fmt.Sprintf("%d 段落", m.Paragraphs))
	}
	if m.Images > 0 {
		parts = append(parts, fmt.Sprintf("%d 张图片", m.Images))
	}
	return strings.Join(parts, " · ")
}

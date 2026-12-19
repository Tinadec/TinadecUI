package tinadecui

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MarkdownBlockKind identifies a parsed Markdown block element.
type MarkdownBlockKind int

const (
	MarkdownParagraph MarkdownBlockKind = iota
	MarkdownHeading
	MarkdownBulletItem
	MarkdownNumberedItem
	MarkdownBlockquote
	MarkdownCodeBlock
	MarkdownDivider
)

// MarkdownSpan represents a styled inline text run inside a MarkdownBlock.
type MarkdownSpan struct {
	Text    string
	Bold    bool
	Italic  bool
	Strike  bool
	Code    bool
	LinkURL string
}

// MarkdownBlock is one parsed block-level element produced by ParseMarkdownBlocks.
type MarkdownBlock struct {
	Kind    MarkdownBlockKind
	Level   int    // heading level 1..6, or list nesting level 0..3
	Ordinal string // numbered list prefix such as "1."
	Lang    string // optional fenced code language
	Code    string // raw code block text for MarkdownCodeBlock
	Spans   []MarkdownSpan
}

// PlainText returns the concatenated visible text of all spans in the block.
func (b MarkdownBlock) PlainText() string {
	if b.Kind == MarkdownCodeBlock {
		return b.Code
	}
	var sb strings.Builder
	for _, s := range b.Spans {
		sb.WriteString(s.Text)
	}
	return sb.String()
}

// RichMarkdownProps configures RichMarkdown rendering.
type RichMarkdownProps struct {
	MaxBlocks   int // 0 renders all blocks
	Compact     bool
	TextColor   style.Color
	OnLinkClick func(url string)
}

var (
	mdHTMLBreakRe  = regexp.MustCompile(`(?i)<br\s*/?>`)
	mdHTMLTagRe    = regexp.MustCompile(`(?i)</?(?:p|div|span|strong|b|em|i|del|s|u|code|pre|a|img|h[1-6]|ul|ol|li|hr|table|tr|td|th|thead|tbody|details|summary|center|align|sub|sup|kbd|font|blockquote)[^>]*>`)
	mdNumberedRe   = regexp.MustCompile(`^(\d+)\.\s+(.*)$`)
	mdHeadingTrimR = regexp.MustCompile(`\s+#+\s*$`)
)

// ParseMarkdownBlocks parses a Markdown document into structured blocks and
// styled inline spans so raw syntax (##, **, *, ~~, `, [text](url)) never leaks
// onto screen.
func ParseMarkdownBlocks(source string) []MarkdownBlock {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	source = strings.ReplaceAll(source, "\r", "\n")
	source = mdHTMLBreakRe.ReplaceAllString(source, "\n")

	lines := strings.Split(source, "\n")
	var blocks []MarkdownBlock
	var paraLines []string

	flushParagraph := func() {
		if len(paraLines) == 0 {
			return
		}
		joined := strings.TrimSpace(strings.Join(paraLines, " "))
		paraLines = paraLines[:0]
		if joined == "" {
			return
		}
		spans := parseInlineMarkdown(joined)
		if hasVisibleSpanText(spans) {
			blocks = append(blocks, MarkdownBlock{
				Kind:  MarkdownParagraph,
				Spans: spans,
			})
		}
	}

	for i := 0; i < len(lines); i++ {
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)

		// Fenced code block (``` or ~~~)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			flushParagraph()
			fence := trimmed[:3]
			lang := strings.TrimSpace(trimmed[3:])
			var codeLines []string
			for i++; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
					break
				}
				codeLines = append(codeLines, lines[i])
			}
			code := strings.TrimRight(strings.Join(codeLines, "\n"), "\n")
			if strings.TrimSpace(code) != "" {
				blocks = append(blocks, MarkdownBlock{
					Kind: MarkdownCodeBlock,
					Lang: lang,
					Code: code,
				})
			}
			continue
		}

		// Blank line ends paragraph
		if trimmed == "" {
			flushParagraph()
			continue
		}

		// Horizontal rule (---, ***, ___)
		if isHorizontalRule(trimmed) {
			flushParagraph()
			blocks = append(blocks, MarkdownBlock{Kind: MarkdownDivider})
			continue
		}

		// ATX Heading (# .. ######)
		if level, headingText, ok := parseHeadingLine(trimmed); ok {
			flushParagraph()
			spans := parseInlineMarkdown(headingText)
			if hasVisibleSpanText(spans) {
				blocks = append(blocks, MarkdownBlock{
					Kind:  MarkdownHeading,
					Level: level,
					Spans: spans,
				})
			}
			continue
		}

		// Blockquote (> ...)
		if strings.HasPrefix(trimmed, ">") {
			flushParagraph()
			var quoteLines []string
			for ; i < len(lines); i++ {
				qt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(qt, ">") {
					i--
					break
				}
				body := strings.TrimSpace(strings.TrimPrefix(qt, ">"))
				if body != "" {
					quoteLines = append(quoteLines, body)
				}
			}
			if len(quoteLines) > 0 {
				spans := parseInlineMarkdown(strings.Join(quoteLines, " "))
				if hasVisibleSpanText(spans) {
					blocks = append(blocks, MarkdownBlock{
						Kind:  MarkdownBlockquote,
						Spans: spans,
					})
				}
			}
			continue
		}

		// Bullet list item (-, *, + followed by space)
		if depth, itemText, ok := parseBulletLine(raw); ok {
			flushParagraph()
			spans := parseInlineMarkdown(itemText)
			if hasVisibleSpanText(spans) {
				blocks = append(blocks, MarkdownBlock{
					Kind:  MarkdownBulletItem,
					Level: depth,
					Spans: spans,
				})
			}
			continue
		}

		// Numbered list item (1. ...)
		if depth, ordinal, itemText, ok := parseNumberedLine(raw); ok {
			flushParagraph()
			spans := parseInlineMarkdown(itemText)
			if hasVisibleSpanText(spans) {
				blocks = append(blocks, MarkdownBlock{
					Kind:    MarkdownNumberedItem,
					Level:   depth,
					Ordinal: ordinal,
					Spans:   spans,
				})
			}
			continue
		}

		// Clean stray standalone HTML badge/image lines
		cleaned := cleanInlineHTML(trimmed)
		if cleaned == "" {
			continue
		}
		paraLines = append(paraLines, cleaned)
	}
	flushParagraph()

	return blocks
}

// StripMarkdown returns clean plain text from Markdown source with all raw
// formatting syntax removed (headings, bold, italic, strikethrough, inline code,
// links, images, and HTML tags).
func StripMarkdown(source string) string {
	blocks := ParseMarkdownBlocks(source)
	var parts []string
	for _, b := range blocks {
		if b.Kind == MarkdownDivider {
			continue
		}
		txt := strings.TrimSpace(b.PlainText())
		if txt != "" {
			parts = append(parts, txt)
		}
	}
	return strings.Join(parts, "\n")
}

// RichMarkdown renders Markdown source cleanly using MyGo native typography
// and RichText spans (headings, paragraphs, bold, italic, strikethrough, inline
// code, bullet & numbered lists, blockquotes, code blocks, and clickable links).
func RichMarkdown(c *ui.Context, source string, opts ...RichMarkdownProps) ui.Element {
	t := CurrentTokens(c)
	var cfg RichMarkdownProps
	if len(opts) > 0 {
		cfg = opts[0]
	}

	baseColor := cfg.TextColor
	if baseColor.A == 0 {
		baseColor = t.TextSecondary
	}
	bodySize := t.Type.Body
	blockGap := Space(2) + 2
	if cfg.Compact {
		bodySize = t.Type.Compact
		blockGap = Space(2)
	}

	blocks := ParseMarkdownBlocks(source)
	if cfg.MaxBlocks > 0 && len(blocks) > cfg.MaxBlocks {
		blocks = blocks[:cfg.MaxBlocks]
	}

	return ui.Column().
		Style(style.Of(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Gap(blockGap),
		)).
		Children(func() {
			for i, blk := range blocks {
				blkKey := "md-blk-" + itoa(i)
				switch blk.Kind {
				case MarkdownHeading:
					renderMarkdownHeading(c, t, blk, i > 0, cfg).Key(blkKey)
				case MarkdownParagraph:
					renderMarkdownSpans(c, t, blk.Spans, bodySize, 400, 1.58, baseColor, cfg.OnLinkClick).Key(blkKey)
				case MarkdownBulletItem:
					indent := float32(blk.Level) * Space(4)
					ui.Row().
						Key(blkKey).
						Style(style.Of(
							style.Width(style.Fill),
							style.MinWidth(0),
							style.PaddingLeft(indent),
							style.Gap(Space(2)),
							style.Align(style.Start),
						)).
						Children(func() {
							ui.Text("•").Style(style.Of(
								style.FontSize(bodySize),
								style.LineHeight(1.55),
								style.FontWeight(style.Bold),
								style.TextColor(t.AccentInk()),
								style.NoShrink(true),
							))
							ui.Box().Style(style.Of(
								style.Grow(1),
								style.MinWidth(0),
							)).Children(func() {
								renderMarkdownSpans(c, t, blk.Spans, bodySize, 400, 1.55, baseColor, cfg.OnLinkClick)
							})
						})
				case MarkdownNumberedItem:
					indent := float32(blk.Level) * Space(4)
					ui.Row().
						Key(blkKey).
						Style(style.Of(
							style.Width(style.Fill),
							style.MinWidth(0),
							style.PaddingLeft(indent),
							style.Gap(Space(2)),
							style.Align(style.Start),
						)).
						Children(func() {
							ui.Text(blk.Ordinal).Style(style.Of(
								style.FontSize(bodySize),
								style.LineHeight(1.55),
								style.FontWeight(style.Semibold),
								style.TextColor(t.TextMuted),
								style.MinWidth(t.ScaledHeight(20)),
								style.NoShrink(true),
							))
							ui.Box().Style(style.Of(
								style.Grow(1),
								style.MinWidth(0),
							)).Children(func() {
								renderMarkdownSpans(c, t, blk.Spans, bodySize, 400, 1.55, baseColor, cfg.OnLinkClick)
							})
						})
				case MarkdownBlockquote:
					ui.Row().
						Key(blkKey).
						Style(style.Of(
							style.Width(style.Fill),
							style.MinWidth(0),
							style.Padding(Space(2), Space(3)),
							style.Gap(Space(3)),
							style.Radius(RadiusControl),
							style.Background(t.Raised),
						)).
						Children(func() {
							ui.Box().Style(style.Of(
								style.Width(3),
								style.Height(style.Fill),
								style.Radius(2),
								style.Background(t.Accent),
								style.NoShrink(true),
							))
							ui.Box().Style(style.Of(
								style.Grow(1),
								style.MinWidth(0),
							)).Children(func() {
								renderMarkdownSpans(c, t, blk.Spans, bodySize, 400, 1.55, t.TextSecondary, cfg.OnLinkClick)
							})
						})
				case MarkdownCodeBlock:
					ui.Box().
						Key(blkKey).
						Style(style.Of(
							style.Width(style.Fill),
							style.MinWidth(0),
							style.Padding(Space(3)),
							style.Radius(RadiusControlMD),
							style.Background(t.Raised),
						)).
						Children(func() {
							ui.Text(blk.Code).Style(style.Of(
								style.Font("monospace"),
								style.FontSize(t.Type.Compact),
								style.LineHeight(1.5),
								style.TextColor(t.TextPrimary),
							))
						})
				case MarkdownDivider:
					ui.Box().
						Key(blkKey).
						Style(style.Of(
							style.Width(style.Fill),
							style.PaddingY(Space(1)),
						)).
						Children(func() {
							Divider(c)
						})
				}
			}
		})
}

func renderMarkdownHeading(c *ui.Context, t Tokens, blk MarkdownBlock, addTopPad bool, cfg RichMarkdownProps) ui.Element {
	size := t.Type.Section
	weight := 700
	switch blk.Level {
	case 1:
		size = t.Type.Section + 4
	case 2:
		size = t.Type.Section + 2
	case 3:
		size = t.Type.Section
		weight = 600
	default:
		size = t.Type.Body + 1
		weight = 600
	}
	if cfg.Compact {
		size -= 1.5
	}
	wrapAttrs := []style.Attr{
		style.Width(style.Fill),
		style.MinWidth(0),
	}
	if addTopPad {
		wrapAttrs = append(wrapAttrs, style.PaddingTop(Space(2)))
	}
	return ui.Box().Style(wrapAttrs...).Children(func() {
		renderMarkdownSpans(c, t, blk.Spans, size, weight, 1.35, t.TextPrimary, cfg.OnLinkClick)
	})
}

func renderMarkdownSpans(c *ui.Context, t Tokens, spans []MarkdownSpan, fontSize float32, baseWeight int, lineHeight float32, baseColor style.Color, onLinkClick func(string)) ui.Element {
	hasLinks := false
	for _, s := range spans {
		if s.LinkURL != "" {
			hasLinks = true
			break
		}
	}

	baseTextStyle := style.Of(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.FontSize(fontSize),
		style.FontWeight(baseWeight),
		style.LineHeight(lineHeight),
		style.TextColor(baseColor),
	)

	if !hasLinks {
		uiSpans := make([]ui.Span, 0, len(spans))
		for _, s := range spans {
			if s.Text == "" {
				continue
			}
			uiSpans = append(uiSpans, toUISpan(t, s, fontSize, baseWeight, baseColor))
		}
		return ui.Spans(uiSpans).Style(baseTextStyle)
	}

	// Inline links rendered as interactive inline children of ui.RichText.
	return ui.RichText(func() {
		for i, s := range spans {
			if s.Text == "" {
				continue
			}
			spanKey := "mds-" + itoa(i)
			if s.LinkURL != "" {
				url := s.LinkURL
				linkAttrs := []style.Attr{
					style.TextColor(t.AccentInk()),
					style.Underline(true),
				}
				if s.Bold {
					linkAttrs = append(linkAttrs, style.FontWeight(style.Bold))
				}
				if s.Italic {
					linkAttrs = append(linkAttrs, style.Italic(true))
				}
				if onLinkClick != nil {
					linkAttrs = append(linkAttrs, style.Cursor(style.CursorPointer))
					ui.Text(s.Text).
						Key(spanKey).
						Style(linkAttrs...).
						Focusable().
						Role(ui.RoleLink).
						Label(s.Text).
						Tooltip(url).
						OnClick(func() { onLinkClick(url) })
				} else {
					ui.Link(s.Text, url).
						Key(spanKey).
						Style(linkAttrs...).
						Tooltip(url)
				}
				continue
			}
			ui.Spans([]ui.Span{toUISpan(t, s, fontSize, baseWeight, baseColor)}).Key(spanKey)
		}
	}).Style(baseTextStyle)
}

func toUISpan(t Tokens, s MarkdownSpan, fontSize float32, baseWeight int, baseColor style.Color) ui.Span {
	var attrs []style.Attr
	if s.Italic {
		attrs = append(attrs, style.Italic(true))
	}
	if s.Strike {
		attrs = append(attrs, style.Strikethrough(true))
	}
	if s.Bold {
		attrs = append(attrs, style.FontWeight(style.Bold))
		if baseColor == t.TextSecondary {
			attrs = append(attrs, style.TextColor(t.TextPrimary))
		}
	} else if baseWeight != 400 {
		attrs = append(attrs, style.FontWeight(baseWeight))
	}
	if s.Code {
		attrs = append(attrs,
			style.Font("monospace"),
			style.FontSize(max(11, fontSize*0.90)),
			style.TextColor(t.TextPrimary),
			style.Background(t.Raised),
			style.Radius(4),
			style.Padding(1, 4),
		)
	}
	return ui.Span{
		Text:  s.Text,
		Style: style.Of(attrs...),
	}
}

func parseHeadingLine(trimmed string) (int, string, bool) {
	level := 0
	for level < len(trimmed) && level < 6 && trimmed[level] == '#' {
		level++
	}
	if level == 0 || level >= len(trimmed) {
		return 0, "", false
	}
	if trimmed[level] != ' ' && trimmed[level] != '\t' {
		return 0, "", false
	}
	body := strings.TrimSpace(trimmed[level+1:])
	body = mdHeadingTrimR.ReplaceAllString(body, "")
	body = cleanInlineHTML(body)
	return level, strings.TrimSpace(body), true
}

func parseBulletLine(raw string) (int, string, bool) {
	spaces := leadingSpaces(raw)
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= 2 && (trimmed[0] == '-' || trimmed[0] == '*' || trimmed[0] == '+') && (trimmed[1] == ' ' || trimmed[1] == '\t') {
		body := strings.TrimSpace(trimmed[2:])
		// Handle GitHub task list checkboxes nicely: [x] / [ ]
		if strings.HasPrefix(body, "[x] ") || strings.HasPrefix(body, "[X] ") {
			body = "✓ " + strings.TrimSpace(body[4:])
		} else if strings.HasPrefix(body, "[ ] ") {
			body = "○ " + strings.TrimSpace(body[4:])
		}
		depth := min(3, spaces/2)
		return depth, cleanInlineHTML(body), true
	}
	return 0, "", false
}

func parseNumberedLine(raw string) (int, string, string, bool) {
	spaces := leadingSpaces(raw)
	trimmed := strings.TrimSpace(raw)
	m := mdNumberedRe.FindStringSubmatch(trimmed)
	if len(m) == 3 {
		depth := min(3, spaces/2)
		return depth, m[1] + ".", cleanInlineHTML(strings.TrimSpace(m[2])), true
	}
	return 0, "", "", false
}

func isHorizontalRule(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	var ch byte
	count := 0
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '-' && c != '*' && c != '_' {
			return false
		}
		if ch == 0 {
			ch = c
		} else if c != ch {
			return false
		}
		count++
	}
	return count >= 3
}

func leadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n++
		} else if r == '\t' {
			n += 2
		} else {
			break
		}
	}
	return n
}

func cleanInlineHTML(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	// Preserve autolinks like <https://example.com> while stripping HTML tags.
	s = mdHTMLTagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func hasVisibleSpanText(spans []MarkdownSpan) bool {
	for _, s := range spans {
		if strings.TrimSpace(s.Text) != "" {
			return true
		}
	}
	return false
}

// parseInlineMarkdown tokenizes inline Markdown formatting:
// inline `code`, ![alt](url), [label](url), <https://...>, ***bold italic***,
// **bold**, __bold__, ~~strike~~, *italic*, _italic_, and backslash escapes.
func parseInlineMarkdown(text string) []MarkdownSpan {
	text = cleanInlineHTML(text)
	var out []MarkdownSpan
	var buf strings.Builder

	flush := func() {
		if buf.Len() > 0 {
			out = append(out, MarkdownSpan{Text: buf.String()})
			buf.Reset()
		}
	}

	n := len(text)
	for i := 0; i < n; {
		// Backslash escape (\*, \`, \[, etc.)
		if text[i] == '\\' && i+1 < n && isEscapablePunct(text[i+1]) {
			buf.WriteByte(text[i+1])
			i += 2
			continue
		}

		// Inline code (`...`)
		if text[i] == '`' {
			end := strings.IndexByte(text[i+1:], '`')
			if end >= 0 {
				flush()
				codeText := text[i+1 : i+1+end]
				if codeText != "" {
					out = append(out, MarkdownSpan{Text: codeText, Code: true})
				}
				i = i + 1 + end + 1
				continue
			}
			// Stray unmatched backtick: drop silently so raw ` never leaks.
			i++
			continue
		}

		// Markdown image ![alt](url) -> omit raw syntax; keep meaningful alt text only if non-badge
		if text[i] == '!' && i+1 < n && text[i+1] == '[' {
			if alt, _, nextIdx, ok := parseBracketLink(text, i+1); ok {
				alt = strings.TrimSpace(alt)
				if alt != "" && !looksLikeBadgeAlt(alt) {
					buf.WriteString(alt)
				}
				i = nextIdx
				continue
			}
		}

		// Markdown link [label](url)
		if text[i] == '[' {
			if label, url, nextIdx, ok := parseBracketLink(text, i); ok {
				flush()
				inner := parseInlineMarkdown(label)
				if len(inner) == 0 && strings.TrimSpace(label) != "" {
					inner = []MarkdownSpan{{Text: label}}
				}
				for _, sp := range inner {
					sp.LinkURL = url
					out = append(out, sp)
				}
				i = nextIdx
				continue
			}
		}

		// Autolink <https://...> or <http://...>
		if text[i] == '<' && (strings.HasPrefix(text[i+1:], "http://") || strings.HasPrefix(text[i+1:], "https://")) {
			if end := strings.IndexByte(text[i+1:], '>'); end > 0 {
				flush()
				u := text[i+1 : i+1+end]
				out = append(out, MarkdownSpan{Text: u, LinkURL: u})
				i = i + 1 + end + 1
				continue
			}
		}

		// Bold + Italic (***text*** or ___text___)
		if strings.HasPrefix(text[i:], "***") || strings.HasPrefix(text[i:], "___") {
			delim := text[i : i+3]
			if end := strings.Index(text[i+3:], delim); end > 0 {
				flush()
				inner := parseInlineMarkdown(text[i+3 : i+3+end])
				for _, sp := range inner {
					sp.Bold = true
					sp.Italic = true
					out = append(out, sp)
				}
				i = i + 3 + end + 3
				continue
			}
			i += 3
			continue
		}

		// Bold (**text** or __text__)
		if strings.HasPrefix(text[i:], "**") || strings.HasPrefix(text[i:], "__") {
			delim := text[i : i+2]
			if end := strings.Index(text[i+2:], delim); end > 0 {
				flush()
				inner := parseInlineMarkdown(text[i+2 : i+2+end])
				for _, sp := range inner {
					sp.Bold = true
					out = append(out, sp)
				}
				i = i + 2 + end + 2
				continue
			}
			// Drop unmatched ** so raw markers never leak
			i += 2
			continue
		}

		// Strikethrough (~~text~~)
		if strings.HasPrefix(text[i:], "~~") {
			if end := strings.Index(text[i+2:], "~~"); end > 0 {
				flush()
				inner := parseInlineMarkdown(text[i+2 : i+2+end])
				for _, sp := range inner {
					sp.Strike = true
					out = append(out, sp)
				}
				i = i + 2 + end + 2
				continue
			}
			i += 2
			continue
		}

		// Italic (*text* or _text_)
		if text[i] == '*' || text[i] == '_' {
			ch := text[i]
			// Avoid breaking snake_case identifiers on single '_'
			if ch == '_' && i > 0 && isWordByte(text[i-1]) {
				buf.WriteByte(ch)
				i++
				continue
			}
			if end := findClosingItalic(text, i+1, ch); end > i+1 {
				flush()
				inner := parseInlineMarkdown(text[i+1 : end])
				for _, sp := range inner {
					sp.Italic = true
					out = append(out, sp)
				}
				i = end + 1
				continue
			}
		}

		buf.WriteByte(text[i])
		i++
	}
	flush()
	return coalesceSpans(out)
}

func parseBracketLink(s string, openBracket int) (label, url string, nextIdx int, ok bool) {
	depth := 0
	closeBracket := -1
	for i := openBracket; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			depth--
			if depth == 0 {
				closeBracket = i
				break
			}
		}
	}
	if closeBracket < 0 || closeBracket+1 >= len(s) || s[closeBracket+1] != '(' {
		return "", "", 0, false
	}
	parenDepth := 0
	closeParen := -1
	for i := closeBracket + 1; i < len(s); i++ {
		if s[i] == '(' {
			parenDepth++
		} else if s[i] == ')' {
			parenDepth--
			if parenDepth == 0 {
				closeParen = i
				break
			}
		}
	}
	if closeParen < 0 {
		return "", "", 0, false
	}
	label = s[openBracket+1 : closeBracket]
	rawURL := strings.TrimSpace(s[closeBracket+2 : closeParen])
	// Strip optional title inside quotes: (https://... "title")
	if sp := strings.IndexAny(rawURL, " \t"); sp > 0 {
		rawURL = rawURL[:sp]
	}
	return label, rawURL, closeParen + 1, true
}

func findClosingItalic(s string, start int, delim byte) int {
	if start >= len(s) || s[start] == ' ' || s[start] == '\t' {
		return -1
	}
	for i := start; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == delim {
			if i == start || s[i-1] == ' ' || s[i-1] == '\t' {
				continue
			}
			if delim == '_' && i+1 < len(s) && isWordByte(s[i+1]) {
				continue
			}
			return i
		}
	}
	return -1
}

func isWordByte(b byte) bool {
	return unicode.IsLetter(rune(b)) || unicode.IsDigit(rune(b))
}

func isEscapablePunct(b byte) bool {
	switch b {
	case '\\', '`', '*', '_', '{', '}', '[', ']', '(', ')', '#', '+', '-', '.', '!', '~':
		return true
	}
	return false
}

func looksLikeBadgeAlt(alt string) bool {
	low := strings.ToLower(alt)
	for _, kw := range []string{"badge", "license", "release", "stars", "forks", "downloads", "workflow", "build", "ci", "shields"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func coalesceSpans(in []MarkdownSpan) []MarkdownSpan {
	if len(in) <= 1 {
		return in
	}
	out := make([]MarkdownSpan, 0, len(in))
	for _, sp := range in {
		if sp.Text == "" {
			continue
		}
		if n := len(out); n > 0 {
			prev := &out[n-1]
			if prev.Bold == sp.Bold &&
				prev.Italic == sp.Italic &&
				prev.Strike == sp.Strike &&
				prev.Code == sp.Code &&
				prev.LinkURL == sp.LinkURL {
				prev.Text += sp.Text
				continue
			}
		}
		out = append(out, sp)
	}
	return out
}

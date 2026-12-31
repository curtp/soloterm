package ui

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/buchenberg/tviewmd"
	"github.com/rivo/tview"
)

// MarkdownColors are the tview colors used to render markdown.
type MarkdownColors struct {
	Headings [6]string // by heading level
	Bold     string
	Code     string
	Link     string
	Quote    string
	Rule     string
	Shading  string // background of inline code and every other table row, or empty for none
}

const (
	// lineBreak at the end of a line stops markdown from joining it with the next one.
	lineBreak = "  "

	// codeLineMark marks the start of each code block line until it's replaced with a bar.
	// It's a private use character, so it doesn't appear in normal text.
	codeLineMark = "\uE000"

	// The library draws quotes with a block character, which has gaps between rows in some
	// terminals, including the one in macOS. Line drawing characters join up.
	libraryBar = "▎"
	solidBar   = "┃"

	// resetStyle is the tag the library ends styled text with.
	resetStyle = "[-:-:-]"
)

var (
	// styledBars matches the bars which start each line of a quote or code block, one per
	// nesting level. They are indented when inside of a list.
	styledBars = regexp.MustCompile(`^(?: *(?:\[[^\]]*\])+[` + libraryBar + solidBar + `] )+`)
	styleTag   = regexp.MustCompile(`\[[^\]]*\]`)

	// boldTag matches the start of bold text which has no color of its own.
	boldTag = regexp.MustCompile(`\[::([a-z]*b[a-z]*)\]`)
)

// RenderMarkdown converts markdown to text for a tview.TextView with dynamic colors enabled.
// Quotes, code blocks, rules, and tables are laid out to fit within width.
func RenderMarkdown(source string, width int, colors MarkdownColors) string {
	theme := tviewmd.Theme{
		Heading:      colors.Headings,
		Link:         colors.Link,
		InlineCodeFG: colors.Code,
		InlineCodeBG: colors.Shading,
		CodeBlockFG:  colors.Code,
		QuoteFG:      colors.Quote,
		Hr:           colors.Rule,
	}

	blocks, err := tviewmd.Parse(keepLineBreaks(source))
	if err != nil {
		return tview.Escape(source)
	}
	markCodeLines(blocks)

	options := tviewmd.Options{
		Width:           width,
		Theme:           theme,
		TableRowSpacing: tviewmd.CompactTableRows,
	}
	var parts []string
	for _, block := range blocks {
		if block.Kind == tviewmd.BlockTable {
			parts = append(parts, renderTable(block, options, colors))
		} else {
			parts = append(parts, styleText(tviewmd.RenderTView([]tviewmd.Block{block}, options), colors))
		}
	}
	rendered := strings.Join(parts, "\n\n")

	// Color every line since the library only colors the first one inside of a quote
	rendered = strings.ReplaceAll(rendered, codeLineMark, "["+colors.Code+"]"+solidBar+" ")
	return layOutBars(rendered, width)
}

// MarkdownRow returns the row where a line of the source starts once it's rendered with
// RenderMarkdown and wrapped to fit within width.
func MarkdownRow(lines []string, line, width int, colors MarkdownColors) int {
	through := strings.Join(lines[:line+1], "\n")
	return MarkdownRowCount(through, width, colors) - MarkdownRowCount(lines[line], width, colors)
}

// MarkdownLine returns the line of the source shown at a row. It's the reverse of MarkdownRow.
func MarkdownLine(lines []string, row, width int, colors MarkdownColors) int {
	next := sort.Search(len(lines), func(line int) bool {
		return MarkdownRow(lines, line, width, colors) > row
	})
	return max(0, next-1)
}

// MarkdownRowCount returns how many rows the source takes up once it's rendered and wrapped.
func MarkdownRowCount(source string, width int, colors MarkdownColors) int {
	rendered := RenderMarkdown(source, width, colors)
	if rendered == "" {
		return 0
	}
	rows := 0
	for _, line := range strings.Split(rendered, "\n") {
		rows += max(1, len(tview.WordWrap(line, width)))
	}
	return rows
}

// styleText colors bold text, and underlines top level headings so they stand out without
// relying on color. Bold text in a heading keeps the heading's color.
func styleText(rendered string, colors MarkdownColors) string {
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		level := slices.IndexFunc(colors.Headings[:], func(color string) bool {
			return strings.Contains(line, "["+color+"::b]")
		})
		switch level {
		case -1: // not a heading
			lines[i] = boldTag.ReplaceAllString(line, "["+colors.Bold+"::$1]")
		case 0:
			top := "[" + colors.Headings[0] + "::"
			lines[i] = strings.ReplaceAll(line, top+"b]", top+"bu]")
		}
	}
	return strings.Join(lines, "\n")
}

// renderTable renders a table, with striped rows if there's a shading color.
func renderTable(table tviewmd.Block, options tviewmd.Options, colors MarkdownColors) string {
	var rendered string
	if colors.Shading == "" {
		rendered = tviewmd.RenderTView([]tviewmd.Block{table}, options)
	} else {
		rendered = renderStripedTable(table, options, colors.Shading)
	}

	// The library makes the header bold, so only style what comes after it
	rule := "[" + colors.Rule + "::]"
	header, rows, found := strings.Cut(rendered, rule)
	if !found {
		return rendered
	}
	return header + rule + styleText(rows, colors)
}

// renderStripedTable renders a table with a background color on every other row.
func renderStripedTable(table tviewmd.Block, options tviewmd.Options, color string) string {
	// A row can wrap onto several lines, so have the library put a blank line between
	// rows to tell them apart. The first part also includes the heading.
	options.TableRowSpacing = 1
	rows := strings.Split(tviewmd.RenderTView([]tviewmd.Block{table}, options), "\n\n")

	stripe := "[:" + color + "]"
	for i := 1; i < len(rows); i += 2 {
		// Styled text within the row resets the background, so set it again
		rows[i] = stripe + strings.ReplaceAll(rows[i], resetStyle, resetStyle+stripe) + "[:-]"
	}
	return strings.Join(rows, "\n")
}

// keepLineBreaks adds a line break to every line. Markdown normally joins consecutive
// lines into one paragraph, but line-based logs depend on their line breaks.
func keepLineBreaks(source string) string {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	return strings.ReplaceAll(source, "\n", lineBreak+"\n")
}

// markCodeLines marks every line of the code blocks, including those nested in quotes and
// lists, and removes the line breaks added by keepLineBreaks, which code shows as spaces.
func markCodeLines(blocks []tviewmd.Block) {
	for i := range blocks {
		block := &blocks[i]
		if block.Kind == tviewmd.BlockCodeBlock {
			lines := strings.Split(strings.TrimRight(block.Code.Source, "\n"), "\n")
			for j, line := range lines {
				lines[j] = codeLineMark + strings.TrimSuffix(line, lineBreak)
			}
			block.Code.Source = strings.Join(lines, "\n")
		}
		markCodeLines(block.Blocks)
		for _, item := range block.Items {
			markCodeLines(item.Blocks)
		}
	}
}

// layOutBars gives quotes solid bars, and wraps the long lines of quotes and code blocks with
// the bar repeated on each wrapped line. Left to the text view, only the first line would have it.
func layOutBars(rendered string, width int) string {
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		bars := styledBars.FindString(line)
		if bars == "" {
			continue
		}
		text := line[len(bars):]
		bars = strings.ReplaceAll(bars, libraryBar, solidBar)

		textWidth := width - tview.TaggedStringWidth(bars)
		if textWidth >= 1 && tview.TaggedStringWidth(text) > textWidth {
			// Wrapped lines get plain bars so the style of the text carries on across the break
			plainBars := styleTag.ReplaceAllString(bars, "")
			text = strings.Join(tview.WordWrap(text, textWidth), "\n"+plainBars)
		}
		lines[i] = bars + text
	}
	return strings.Join(lines, "\n")
}

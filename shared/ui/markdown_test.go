package ui

import (
	"fmt"
	testHelper "soloterm/shared/testing"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
)

const testWidth, testHeight = 19, 6

var testColors = MarkdownColors{
	Headings: [6]string{"red", "yellow", "aqua", "fuchsia", "blue", "white"},
	Bold:     "yellow",
	Code:     "green",
	Link:     "aqua",
	Quote:    "silver",
	Rule:     "gray",
	Shading:  "navy",
}

// markdownView returns a text view showing the markdown.
func markdownView(source string, width int) *tview.TextView {
	return tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true).
		SetText(RenderMarkdown(source, width, testColors))
}

func TestRenderMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected string
	}{
		{"keeps line breaks", "@ Sneak past\nd: 2d6=9 -> Success\n=> I slip by", "@ Sneak past\nd: 2d6=9 -> Success\n=> I slip by"},
		{"keeps Windows line breaks", "one\r\ntwo", "one\ntwo"},
		{"keeps Lonelog tags", "[N:Guard|asleep] [#N:Jonah] [Clock:Alarm 2/6]", "[N:Guard|asleep] [#N:Jonah] [Clock:Alarm 2/6]"},
		{"keeps text that looks like a color", "[red]door[white]", "[red]door[white]"},
		{"hides formatting characters", "# Title\n\nI am **bold**", "Title\n\nI am bold"},
		{"formats lists", "- Rope\n- Torch", "• Rope\n• Torch"},
		{"keeps code blocks as written", "```\na  *b*\n[c]\n```", "┃ a  *b*\n┃ [c]"},
		{"keeps line breaks after code on one line", "```code```\n@ Run\n=> Safe", "code\n@ Run\n=> Safe"},
		{"keeps line breaks after a fence within a fence", "~~~\n```\n~~~\n@ Run\n=> Safe", "┃ ```\n\n@ Run\n=> Safe"},
		{"handles empty text", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, markdownView(tt.source, 60).GetText(true))
		})
	}
}

func TestRenderMarkdown_WrapsBarredText(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected []string
	}{
		{"short quote", "> The rain", []string{"┃ The rain"}},
		{"long quote", "> The rain never stops falling here", []string{"┃ The rain never", "┃ stops falling", "┃ here"}},
		{"nested quote", "> > The rain never stops", []string{"┃ ┃ The rain never", "┃ ┃ stops"}},
		{"styled text and tags", "> The **rain never stops** [N:Guard]", []string{"┃ The rain never", "┃ stops [N:Guard]"}},
		{"several lines", "> The rain never stops\n> Not here", []string{"┃ The rain never", "┃ stops", "┃ Not here"}},
		{"text after the quote", "> The rain never stops\n\nI run", []string{"┃ The rain never", "┃ stops", "", "I run"}},
		{"code block", "```\n? Is it safe?\n\n  => No\n```", []string{"┃ ? Is it safe?", "┃", "┃   => No"}},
		{"long code line", "```\nThe rain never stops\nd: 1\n```", []string{"┃ The rain never", "┃ stops", "┃ d: 1"}},
		{"code block in a quote", "> ```\n> The rain never stops\n> ```", []string{"┃ ┃ The rain never", "┃ ┃ stops"}},
		{"code block in a list", "- Item\n\n  ```\n  The rain never stops\n  ```", []string{"• Item", "  ┃ The rain never", "  ┃ stops"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := testHelper.DrawText(t, markdownView(tt.source, testWidth), testWidth, testHeight)
			assert.Equal(t, strings.Join(tt.expected, "\n"), text)
		})
	}
}

func TestRenderMarkdown_AddsStyling(t *testing.T) {
	assert.Contains(t, RenderMarkdown("**bold**", 60, testColors), "["+testColors.Bold+"::b]bold")
	assert.Contains(t, RenderMarkdown("## Heading", 60, testColors), "["+testColors.Headings[1]+"::b]Heading")
	assert.Contains(t, RenderMarkdown("some `inline` code", 60, testColors), "["+testColors.Code+":"+testColors.Shading+":]inline")
}

func TestRenderMarkdown_StripesTables(t *testing.T) {
	const table = "| d6 | Result |\n|---|---|\n| 1 | No |\n| 2 | **Yes**, and more too |\n| 3 | Yes |\n| 4 | |\n\nAfter"
	const width, tableWidth = 16, 16
	view := markdownView(table, width)

	assert.Equal(t, strings.Join([]string{
		"d6 Result",
		"── ─────────────",
		"1  No",
		"2  Yes, and more",
		"   too",
		"3  Yes",
		"4",
		"",
		"After",
	}, "\n"), testHelper.DrawText(t, view, width, 12))

	striped := map[int]bool{3: true, 4: true, 6: true} // row 2, which wraps, and row 4
	for y, row := range testHelper.DrawCells(t, view, width, 12) {
		for x, cell := range row[:tableWidth] {
			_, background, _ := cell.Style.Decompose()
			assert.Equal(t, striped[y], background == tcell.ColorNavy, "row %d, column %d", y, x)
		}
	}
}

func TestRenderMarkdown_UnderlinesOnlyTopLevelHeadings(t *testing.T) {
	source := "# The *Dark* `Tower`\n\nText\n\n## World\n\n> # Quoted"

	var underlined []string
	for _, row := range testHelper.DrawCells(t, markdownView(source, 40), 40, 10) {
		var text strings.Builder
		for _, cell := range row {
			_, _, attributes := cell.Style.Decompose()
			if cell.Style == cell.Style.Underline(tcell.UnderlineStyleSolid).Attributes(attributes) {
				text.WriteString(string(cell.Runes))
			}
		}
		if text.Len() > 0 {
			underlined = append(underlined, text.String())
		}
	}

	assert.Equal(t, []string{"The Dark Tower", "Quoted"}, underlined)
}

func TestRenderMarkdown_ColorsBoldText(t *testing.T) {
	const table = "| **Head** | b |\n|---|---|\n| **one** | 1 |\n| **two** | 2 |"
	tests := []struct {
		name     string
		source   string
		expected string // the text shown in the bold color
	}{
		{"paragraph", "The **Lost Crown** is *old*", "Lost Crown"},
		{"bold and italic", "The ***Lost Crown***", "Lost Crown"},
		{"several on a line", "**Lord Falner** wants to **Stop**", "Lord FalnerStop"},
		{"wrapped", "The **Lost Crown of Brennenes** is old", "Lost Crown of Brennenes"},
		{"list", "- A **torch**", "torch"},
		{"quote", "> A **torch**", "torch"},
		{"heading", "# The **Crown**\n\n### A **Crown**", ""},
		{"table rows", table, "onetwo"},
		{"text that looks like a tag", "[::b]plain", ""},
	}

	for _, shading := range []string{testColors.Shading, ""} {
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s, shading %q", tt.name, shading), func(t *testing.T) {
				// A color nothing else uses, so only bold text has it
				colors := testColors
				colors.Shading, colors.Bold = shading, "orange"
				view := tview.NewTextView().SetDynamicColors(true).SetWordWrap(true).
					SetText(RenderMarkdown(tt.source, 20, colors))

				var bold strings.Builder
				for _, row := range testHelper.DrawCells(t, view, 20, 10) {
					for _, cell := range row {
						if color, _, _ := cell.Style.Decompose(); color == tcell.ColorOrange {
							bold.WriteString(string(cell.Runes))
						}
					}
				}
				assert.Equal(t, tt.expected, strings.TrimSpace(bold.String()))
			})
		}
	}
}

func TestRenderMarkdown_DoesNotUnderlineBoldTextLikeHeadings(t *testing.T) {
	colors := testColors
	colors.Bold = colors.Headings[0]

	rendered := RenderMarkdown("# Title\n\n**Bold**", 40, colors)

	assert.Contains(t, rendered, "["+colors.Bold+"::bu]Title")
	assert.Contains(t, rendered, "["+colors.Bold+"::b]Bold")
}

func TestRenderMarkdown_ColorsEveryCodeLine(t *testing.T) {
	// first is the column where the code's own bar is
	for _, tt := range []struct {
		name, source string
		first        int
	}{
		{"on its own", "```\nThe rain never stops\nd: 1\n```", 0},
		{"in a quote", "> ```\n> The rain never stops\n> d: 1\n> ```", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rows := testHelper.DrawCells(t, markdownView(tt.source, testWidth), testWidth, testHeight)
			for y, row := range rows[:3] {
				for _, x := range []int{tt.first, tt.first + 2} { // the bar and the first letter
					color, _, _ := row[x].Style.Decompose()
					assert.Equal(t, tcell.GetColor(testColors.Code), color, "row %d, column %d", y, x)
				}
			}
		})
	}
}

func TestMarkdownRow_FindsEachLine(t *testing.T) {
	source := strings.Join([]string{
		"# Title one", "", "A **first** paragraph which is long enough to wrap", "second line", "",
		"> A quote which is long enough to wrap twice", "", "```", "? Question", "d: Roll", "```", "",
		"- Rope", "- Torch", "", "| Head | b |", "|---|---|", "| Cell | 2 |", "", "", "", "Finally",
	}, "\n")
	const width, height = 20, 60
	lines := strings.Split(source, "\n")
	shown := strings.Split(testHelper.DrawText(t, markdownView(source, width), width, height), "\n")

	for line, text := range map[int]string{0: "Title one", 2: "A first paragraph", 3: "second line", 5: "┃ A quote which is",
		8: "┃ ? Question", 9: "┃ d: Roll", 12: "• Rope", 13: "• Torch", 15: "Head b", 17: "Cell 2", 21: "Finally"} {
		row := MarkdownRow(lines, line, width, testColors)
		assert.Equal(t, text, shown[row], "line %d", line)
		assert.Equal(t, text, shown[MarkdownRow(lines, MarkdownLine(lines, row, width, testColors), width, testColors)])
	}
	assert.Equal(t, len(shown), MarkdownRowCount(source, width, testColors))
}

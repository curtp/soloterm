package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestStyle_TextColorsFollowTheTerminalPalette(t *testing.T) {
	names := append(Style.Markdown.Headings[:],
		Style.Markdown.Bold, Style.Markdown.Code, Style.Markdown.Link, Style.Markdown.Quote, Style.Markdown.Rule,
		Style.ContextLabelTextColor, Style.HelpKeyTextColor, Style.HelpSectionColor,
		Style.ErrorTextColor, Style.SuccessTextColor, Style.NotificationErrorColor)
	for _, name := range names {
		color := tcell.GetColor(name)
		assert.True(t, color.Valid() && !color.IsRGB(), "%s is a fixed color", name)
	}
}

func TestStyle_MarkdownColorsAreDistinctWithEightColors(t *testing.T) {
	var palette []tcell.Color
	for i := range 8 {
		palette = append(palette, tcell.PaletteColor(i))
	}

	usedBy := map[tcell.Color]string{}
	for _, name := range append(Style.Markdown.Headings[:], Style.Markdown.Code) {
		shown := tcell.FindColor(tcell.GetColor(name), palette)
		assert.Empty(t, usedBy[shown], "%s looks the same", name)
		usedBy[shown] = name
	}
}

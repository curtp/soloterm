package ui

import (
	"slices"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// HideControlCodes replaces control characters drawn on the screen with spaces. Terminals run
// them as commands, so text from someone else, like an imported log, could use them to change
// the clipboard. Call it after drawing, and before the screen is shown.
func HideControlCodes(screen tcell.Screen) {
	width, height := screen.Size()
	for y := range height {
		for x := range width {
			char, combining, style, _ := screen.GetContent(x, y)
			hasControl := isControlCode(char)
			if !hasControl && !slices.ContainsFunc(combining, isControlCode) {
				continue
			}
			if hasControl {
				char = ' '
			}
			screen.SetContent(x, y, char, slices.DeleteFunc(slices.Clone(combining), isControlCode), style)
		}
	}
}

func isControlCode(char rune) bool {
	return char != 0 && unicode.IsControl(char) // 0 is an empty cell
}

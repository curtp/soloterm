package ui

import (
	"regexp"

	"github.com/rivo/tview"
)

// urlRegex matches web addresses, leaving out punctuation that ends a sentence.
var urlRegex = regexp.MustCompile(`https?://[^\s\[\]\p{Cc}]*[^\s\[\]\p{Cc}.,;:!?]`)

// LinkURLs escapes the text for tview, and turns its web addresses into terminal links. The
// terminal gets the whole address, so it can be opened even when only part of it fits on the screen.
func LinkURLs(text string) string {
	return urlRegex.ReplaceAllString(tview.Escape(text), "[::u:$0]$0[::U:-]")
}

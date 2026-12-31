package ui

import (
	sharedui "soloterm/shared/ui"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// AppStyle extends tview.Theme with app-specific style variables.
// Embedding tview.Theme promotes its fields (e.g. Style.BorderColor)
// without needing Style.Theme.BorderColor.
type AppStyle struct {
	tview.Theme
	BorderFocusColor       tcell.Color
	ErrorMessageColor      tcell.Color
	EmptyStateMessageColor tcell.Color
	TopTreeNodeColor       tcell.Color
	ParentTreeNodeColor    tcell.Color
	ChildTreeNodeColor     tcell.Color
	ContextLabelTextColor  string
	HelpKeyTextColor       string
	NormalTextColor        string
	HelpSectionColor       string
	ErrorTextColor         string
	SuccessTextColor       string
	NotificationErrorColor string
	Markdown               sharedui.MarkdownColors
}

// Style is the global style for the application.
// Call Style.Apply() once at startup to sync with tview.
var Style = AppStyle{
	Theme: tview.Theme{
		PrimitiveBackgroundColor:    tcell.ColorBlack,
		ContrastBackgroundColor:     tcell.ColorBlue,
		MoreContrastBackgroundColor: tcell.ColorGreen,
		BorderColor:                 tcell.ColorGrey,
		TitleColor:                  tcell.ColorWhite,
		GraphicsColor:               tcell.ColorWhite,
		PrimaryTextColor:            tcell.ColorWhite,
		SecondaryTextColor:          tcell.ColorYellow,
		TertiaryTextColor:           tcell.ColorGreen,
		InverseTextColor:            tcell.ColorBlue,
		ContrastSecondaryTextColor:  tcell.ColorNavy,
	},
	BorderFocusColor:       tcell.ColorWhite,
	ErrorMessageColor:      tcell.ColorRed,
	EmptyStateMessageColor: tcell.ColorGrey,
	TopTreeNodeColor:       tcell.ColorYellow,
	ParentTreeNodeColor:    tcell.ColorLime,
	ChildTreeNodeColor:     tcell.ColorAqua,
	ContextLabelTextColor:  "aqua",    // context label in the help section
	HelpKeyTextColor:       "yellow",  // key combinations in the help section
	NormalTextColor:        "-",       // reverts to PrimaryTextColor after a colored segment
	HelpSectionColor:       "green",   // section headers in help text
	ErrorTextColor:         "fuchsia", // error labels and dirty indicators
	SuccessTextColor:       "lime",    // positive result indicators (dice, etc.)
	NotificationErrorColor: "fuchsia", // error notification banners
	// Markdown preview. Text uses the 16 basic color names since those follow the palette the
	// user set in their terminal, and stay distinct in terminals with few colors.
	Markdown: sharedui.MarkdownColors{
		Headings: [6]string{"yellow", "aqua", "fuchsia", "white", "blue", "maroon"}, // easiest to read first
		Bold:     "yellow",                                                          // top level headings are underlined, which sets them apart
		Code:     "green",
		Link:     "aqua",
		Quote:    "silver",
		Rule:     "gray",
		Shading:  "#3a3a3a", // users can turn this off since it doesn't follow their palette
	},
}

// Apply syncs Style.Theme to tview.Styles so all primitives pick up the defaults.
func (s *AppStyle) Apply() {
	tview.Styles = s.Theme
}

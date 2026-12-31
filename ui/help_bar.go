package ui

import "strings"

// helpEntry is a key-action pair shown in the help bar.
type helpEntry struct {
	key    string
	action string
}

// helpBar builds a tview-formatted line of keys and their actions using the current Style.
func helpBar(entries []helpEntry) string {
	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = "[" + Style.HelpKeyTextColor + "]" + e.key + "[" + Style.NormalTextColor + "] " + e.action
	}
	return " " + strings.Join(parts, "  ")
}

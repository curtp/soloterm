package testing

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/require"
)

// DrawCells draws the primitive on a screen of the given size and returns its rows of cells.
func DrawCells(t *testing.T, p tview.Primitive, width, height int) [][]tcell.SimCell {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(width, height)

	p.SetRect(0, 0, width, height)
	p.Draw(screen)
	screen.Show()

	cells, _, _ := screen.GetContents()
	return slices.Collect(slices.Chunk(cells, width))
}

// DrawText draws the primitive on a screen of the given size and returns the text the user sees.
// Blank space at the end of each line, and blank lines at the bottom, are removed.
func DrawText(t *testing.T, p tview.Primitive, width, height int) string {
	t.Helper()
	var lines []string
	for _, row := range DrawCells(t, p, width, height) {
		var line strings.Builder
		for _, cell := range row {
			line.WriteString(string(cell.Runes))
		}
		lines = append(lines, strings.TrimRight(line.String(), " "))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

package ui

import (
	"fmt"
	"regexp"
	"soloterm/config"
	testHelper "soloterm/shared/testing"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const previewLog = "## Dark alley\n\n@ Sneak past the guard\n=> I slip by **unseen** [N:Guard|asleep]"

// openSession creates a session with content and opens it in the editor.
func openSession(t *testing.T, app *App, gameID int64, name, content string) {
	t.Helper()
	s := createSession(t, app, gameID, name)
	s.Content = content
	_, err := app.sessionView.sessionService.Save(s)
	require.NoError(t, err)
	app.HandleEvent(&SessionSelectedEvent{
		BaseEvent: BaseEvent{action: SESSION_SELECTED},
		GameID:    gameID,
		SessionID: s.ID,
	})
}

// setupPreview opens a session containing markdown and switches to the preview with F6.
func setupPreview(t *testing.T) (*App, int64) {
	t.Helper()
	app := setupTestApp(t)
	g := createGame(t, app, "Test Game")
	openSession(t, app, g.ID, "Session One", previewLog)
	testHelper.SimulateCtrlL(app.Application)
	screenText(t, app) // lay out the panes, as a real terminal would before a key press
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	return app, g.ID
}

func TestSessionPreview_ToggleShowsFormattedText(t *testing.T) {
	for _, closeKey := range []tcell.Key{tcell.KeyF6, tcell.KeyEscape} {
		t.Run(tcell.KeyNames[closeKey], func(t *testing.T) {
			app, _ := setupPreview(t)

			assert.Equal(t, app.sessionView.preview, app.GetFocus())
			screen := screenText(t, app)
			assert.Contains(t, screen, "(Preview)")
			assert.Contains(t, screen, "@ Sneak past the guard")
			assert.Contains(t, screen, "=> I slip by unseen [N:Guard|asleep]")
			assert.NotContains(t, screen, "## Dark alley")

			testHelper.SimulateKey(app.sessionView.preview, app.Application, closeKey)

			assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
			screen = screenText(t, app)
			assert.NotContains(t, screen, "(Preview)")
			assert.Contains(t, screen, "## Dark alley")
			assert.Equal(t, previewLog, app.sessionView.TextArea.GetText(), "Preview must not change the text")
			assert.False(t, app.sessionView.isDirty)
		})
	}
}

func TestSessionPreview_ShowsUnsavedText(t *testing.T) {
	app, _ := setupPreview(t)
	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
	require.Equal(t, app.sessionView.TextArea, app.GetFocus())

	testHelper.SimulateRune(app.sessionView.TextArea, app.Application, 'X')
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	t.Cleanup(app.sessionView.stopAutosave)

	assert.Contains(t, screenText(t, app), "X## Dark alley")
}

func TestSessionPreview_StaysOpenWhileNavigating(t *testing.T) {
	app, _ := setupPreview(t)

	testHelper.SimulateTab(app.Application)
	assert.Equal(t, app.characterView.CharTree, app.GetFocus())
	assert.Contains(t, screenText(t, app), "(Preview)")

	testHelper.SimulateBacktab(app.Application)
	assert.Equal(t, app.sessionView.preview, app.GetFocus())

	testHelper.SimulateCtrlG(app.Application)
	assert.Equal(t, app.gameView.Tree, app.GetFocus())
	testHelper.SimulateCtrlL(app.Application)
	assert.Equal(t, app.sessionView.preview, app.GetFocus())
}

func TestSessionPreview_FollowsSelectedSession(t *testing.T) {
	app, gameID := setupPreview(t)

	openSession(t, app, gameID, "Session Two", "A **second** log")

	screen := screenText(t, app)
	assert.Contains(t, screen, "A second log")
	assert.NotContains(t, screen, "Sneak past the guard")
}

func TestSessionPreview_NewSessionOpensEditor(t *testing.T) {
	app, _ := setupPreview(t)
	testHelper.SimulateCtrlG(app.Application)

	testHelper.SimulateDownArrow(app.gameView.Tree, app.Application) // n on the game itself adds a game
	testHelper.SimulateRune(app.gameView.Tree, app.Application, 'n')
	require.True(t, app.isPageVisible(SESSION_MODAL_ID))
	app.sessionView.Form.nameField.SetText("Session Two")
	testHelper.SimulateKey(app.sessionView.Form, app.Application, tcell.KeyCtrlS)

	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
	assert.NotContains(t, screenText(t, app), "(Preview)")
}

func TestSessionPreview_HelpReturnsToPreview(t *testing.T) {
	app, _ := setupPreview(t)

	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF12)
	assert.True(t, app.isPageVisible(HELP_MODAL_ID))
	testHelper.SimulateEscape(app.helpModal, app.Application)

	assert.Equal(t, app.sessionView.preview, app.GetFocus())
}

func TestSessionPreview_ClosesWhenSessionDeleted(t *testing.T) {
	app, _ := setupPreview(t)

	app.sessionView.ConfirmDelete(*app.sessionView.currentSessionID)

	screen := screenText(t, app)
	assert.NotContains(t, screen, "(Preview)")
	assert.Contains(t, screen, "Select a session from the Games view")
}

// openNotes adds notes to the game and opens them.
func openNotes(t *testing.T, app *App, gameID int64, notes string) {
	t.Helper()
	addNotesToGame(t, app, gameID, notes)
	app.HandleEvent(&GameNotesSelectedEvent{
		BaseEvent: BaseEvent{action: GAME_NOTES_SELECTED},
		GameID:    gameID,
	})
}

func startInPreview(cfg *config.Config) { cfg.StartInPreview = true }

func TestSessionPreview_StartInPreview(t *testing.T) {
	app := setupTestApp(t, startInPreview)
	g := createGame(t, app, "Test Game")
	assert.Contains(t, screenText(t, app), "Select a session from the Games view")

	// The first session opens in the preview and leaves focus where it was
	focus := app.GetFocus()
	openSession(t, app, g.ID, "Session One", previewLog)
	assert.Contains(t, screenText(t, app), "=> I slip by unseen")
	assert.Equal(t, focus, app.GetFocus())

	// Once switched to the editor, it stays there for other sessions
	testHelper.SimulateCtrlL(app.Application)
	assert.Equal(t, app.sessionView.preview, app.GetFocus())
	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
	openSession(t, app, g.ID, "Session Two", "A **second** log")
	assert.Contains(t, screenText(t, app), "A **second** log")

	// After the open session is deleted, it starts over
	app.sessionView.ConfirmDelete(*app.sessionView.currentSessionID)
	assert.Contains(t, screenText(t, app), "Select a session from the Games view")
	openSession(t, app, g.ID, "Session Three", "A **third** log")
	assert.Contains(t, screenText(t, app), "A third log")
}

func TestSessionPreview_StartInPreviewWithNotes(t *testing.T) {
	app := setupTestApp(t, startInPreview)
	g := createGame(t, app, "Test Game")

	openNotes(t, app, g.ID, "Remember **Jonah**")

	assert.Contains(t, screenText(t, app), "Remember Jonah")
}

func TestSessionPreview_StartInPreviewOpensNewSessionInEditor(t *testing.T) {
	app := setupTestApp(t, startInPreview)
	createGame(t, app, "Test Game")

	testHelper.SimulateDownArrow(app.gameView.Tree, app.Application)
	testHelper.SimulateRune(app.gameView.Tree, app.Application, 'n')
	app.sessionView.Form.nameField.SetText("Session One")
	testHelper.SimulateKey(app.sessionView.Form, app.Application, tcell.KeyCtrlS)

	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
	assert.NotContains(t, screenText(t, app), "(Preview)")
}

func TestSessionPreview_Shading(t *testing.T) {
	const log = "Has `code`\n\n| a | b |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |"
	for _, shading := range []bool{true, false} {
		t.Run(fmt.Sprintf("preview_shading %t", shading), func(t *testing.T) {
			app := setupTestApp(t, startInPreview, func(cfg *config.Config) { cfg.PreviewShading = shading })
			g := createGame(t, app, "Test Game")
			openSession(t, app, g.ID, "Session One", log)

			var shaded strings.Builder
			for _, row := range testHelper.DrawCells(t, app.sessionView.preview, 40, 10) {
				for _, cell := range row {
					if _, background, _ := cell.Style.Decompose(); background == tcell.GetColor(Style.Markdown.Shading) {
						shaded.WriteString(string(cell.Runes))
					}
				}
			}

			if shading {
				assert.Equal(t, "code3 4", shaded.String())
			} else {
				assert.Empty(t, shaded.String())
			}
		})
	}
}

func TestSessionPreview_StartsInEditorByDefault(t *testing.T) {
	app := setupTestApp(t)
	g := createGame(t, app, "Test Game")

	openSession(t, app, g.ID, "Session One", previewLog)

	assert.Contains(t, screenText(t, app), "## Dark alley")
}

func TestSessionPreview_Notes(t *testing.T) {
	app := setupTestApp(t)
	g := createGame(t, app, "Test Game")
	openNotes(t, app, g.ID, "Remember **Jonah**")
	testHelper.SimulateCtrlL(app.Application)

	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)

	assert.Contains(t, screenText(t, app), "Remember Jonah")
}

func TestSessionPreview_NeedsAnOpenSession(t *testing.T) {
	app := setupTestApp(t)

	testHelper.SimulateCtrlL(app.Application)
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)

	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
}

// --- Scroll position ---

// longLog has numbered scenes which take up a different number of rows in the editor and the preview.
func longLog() string {
	var log strings.Builder
	for i := range 40 {
		fmt.Fprintf(&log, "## Scene %d\n\n\n\n```\n? Question %d\n=> Yes\n```\n\nStory %d %s\n\n", i, i, i,
			strings.Repeat("**he** walks on and ", 15))
	}
	return log.String()
}

// setupLongLog opens a long log in the editor and scrolls down by the number of pages.
func setupLongLog(t *testing.T, pages int) *App {
	t.Helper()
	app := setupTestApp(t)
	g := createGame(t, app, "Test Game")
	openSession(t, app, g.ID, "Session One", longLog())
	testHelper.SimulateCtrlL(app.Application)
	screenText(t, app)
	for range pages {
		testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyPgDn)
		screenText(t, app)
	}
	return app
}

// firstScene returns the number of the first scene shown in the session pane.
func firstScene(t *testing.T, app *App) string {
	t.Helper()
	match := regexp.MustCompile(`(?:Scene|Question|Story) (\d+)`).FindStringSubmatch(screenText(t, app))
	require.NotNil(t, match)
	return match[1]
}

func TestSessionPreview_KeepsScrollPosition(t *testing.T) {
	for _, pages := range []int{0, 1, 3, 6, 9} {
		t.Run(fmt.Sprintf("%d pages down", pages), func(t *testing.T) {
			app := setupLongLog(t, pages)
			before := screenText(t, app)
			scene := firstScene(t, app)
			// Compare the place in the text. After Page Down, tview can show the cursor a row too high.
			_, position, _ := app.sessionView.TextArea.GetSelection()

			testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
			assert.Equal(t, scene, firstScene(t, app))

			// The editor is exactly how the user left it
			testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
			assert.Equal(t, before, screenText(t, app))
			_, newPosition, _ := app.sessionView.TextArea.GetSelection()
			assert.Equal(t, position, newPosition)
			assert.False(t, app.sessionView.isDirty)
		})
	}
}

func TestSessionPreview_EditorFollowsPreviewScroll(t *testing.T) {
	app := setupLongLog(t, 0)
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	screenText(t, app)
	for range 4 {
		testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyPgDn)
		screenText(t, app)
	}
	scene := firstScene(t, app)
	require.NotEqual(t, "0", scene)

	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
	assert.Equal(t, scene, firstScene(t, app))

	// The cursor moved there too, so typing doesn't jump back to where it was
	testHelper.SimulateRune(app.sessionView.TextArea, app.Application, 'X')
	t.Cleanup(app.sessionView.stopAutosave)
	assert.Equal(t, scene, firstScene(t, app))
	assert.Contains(t, screenText(t, app), "X")
}

func TestSessionPreview_KeepsPositionAtTheEnd(t *testing.T) {
	app := setupLongLog(t, 0)
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyEnd, tcell.ModCtrl)
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyCtrlE)
	for range 30 {
		testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyPgDn)
	}
	before := screenText(t, app)
	require.Contains(t, before, "Story 39")

	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	assert.Contains(t, screenText(t, app), "Story 39")
	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
	assert.Equal(t, before, screenText(t, app))
}

func TestSessionPreview_HidesCursor(t *testing.T) {
	app := setupTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	screen.SetSize(wideWidth, screenHeight)
	g := createGame(t, app, "Test Game")
	openSession(t, app, g.ID, "Session One", previewLog)
	cursorShown := func() bool {
		app.ForceDraw()
		_, _, visible := screen.GetCursor()
		return visible
	}

	testHelper.SimulateCtrlL(app.Application)
	assert.True(t, cursorShown())
	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	assert.False(t, cursorShown())
	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)
	assert.True(t, cursorShown())
}

func TestSessionPreview_KeepsSelection(t *testing.T) {
	app := setupLongLog(t, 5)
	for range 3 {
		testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyDown, tcell.ModShift)
	}
	selected, start, end := app.sessionView.TextArea.GetSelection()
	require.NotEmpty(t, selected)
	before := screenText(t, app)

	testHelper.SimulateKey(app.sessionView.TextArea, app.Application, tcell.KeyF6)
	screenText(t, app)
	testHelper.SimulateKey(app.sessionView.preview, app.Application, tcell.KeyF6)

	assert.Equal(t, before, screenText(t, app))
	newSelected, newStart, newEnd := app.sessionView.TextArea.GetSelection()
	assert.Equal(t, selected, newSelected)
	assert.Equal(t, []int{start, end}, []int{newStart, newEnd})
}

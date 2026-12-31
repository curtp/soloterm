package ui

import (
	"soloterm/config"
	"strings"
	"testing"

	// Blank imports to trigger init() migration registration
	_ "soloterm/domain/character"
	_ "soloterm/domain/session"
	testHelper "soloterm/shared/testing"
	"soloterm/shared/updater"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGameView_Navigate(t *testing.T) {
	app := setupTestApp(t)

	// Make sure it starts out on the Game Tree
	assert.Equal(t, app.gameView.Tree, app.GetFocus())
	// Tab goes to the Session Log
	testHelper.SimulateTab(app.Application)
	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
	// Tab goes to the Character Tee
	testHelper.SimulateTab(app.Application)
	assert.Equal(t, app.characterView.CharTree, app.GetFocus())
	// Tab goes to the Character Sheet
	testHelper.SimulateTab(app.Application)
	assert.Equal(t, app.attributeView.Table, app.GetFocus())
	// Wraps around to the Game Tree
	testHelper.SimulateTab(app.Application)
	assert.Equal(t, app.gameView.Tree, app.GetFocus())

	// Go back to attribute table
	testHelper.SimulateBacktab(app.Application)

	// Backtab flows backward through the elements
	testHelper.SimulateBacktab(app.Application)
	assert.Equal(t, app.characterView.CharTree, app.GetFocus())
	testHelper.SimulateBacktab(app.Application)
	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())
	testHelper.SimulateBacktab(app.Application)
	assert.Equal(t, app.gameView.Tree, app.GetFocus())
	// Wraps around to the Attribute table
	testHelper.SimulateBacktab(app.Application)
	assert.Equal(t, app.attributeView.Table, app.GetFocus())

	// Jump to the Game Tree
	testHelper.SimulateCtrlG(app.Application)
	assert.Equal(t, app.gameView.Tree, app.GetFocus())

	// Jump to the session view
	testHelper.SimulateCtrlL(app.Application)
	assert.Equal(t, app.sessionView.TextArea, app.GetFocus())

	// Jump to the character tree
	testHelper.SimulateCtrlC(app.Application)
	assert.Equal(t, app.characterView.CharTree, app.GetFocus())

	// Jump to the character sheet
	testHelper.SimulateCtrlS(app.Application)
	assert.Equal(t, app.attributeView.Table, app.GetFocus())
}

func TestGameView_ShowAbout(t *testing.T) {
	app := setupTestApp(t)

	testHelper.SimulateF1(app.Application)
	assert.True(t, app.isPageVisible(ABOUT_MODAL_ID), "Expected about modal to be visible")

	testHelper.SimulateEscape(app.aboutModal, app.Application)
	assert.False(t, app.isPageVisible(ABOUT_MODAL_ID), "Expected about modal to be hidden")
}

// Terminal sizes. The about modal wraps links at the standard width.
const standardWidth, wideWidth, screenHeight = 80, 160, 40

// screenText draws the whole app on a wide terminal and returns what the user sees.
func screenText(t *testing.T, app *App) string {
	t.Helper()
	return testHelper.DrawText(t, app.rootFlex, wideWidth, screenHeight)
}

func TestApp_UpdateAvailable(t *testing.T) {
	app := setupTestApp(t)
	app.info.Version = "1.2.5"

	// Nothing is mentioned until a newer release is found
	testHelper.SimulateF1(app.Application)
	assert.NotContains(t, screenText(t, app), "is available")
	testHelper.SimulateEscape(app.aboutModal, app.Application)

	app.HandleEvent(&UpdateAvailableEvent{
		BaseEvent: BaseEvent{action: UPDATE_AVAILABLE},
		Release:   &updater.Release{Version: "1.2.6", URL: "https://example.com/releases"},
	})

	// The whole notice fits on a standard 80 column terminal
	assert.Contains(t, testHelper.DrawText(t, app.rootFlex, standardWidth, screenHeight), "Version 1.2.6 is available (you have 1.2.5). Press F1 for details.")

	// The details remain in the about modal after the notice is gone
	app.notification.hide()
	testHelper.SimulateF1(app.Application)
	about := screenText(t, app)
	assert.Contains(t, about, "Version 1.2.6 is available")
	assert.Contains(t, about, "https://example.com/releases")
}

func TestApp_HidesTerminalCommandsInText(t *testing.T) {
	const command = "\x1b]52;c;SGVsbG8=\x07" // changes the clipboard in some terminals
	app := setupTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	screen.SetSize(wideWidth, screenHeight)
	g := createGame(t, app, "Test Game")
	openSession(t, app, g.ID, "Session One", "Before"+command+"After caf\u0065\u0301 日本")
	createCharacter(t, app, "Kimura"+command)

	app.ForceDraw()

	cells, _, _ := screen.GetContents()
	var text strings.Builder
	for _, cell := range cells {
		text.WriteString(string(cell.Runes))
	}
	assert.NotContains(t, text.String(), "\x1b")
	assert.NotContains(t, text.String(), "\x07")
	assert.Contains(t, text.String(), "Before")
	assert.Contains(t, text.String(), "caf\u0065\u0301", "Accents should be kept")
	assert.Contains(t, text.String(), "日", "Wide characters should be kept")
	assert.Contains(t, app.sessionView.TextArea.GetText(), command, "The user's text isn't changed")
}

func TestCharacterView_DoesNotOpenInvalidFullSheet(t *testing.T) {
	db := testHelper.SetupTestDB(t)
	t.Cleanup(func() { testHelper.TeardownTestDB(t, db) })
	app := NewApp(db, &config.Config{}, AppInfo{})
	app.openURL = func(url string) error {
		t.Errorf("opened %s", url)
		return nil
	}
	createCharacter(t, app, "Kimura")
	// Saved by something other than the app
	_, err := db.Connection.Exec("UPDATE characters SET sheet_url = 'file:///etc/passwd'")
	require.NoError(t, err)

	testHelper.SimulateRune(app.rootFlex, app.Application, 'o')

	assert.Contains(t, screenText(t, app), "The full sheet link isn't valid")
}

func TestApp_FooterFitsStandardTerminal(t *testing.T) {
	app := setupTestApp(t)
	g := createGame(t, app, "Test Game")
	openSession(t, app, g.ID, "Session One", "Some text")
	createCharacter(t, app, "Kimura")
	setSheetURL(app, sheetURL)
	footer := func() []string {
		lines := strings.Split(testHelper.DrawText(t, app.rootFlex, standardWidth, screenHeight), "\n")
		return lines[len(lines)-2:]
	}

	tests := []struct {
		name  string
		focus func(*tview.Application)
		keys  string
	}{
		{"games", testHelper.SimulateCtrlG, " Enter Select  n New  e Edit"},
		{"characters", testHelper.SimulateCtrlC, " Enter Select  n New  e Edit  d Duplicate  o Full Sheet"},
		{"sheet", testHelper.SimulateCtrlS, " F12 Help  n New  e Edit  u/d Move Up/Down  o Full Sheet"},
		{"session", testHelper.SimulateCtrlL, " F12 Help  F2 Action  F3 Oracle  F4 Dice  F5 Search  F6 Preview  Ctrl+T Tag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.focus(app.Application)
			assert.Equal(t, []string{tt.keys, " Ctrl+R Roll  Ctrl+P Tables  Tab Navigate  F1 About  Ctrl+Q Quit"}, footer())
		})
	}

	// Every other footer also fits
	screens := map[string]func(){
		"preview": func() { app.sessionView.focusPreview() },
		"search":  func() { app.SetFocus(app.searchView.Modal) },
		"tables":  func() { app.SetFocus(app.oracleView.OracleTree) },
		"tags":    func() { app.SetFocus(app.tagView.TagTable) },
	}
	for name, open := range screens {
		open()
		for _, line := range strings.Split(app.footer.GetText(true), "\n") {
			assert.LessOrEqual(t, tview.TaggedStringWidth(line), standardWidth, name)
		}
	}
}

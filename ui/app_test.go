package ui

import (
	"testing"

	// Blank imports to trigger init() migration registration
	_ "soloterm/domain/character"
	_ "soloterm/domain/session"
	testHelper "soloterm/shared/testing"
	"soloterm/shared/updater"

	"github.com/stretchr/testify/assert"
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

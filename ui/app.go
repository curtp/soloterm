// Package ui provides the terminal user interface for soloterm.
// It implements a TUI using tview and tcell for managing games and log entries.
package ui

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/signal"
	"slices"
	"soloterm/config"
	"soloterm/database"
	"soloterm/domain/character"
	"soloterm/domain/game"
	"soloterm/domain/oracle"
	"soloterm/domain/session"
	"soloterm/domain/snippet"
	"soloterm/domain/tag"
	"soloterm/shared/browser"
	sharedui "soloterm/shared/ui"
	"soloterm/shared/updater"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	GAME_MODAL_ID         string = "gameModal"
	TAG_MODAL_ID          string = "tagModal"
	CHARACTER_MODAL_ID    string = "characterModal"
	ATTRIBUTE_MODAL_ID    string = "attributeModal"
	FILE_MODAL_ID         string = "fileModal"
	CONFIRM_MODAL_ID      string = "confirm"
	MAIN_PAGE_ID          string = "main"
	ABOUT_MODAL_ID        string = "about"
	SESSION_MODAL_ID      string = "sessionModal"
	HELP_MODAL_ID         string = "helpModal"
	DICE_MODAL_ID         string = "diceModal"
	SEARCH_MODAL_ID       string = "searchModal"
	ORACLE_MODAL_ID       string = "oracleModal"
	ORACLE_FORM_MODAL_ID  string = "oracleFormModal"
	SNIPPET_MODAL_ID      string = "snippetModal"
	SNIPPET_FORM_MODAL_ID string = "snippetFormModal"
)

type AppInfo struct {
	Version      string
	ConfigFile   string
	LogFile      string
	DatabasePath string
}

type App struct {
	*tview.Application

	cfg *config.Config

	// View helpers
	gameView      *GameView
	tagView       *TagView
	sessionView   *SessionView
	characterView *CharacterView
	attributeView *AttributeView
	diceView      *DiceView
	searchView    *SearchView
	oracleView    *OracleView
	snippetView   *SnippetView
	fileView      *FileView

	// Layout containers
	mainFlex         *tview.Flex
	pages            *tview.Pages
	rootFlex         *tview.Flex // Root container with notification
	leftSidebar      *tview.Flex // Left sidebar
	notificationFlex *tview.Flex // Container for notification banner

	// UI Components
	aboutModal   *tview.Modal
	helpModal    *HelpModal
	confirmModal *ConfirmationModal
	footer       *tview.TextView
	notification *Notification
	info         AppInfo

	// openURL shows a web page in the user's browser
	openURL func(url string) error
}

func NewApp(db *database.DBStore, cfg *config.Config, info AppInfo) *App {
	gameService := game.NewService(game.NewRepository(db))
	charRepo := character.NewRepository(db)
	attrRepo := character.NewAttributeRepository(db)
	attrService := character.NewAttributeService(attrRepo)
	charService := character.NewService(charRepo, attrService)
	sessionRepo := session.NewRepository(db)
	tagService := tag.NewService(sessionRepo)
	sessionService := session.NewService(sessionRepo)
	oracleService := oracle.NewService(oracle.NewRepository(db))
	snippetService := snippet.NewService(snippet.NewRepository(db))

	Style.Apply()

	app := &App{
		Application: tview.NewApplication(),
		cfg:         cfg,
		info:        info,
		openURL:     browser.Open,
	}

	// Initialize views
	app.gameView = NewGameView(app, gameService, sessionService)
	app.sessionView = NewSessionView(app, sessionService)
	app.tagView = NewTagView(app, cfg, tagService)
	app.attributeView = NewAttributeView(app, attrService)
	app.characterView = NewCharacterView(app, charService)
	app.diceView = NewDiceView(app, oracleService)
	app.searchView = NewSearchView(app, sessionService)
	app.oracleView = NewOracleView(app, oracleService)
	app.snippetView = NewSnippetView(app, snippetService)
	app.fileView = NewFileView(app)

	app.setupUI()
	return app
}

func (a *App) setupUI() {

	// Footer with help text
	a.footer = tview.NewTextView().
		SetDynamicColors(true).
		SetWrap(false).
		SetTextAlign(tview.AlignLeft)

	a.leftSidebar = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.gameView.Tree, 0, 1, false).
		AddItem(a.characterView.CharTree, 0, 1, false).
		AddItem(a.characterView.CharPane, 0, 2, false) // Give character pane more space

	// Main layout: horizontal split of tree (left, narrow) and log view (right)
	a.mainFlex = tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(a.leftSidebar, 0, 1, false).             // 1/3 of the width
		AddItem(a.sessionView.textAreaFrame, 0, 2, true) // 2/3 of the width

	// Main content with footer
	mainContent := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.mainFlex, 0, 1, true).
		AddItem(a.footer, 2, 0, false)

	// Help modal
	a.aboutModal = tview.NewModal().
		SetText(a.aboutText(nil)).
		AddButtons([]string{"Close"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.pages.HidePage(ABOUT_MODAL_ID)
		})
	a.aboutModal.SetBorderColor(Style.BorderFocusColor)

	// Create app-level modals
	a.helpModal = NewHelpModal(a)
	a.confirmModal = NewConfirmationModal()

	// Pages for modal overlay (must be created BEFORE notification setup)
	// Note: Pages added later appear on top of earlier pages
	a.pages = tview.NewPages().
		AddPage(MAIN_PAGE_ID, mainContent, true, true).
		AddPage(ABOUT_MODAL_ID, a.aboutModal, true, false).
		AddPage(GAME_MODAL_ID, a.gameView.Modal, true, false).
		AddPage(CHARACTER_MODAL_ID, a.characterView.Modal, true, false).
		AddPage(ATTRIBUTE_MODAL_ID, a.attributeView.Modal, true, false).
		AddPage(SESSION_MODAL_ID, a.sessionView.Modal, true, false).
		AddPage(TAG_MODAL_ID, a.tagView.Modal, true, false).
		AddPage(DICE_MODAL_ID, a.diceView.Modal, true, false).
		AddPage(SEARCH_MODAL_ID, a.searchView.Modal, true, false).
		AddPage(ORACLE_MODAL_ID, a.oracleView.Modal, true, false).
		AddPage(ORACLE_FORM_MODAL_ID, a.oracleView.FormModal, true, false).
		AddPage(SNIPPET_MODAL_ID, a.snippetView.Modal, true, false).
		AddPage(SNIPPET_FORM_MODAL_ID, a.snippetView.FormModal, true, false).
		AddPage(FILE_MODAL_ID, a.fileView.Modal, true, false).
		AddPage(HELP_MODAL_ID, a.helpModal, true, false).
		AddPage(CONFIRM_MODAL_ID, a.confirmModal, true, false) // Confirm always on top
	// a.pages.SetBackgroundColor(tcell.ColorDefault)

	// Create notification flex (initially hidden - just shows pages)
	a.notificationFlex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.pages, 0, 1, true)

	// Create notification system (after notificationFlex and pages are created)
	a.notification = NewNotification(a.notificationFlex, a.pages, a.Application)

	// Root flex that can show/hide notification
	a.rootFlex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.notificationFlex, 0, 1, true)

	a.SetRoot(a.rootFlex, true).SetFocus(a.gameView.Tree)
	a.SetAfterDrawFunc(sharedui.HideControlCodes)
	a.setupKeyBindings()

	// Load initial game data
	a.gameView.Refresh()
	a.characterView.RefreshTree()
}

// updateFooterHelp shows the keys for what has focus above the ones which work everywhere.
// Put the most useful keys first since the end is cut off in narrow terminals.
func (a *App) updateFooterHelp(entries []helpEntry) {
	a.footer.SetText(helpBar(entries) + "\n" + helpBar([]helpEntry{
		{"Ctrl+R", "Roll"},
		{"Ctrl+P", "Tables"},
		{"Tab", "Navigate"},
		{"F1", "About"},
		{"Ctrl+Q", "Quit"},
	}))
}

func (a *App) SetModalHelpMessage(form sharedui.DataForm) {
	entries := []helpEntry{
		{"Ctrl+S", "Save"},
		{"Esc", "Cancel"},
	}
	a.updateFooterHelp(entries)
}

func (a *App) setupKeyBindings() {
	a.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		sessionPane := a.sessionView.FocusTarget()
		switchable := []tview.Primitive{a.gameView.Tree, sessionPane, a.characterView.CharTree, a.attributeView.Table}
		switch event.Key() {
		case tcell.KeyCtrlP:
			if !a.isPageVisible(ORACLE_MODAL_ID) {
				a.HandleEvent(&OracleShowEvent{
					BaseEvent: BaseEvent{action: ORACLE_SHOW},
				})
				return nil
			}
		case tcell.KeyCtrlR:
			if !a.isPageVisible(DICE_MODAL_ID) {
				a.HandleEvent(&DiceShowEvent{
					BaseEvent: BaseEvent{action: DICE_SHOW},
				})
				return nil
			}
		case tcell.KeyCtrlQ:
			a.Autosave()
			a.oracleView.AutosaveContent()
			a.Stop()
			return nil
		case tcell.KeyCtrlG:
			if slices.Contains(switchable, a.GetFocus()) {
				a.SetFocus(a.gameView.Tree)
				return nil
			}
		case tcell.KeyCtrlC:
			// Always consume Ctrl+C to prevent terminal signal handling
			if slices.Contains(switchable, a.GetFocus()) {
				a.SetFocus(a.characterView.CharTree)
			}
			return nil
		case tcell.KeyCtrlS:
			if slices.Contains(switchable, a.GetFocus()) {
				a.SetFocus(a.attributeView.Table)
				return nil
			}
		case tcell.KeyCtrlL:
			if slices.Contains(switchable, a.GetFocus()) {
				a.SetFocus(sessionPane)
				return nil
			}
		case tcell.KeyF1:
			a.showAbout()
			return nil
		case tcell.KeyTab:
			// When tabbing on the main view, capture it and set focus properly.
			// When tabbing elsewhere, send the event onward for it to be handled.
			currentFocus := a.GetFocus()
			switch currentFocus {
			case a.gameView.Tree:
				a.SetFocus(sessionPane)
				return nil
			case sessionPane:
				a.SetFocus(a.characterView.CharTree)
				return nil
			case a.characterView.CharTree:
				a.SetFocus(a.attributeView.Table)
				return nil
			case a.attributeView.Table:
				a.SetFocus(a.gameView.Tree)
				return nil
			}
			// If focus is not on main views (ie. in a modal), let Tab work normally
			return event
		case tcell.KeyBacktab:
			currentFocus := a.GetFocus()
			switch currentFocus {
			case a.gameView.Tree:
				a.SetFocus(a.attributeView.Table)
				return nil
			case sessionPane:
				a.SetFocus(a.gameView.Tree)
				return nil
			case a.characterView.CharTree:
				a.SetFocus(sessionPane)
				return nil
			case a.attributeView.Table:
				a.SetFocus(a.characterView.CharTree)
				return nil
			}
			// If focus is not on main views (ie. in a modal), let Tab work normally
			return event
		}

		return event
	})
}

func (a *App) showAbout() {
	a.pages.ShowPage(ABOUT_MODAL_ID)
}

// printURL leaves the app to print the address as plain terminal text until the user presses Enter.
// Some terminals can't click or copy the whole address when it wraps inside of the app.
func (a *App) printURL(url string) {
	a.Suspend(func() {
		// Ctrl+C would normally close the app here, and it's easy to press when trying to copy
		signal.Ignore(os.Interrupt)
		defer signal.Reset(os.Interrupt)

		fmt.Printf("\nOpen this address in your browser:\n\n%s\n\nPress Enter to return to SoloTerm ", url)
		bufio.NewReader(os.Stdin).ReadString('\n')
	})
}

// aboutText builds the text for the about modal. newRelease is nil when the app is up to date.
func (a *App) aboutText(newRelease *updater.Release) string {
	versionText := "Version " + a.info.Version + "\n\n"
	if newRelease != nil {
		versionText += "Version " + newRelease.Version + " is available\n" + newRelease.URL + "\n\n"
	}

	return "SoloTerm - Solo RPG Session Logger\n\n" +
		"By Squidhead Games\n" +
		"https://squidhead-games.itch.io\n\n" +
		versionText +
		"Config: " + a.info.ConfigFile + "\n" +
		"Database: " + a.info.DatabasePath + "\n" +
		"Log: " + a.info.LogFile + "\n\n" +
		"Lonelog by Loreseed Workshop\n" +
		"https://zeruhur.itch.io/lonelog"
}

// StartUpdateCheck looks for a newer release in the background and tells the user if there is one.
func (a *App) StartUpdateCheck(checker *updater.Checker) {
	go func() {
		time.Sleep(3 * time.Second)
		release, err := checker.NewerRelease(a.info.Version)
		if err != nil {
			log.Printf("Update check: %v", err)
			return
		}
		if release == nil {
			return
		}
		a.QueueUpdateDraw(func() {
			a.HandleEvent(&UpdateAvailableEvent{
				BaseEvent: BaseEvent{action: UPDATE_AVAILABLE},
				Release:   release,
			})
		})
	}()
}

func (a *App) handleUpdateAvailable(e *UpdateAvailableEvent) {
	a.aboutModal.SetText(a.aboutText(e.Release))
	a.notification.ShowFor(NotificationInfo,
		fmt.Sprintf("Version %s is available (you have %s). Press F1 for details.", e.Release.Version, a.info.Version),
		8*time.Second)
}

func (a *App) handleShowHelp(e *ShowHelpEvent) {
	a.helpModal.Show(e.Title, e.Text, e.ReturnFocus)
	a.pages.ShowPage(HELP_MODAL_ID)
	a.SetFocus(a.helpModal)
}

func (a *App) handleCloseHelp(e *CloseHelpEvent) {
	a.pages.HidePage(HELP_MODAL_ID)
	a.SetFocus(a.helpModal.returnFocus)
}

func (a *App) isPageVisible(pageID string) bool {
	return slices.Contains(a.pages.GetPageNames(true), pageID)
}

func (a *App) CurrentGame() *game.Game {
	return a.gameView.currentGame
}

func (a *App) CurrentSession() *session.Session {
	return a.sessionView.currentSession
}

func (a *App) Autosave() {
	sv := a.sessionView
	if !sv.isDirty {
		return
	}
	if sv.IsNotesMode() {
		g := a.CurrentGame()
		if g == nil {
			return
		}
		content := sv.TextArea.GetText()
		if err := a.gameView.gameService.SaveNotes(g.ID, content); err != nil {
			a.notification.ShowError(fmt.Sprintf("Autosave failed: %v", err))
			return
		}
		g.Notes = content
		sv.isDirty = false
		sv.updateTitle()
		sv.stopAutosave()
		return
	}
	if sv.currentSession == nil {
		return
	}
	sv.currentSession.Content = sv.TextArea.GetText()
	if _, err := sv.sessionService.Save(sv.currentSession); err != nil {
		a.notification.ShowError(fmt.Sprintf("Autosave failed: %v", err))
		return
	}
	sv.isDirty = false
	sv.updateTitle()
	sv.stopAutosave()
}

func (a *App) GetSelectedCharacterID() *int64 {
	return a.characterView.GetSelectedCharacterID()
}

func (a *App) HandleEvent(event Event) {
	switch event.Action() {
	case GAME_SAVED:
		dispatch(event, a.handleGameSaved)
	case GAME_CANCEL:
		dispatch(event, a.handleGameCancel)
	case GAME_DELETE_CONFIRM:
		dispatch(event, a.handleGameDeleteConfirm)
	case GAME_DELETED:
		dispatch(event, a.handleGameDeleted)
	case GAME_DELETE_FAILED:
		dispatch(event, a.handleGameDeleteFailed)
	case GAME_SHOW_EDIT:
		dispatch(event, a.handleGameShowEdit)
	case GAME_SHOW_NEW:
		dispatch(event, a.handleGameShowNew)
	case GAME_NOTES_SELECTED:
		dispatch(event, a.handleGameNotesSelected)
	case CHARACTER_SAVED:
		dispatch(event, a.handleCharacterSaved)
	case CHARACTER_CANCEL:
		dispatch(event, a.handleCharacterCancel)
	case CHARACTER_DELETE_CONFIRM:
		dispatch(event, a.handleCharacterDeleteConfirm)
	case CHARACTER_DELETED:
		dispatch(event, a.handleCharacterDeleted)
	case CHARACTER_DELETE_FAILED:
		dispatch(event, a.handleCharacterDeleteFailed)
	case CHARACTER_DUPLICATE_CONFIRM:
		dispatch(event, a.handleCharacterDuplicateConfirm)
	case CHARACTER_DUPLICATED:
		dispatch(event, a.handleCharacterDuplicated)
	case CHARACTER_DUPLICATE_FAILED:
		dispatch(event, a.handleCharacterDuplicateFailed)
	case CHARACTER_SHOW_NEW:
		dispatch(event, a.handleCharacterShowNew)
	case CHARACTER_SHOW_EDIT:
		dispatch(event, a.handleCharacterShowEdit)
	case CHARACTER_OPEN_FULL_SHEET:
		dispatch(event, a.handleCharacterOpenFullSheet)
	case ATTRIBUTE_SAVED:
		dispatch(event, a.handleAttributeSaved)
	case ATTRIBUTE_CANCEL:
		dispatch(event, a.handleAttributeCancel)
	case ATTRIBUTE_DELETE_CONFIRM:
		dispatch(event, a.handleAttributeDeleteConfirm)
	case ATTRIBUTE_DELETED:
		dispatch(event, a.handleAttributeDeleted)
	case ATTRIBUTE_DELETE_FAILED:
		dispatch(event, a.handleAttributeDeleteFailed)
	case ATTRIBUTE_SHOW_NEW:
		dispatch(event, a.handleAttributeShowNew)
	case ATTRIBUTE_SHOW_EDIT:
		dispatch(event, a.handleAttributeShowEdit)
	case ATTRIBUTE_REORDER:
		dispatch(event, a.handleAttributeReorder)
	case TAG_SELECTED:
		dispatch(event, a.handleTagSelected)
	case TAG_CANCEL:
		dispatch(event, a.handleTagCancelled)
	case TAG_SHOW:
		dispatch(event, a.handleTagShow)
	case SHOW_HELP:
		dispatch(event, a.handleShowHelp)
	case CLOSE_HELP:
		dispatch(event, a.handleCloseHelp)
	case SESSION_SHOW_NEW:
		dispatch(event, a.handleSessionShowNew)
	case SESSION_CANCEL:
		dispatch(event, a.handleSessionCancelled)
	case SESSION_SELECTED:
		dispatch(event, a.handleSessionSelected)
	case SESSION_SAVED:
		dispatch(event, a.handleSessionSaved)
	case SESSION_SHOW_EDIT:
		dispatch(event, a.handleSessionShowEdit)
	case SESSION_DELETE_CONFIRM:
		dispatch(event, a.handleSessionDeleteConfirm)
	case SESSION_DELETED:
		dispatch(event, a.handleSessionDeleted)
	case SESSION_DELETE_FAILED:
		dispatch(event, a.handleSessionDeleteFailed)
	case SESSION_SHOW_IMPORT:
		dispatch(event, a.handleSessionShowImport)
	case SESSION_SHOW_EXPORT:
		dispatch(event, a.handleSessionShowExport)
	case FILE_IMPORT:
		dispatch(event, a.handleFileImport)
	case FILE_EXPORT:
		dispatch(event, a.handleFileExport)
	case FILE_IMPORT_DONE:
		dispatch(event, a.handleFileImportDone)
	case FILE_EXPORT_DONE:
		dispatch(event, a.handleFileExportDone)
	case FILE_FORM_CANCEL:
		dispatch(event, a.handleFileFormCancelled)
	case UPDATE_AVAILABLE:
		dispatch(event, a.handleUpdateAvailable)
	case DICE_SHOW:
		dispatch(event, a.handleDiceShow)
	case DICE_CANCEL:
		dispatch(event, a.handleDiceCancelled)
	case DICE_INSERT_RESULT:
		dispatch(event, a.handleDiceInsertResult)
	case SEARCH_SHOW:
		dispatch(event, a.handleSearchShow)
	case SEARCH_CANCEL:
		dispatch(event, a.handleSearchCancelled)
	case SEARCH_SELECT_RESULT:
		dispatch(event, a.handleSearchSelectResult)
	case ORACLE_SHOW:
		dispatch(event, a.handleOracleShow)
	case ORACLE_CANCEL:
		dispatch(event, a.handleOracleCancel)
	case ORACLE_SHOW_NEW:
		dispatch(event, a.handleOracleShowNew)
	case ORACLE_SHOW_EDIT:
		dispatch(event, a.handleOracleShowEdit)
	case ORACLE_SAVED:
		dispatch(event, a.handleOracleSaved)
	case ORACLE_DELETE_CONFIRM:
		dispatch(event, a.handleOracleDeleteConfirm)
	case ORACLE_DELETED:
		dispatch(event, a.handleOracleDeleted)
	case ORACLE_DELETE_FAILED:
		dispatch(event, a.handleOracleDeleteFailed)
	case ORACLE_SHOW_IMPORT:
		dispatch(event, a.handleOracleShowImport)
	case ORACLE_SHOW_EXPORT:
		dispatch(event, a.handleOracleShowExport)
	case ORACLE_REORDER:
		dispatch(event, a.handleOracleReorder)
	case SNIPPET_SHOW:
		dispatch(event, a.handleSnippetShow)
	case SNIPPET_CANCEL:
		dispatch(event, a.handleSnippetCancel)
	case SNIPPET_SHOW_NEW:
		dispatch(event, a.handleSnippetShowNew)
	case SNIPPET_SHOW_EDIT:
		dispatch(event, a.handleSnippetShowEdit)
	case SNIPPET_FORM_CANCEL:
		dispatch(event, a.handleSnippetFormCancel)
	case SNIPPET_SAVED:
		dispatch(event, a.handleSnippetSaved)
	case SNIPPET_DELETE_CONFIRM:
		dispatch(event, a.handleSnippetDeleteConfirm)
	case SNIPPET_DELETED:
		dispatch(event, a.handleSnippetDeleted)
	case SNIPPET_DELETE_FAILED:
		dispatch(event, a.handleSnippetDeleteFailed)
	case SNIPPET_REORDER:
		dispatch(event, a.handleSnippetReorder)
	case SNIPPET_USE:
		dispatch(event, a.handleSnippetUse)
	}
}

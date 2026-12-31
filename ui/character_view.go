package ui

import (
	"fmt"
	syslog "log"
	"maps"
	"slices"
	"soloterm/domain/character"
	sharedui "soloterm/shared/ui"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// CharacterView provides character and attribute UI operations
type CharacterView struct {
	app         *App
	charService *character.Service
	helper      *CharacterViewHelper
	// ReturnFocus is used to remember which area of the main application
	// had focus before initiating a process like editing or duplicating a character
	ReturnFocus tview.Primitive

	// Used to expand the system in the tree after deleting a character in the system
	expandSystem *string

	// Remember the selected character
	selectedCharacterID *int64

	// UI Components
	CharTree  *tview.TreeView
	InfoView  *tview.TextView
	Form      *CharacterForm
	Modal     *tview.Flex
	formModal *sharedui.FormModal
	CharPane  *tview.Frame

	// Holds the character info and attributes
	charDetails *tview.Flex
}

// NewCharacterView creates a new character view helper
func NewCharacterView(app *App, charService *character.Service) *CharacterView {
	characterView := &CharacterView{app: app, charService: charService, helper: NewCharacterViewHelper(charService)}
	characterView.Setup()
	return characterView
}

// Setup initializes all character-related UI components
func (cv *CharacterView) Setup() {
	cv.setupCharacterForm()
	cv.setupCharacterTree()
	cv.setupCharacterInfo()
	cv.setupCharacterPane()
	cv.setupCharacterModal()
	cv.setupFocusHandlers()
}

// SetReturnFocus sets where focus should return after the modal closes
func (cv *CharacterView) SetReturnFocus(focus tview.Primitive) {
	cv.ReturnFocus = focus
}

func (cv *CharacterView) setupCharacterForm() {
	cv.Form = NewCharacterForm()
}

func (cv *CharacterView) setupCharacterPane() {
	// Character pane combining info and attributes
	cv.charDetails = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(cv.InfoView, 4, 0, false).               // Resized to fit the character info
		AddItem(cv.app.attributeView.Table, 0, 2, false) // Proportional height (larger weight - gets 2x space)

	cv.CharPane = tview.NewFrame(cv.charDetails).
		SetBorders(0, 0, 0, 0, 1, 1)
	cv.CharPane.SetTitle(" [::b]Character Sheet ([" + Style.HelpKeyTextColor + "]Ctrl+S[" + Style.NormalTextColor + "]) ").
		SetTitleAlign(tview.AlignLeft).
		SetBorder(true)

	cv.CharPane.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyF12:
			cv.app.attributeView.ShowHelpModal()
			return nil
		case tcell.KeyRune:
			if event.Rune() == 'o' {
				cv.OpenFullSheet()
				return nil
			}
		}

		return event
	})
}

// setupCharacterTree configures the character tree view
func (cv *CharacterView) setupCharacterTree() {
	cv.CharTree = tview.NewTreeView()
	cv.CharTree.SetBorder(true).
		SetTitle(" [::b]Characters ([" + Style.HelpKeyTextColor + "]Ctrl+C[" + Style.NormalTextColor + "]) ").
		SetTitleAlign(tview.AlignLeft)

	// Set up selection handler for the tree
	cv.CharTree.SetSelectedFunc(func(node *tview.TreeNode) {
		// If node has children (it's a system), expand/collapse it
		if len(node.GetChildren()) > 0 {
			node.SetExpanded(!node.IsExpanded())
			return
		}

		// Pull the data from the tree view
		treeRef := node.GetReference()
		if treeRef != nil {
			ref, ok := treeRef.(int64)
			if ok {
				cv.selectedCharacterID = &ref
			}
		}

		cv.RefreshDisplay()
		cv.app.attributeView.Table.ScrollToBeginning()
		cv.showTreeFooterHelp()
	})

	// Set up input capture for character tree - Ctrl+N to add character
	cv.CharTree.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'e':
				if cv.GetSelectedCharacterID() != nil {
					cv.RefreshDisplay()
					cv.ShowEditCharacterModal()
					return nil
				}
			case 'd':
				if cv.GetSelectedCharacterID() != nil {
					cv.RefreshDisplay()
					cv.HandleDuplicate()
					return nil
				}
			case 'n':
				cv.ShowModal()
				return nil
			case 'o':
				cv.OpenFullSheet()
				return nil
			}
		}
		return event
	})
}

// setupCharacterInfo configures the character info view
func (cv *CharacterView) setupCharacterInfo() {
	cv.InfoView = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(false).
		SetWrap(false). // each line of info stays on its own row
		SetText("")
}

// setupCharacterModal configures the character form modal
func (cv *CharacterView) setupCharacterModal() {
	// Set up handlers
	cv.Form.SetupHandlers(
		cv.HandleSave,
		cv.HandleCancel,
		cv.HandleDelete,
	)

	cv.formModal = sharedui.NewFormModal(cv.Form, 15)
	cv.Modal = cv.formModal.Modal

	cv.Form.SetFocusFunc(func() {
		cv.app.SetModalHelpMessage(*cv.Form.DataForm)
		cv.formModal.SetBorderColor(Style.BorderFocusColor)
	})

	cv.Form.SetBlurFunc(func() {
		cv.formModal.SetBorderColor(Style.BorderColor)
	})
}

// setupFocusHandlers configures focus event handlers
func (cv *CharacterView) setupFocusHandlers() {
	cv.CharTree.SetFocusFunc(func() {
		cv.SetReturnFocus(cv.CharTree)
		cv.showTreeFooterHelp()
		cv.CharTree.SetBorderColor(Style.BorderFocusColor)
	})
	cv.CharTree.SetBlurFunc(func() {
		cv.CharTree.SetBorderColor(Style.BorderColor)
	})

	cv.CharPane.SetFocusFunc(func() {
		cv.SetReturnFocus(cv.app.attributeView.Table)
		cv.showSheetFooterHelp()
		cv.CharPane.SetBorderColor(Style.BorderFocusColor)
	})
	cv.CharPane.SetBlurFunc(func() {
		cv.CharPane.SetBorderColor(Style.BorderColor)
	})
}

// showTreeFooterHelp shows the keys for the character tree in the footer
func (cv *CharacterView) showTreeFooterHelp() {
	entries := []helpEntry{{"↑/↓", "Navigate"}, {"Space/Enter", "Select"}}
	entries = append(entries, cv.fullSheetHelp()...)
	entries = append(entries, helpEntry{"n", "New"}, helpEntry{"e", "Edit"}, helpEntry{"d", "Duplicate"})
	cv.app.updateFooterHelp(helpBar("Characters", entries))
}

// showSheetFooterHelp shows the keys for the character sheet in the footer
func (cv *CharacterView) showSheetFooterHelp() {
	entries := []helpEntry{{"↑/↓/←/→", "Scroll"}}
	entries = append(entries, cv.fullSheetHelp()...)
	entries = append(entries, helpEntry{"F12", "Help"}, helpEntry{"e", "Edit"}, helpEntry{"n", "New"}, helpEntry{"u/d", "Move Up/Down"})
	cv.app.updateFooterHelp(helpBar("Sheet", entries))
}

// fullSheetHelp returns the key for opening the full sheet if the selected character links to one
func (cv *CharacterView) fullSheetHelp() []helpEntry {
	char := cv.GetSelectedCharacter()
	if char == nil || char.SheetURL == "" {
		return nil
	}
	return []helpEntry{{"o", "Full Sheet"}}
}

// Refresh reloads and displays everything character related
func (cv *CharacterView) Refresh() {
	cv.RefreshTree()
	cv.RefreshDisplay()
}

func (cv *CharacterView) GetSelectedCharacterID() *int64 {
	return cv.selectedCharacterID
}

// RefreshTree reloads the character tree from the database
func (cv *CharacterView) RefreshTree() {
	// Remember the current selection, if there is one.
	selectedCharacterID := cv.GetSelectedCharacterID()

	root := cv.CharTree.GetRoot()
	if root == nil {
		root = tview.NewTreeNode("Systems").SetColor(Style.TopTreeNodeColor).SetSelectable(false)
		cv.CharTree.SetRoot(root).SetCurrentNode(root)
	}
	root.ClearChildren()

	// Load all characters from database
	charsBySystem, err := cv.helper.LoadCharacters()
	if err != nil {
		// Show error in tree
		errorNode := tview.NewTreeNode("Error loading characters: " + err.Error()).
			SetColor(Style.ErrorMessageColor)
		root.AddChild(errorNode)
		return
	}

	if len(charsBySystem) == 0 {
		// No characters yet
		placeholder := tview.NewTreeNode("(No Characters Yet - Press n to Add)").
			SetColor(Style.EmptyStateMessageColor)
		root.AddChild(placeholder)
		return
	}

	// Map access is random. Retrieve the keys from the map (systems), then sort them.
	keys := slices.Collect(maps.Keys(charsBySystem))
	sort.Strings(keys)

	// Loop over the keys (systems) and add them and their respective characters to the tree
	for _, system := range keys {
		// Create system node
		systemNode := tview.NewTreeNode(tview.Escape(system)).
			SetColor(Style.ParentTreeNodeColor).
			SetSelectable(true).
			SetExpanded(false)
		root.AddChild(systemNode)

		// If there's an expandSystem set, expand this node if it matches
		if cv.expandSystem != nil && system == *cv.expandSystem {
			systemNode.SetExpanded(true)
		}

		// Add character nodes under the system
		for _, c := range charsBySystem[system] {
			charNode := tview.NewTreeNode(tview.Escape(c.Name)).
				SetReference(c.ID).
				SetColor(Style.ChildTreeNodeColor).
				SetSelectable(true)
			systemNode.AddChild(charNode)

			// If this character is currently selected, then select them in the tree
			if selectedCharacterID != nil && c.ID == *selectedCharacterID {
				cv.CharTree.SetCurrentNode(charNode)
				systemNode.SetExpanded(true)
			}
		}
	}

	// Clean up state variables
	cv.expandSystem = nil
}

func (cv *CharacterView) SelectCharacter(charID int64) {
	if cv.CharTree.GetRoot() == nil {
		return
	}

	var foundNode *tview.TreeNode
	cv.CharTree.GetRoot().Walk(func(node, parent *tview.TreeNode) bool {
		ref := node.GetReference()
		if ref != nil {
			if id, ok := ref.(int64); ok && id == charID {
				foundNode = node
				return false // Stop walking children of this node
			}
		}
		return true // Continue walking
	})

	if foundNode != nil {
		cv.CharTree.SetCurrentNode(foundNode)
		cv.selectedCharacterID = &charID
	}
}

// RefreshDisplay updates the character info and attributes display
func (cv *CharacterView) RefreshDisplay() {
	char := cv.GetSelectedCharacter()
	if char == nil {
		return
	}

	// Display character info
	cv.displayCharacterInfo(char)

	cv.InfoView.ScrollToBeginning()

	// Load and display attributes
	cv.app.attributeView.LoadAndDisplay(*cv.GetSelectedCharacterID())
}

// displayCharacterInfo displays character information in the character info view
func (cv *CharacterView) displayCharacterInfo(char *character.Character) {
	lines := []string{
		"[" + Style.ContextLabelTextColor + "::b]" + tview.Escape(char.Name) + "[-::-]",
		characterInfoLine("System", tview.Escape(char.System)),
		characterInfoLine("Role/Class", tview.Escape(char.Role)),
		characterInfoLine("Species/Race", tview.Escape(char.Species)),
	}
	if char.SheetURL != "" {
		lines = append(lines, characterInfoLine("Full Sheet", sharedui.LinkURLs(char.SheetURL)))
	}
	cv.InfoView.SetText(strings.Join(lines, "\n"))

	// Resize the info to fit, leaving the rest of the pane for the attributes
	cv.charDetails.ResizeItem(cv.InfoView, len(lines), 0)
}

// characterInfoLine formats a line of character info, with the labels lined up on the right.
func characterInfoLine(label, value string) string {
	return fmt.Sprintf("[%s::bi]%13s[%s::-] %s", Style.HelpKeyTextColor, label+":", Style.NormalTextColor, value)
}

func (cv *CharacterView) GetSelectedCharacter() *character.Character {
	selectedCharacterID := cv.GetSelectedCharacterID()
	if selectedCharacterID == nil {
		return nil
	}

	selectedCharacter, err := cv.charService.GetByID(*selectedCharacterID)
	if err != nil {
		syslog.Printf("Problem loading the character: %s", err)
		return nil
	}

	return selectedCharacter
}

// HandleSave saves the character from the form
func (cv *CharacterView) HandleSave() {
	char := cv.Form.BuildDomain()

	// Validate and save - get the saved character back from the service
	savedChar, err := cv.charService.Save(char)
	if err != nil {
		// Check if it's a validation error
		if sharedui.HandleValidationError(err, cv.Form) {
			return
		}
		cv.app.notification.ShowError("Failed to save character: " + err.Error())
		return
	}

	// Remember the system so it can be expanded when the tree reloads
	cv.expandSystem = &char.System

	// Dispatch event with saved character
	cv.app.HandleEvent(&CharacterSavedEvent{
		BaseEvent: BaseEvent{action: CHARACTER_SAVED},
		Character: savedChar,
	})
}

// HandleCancel cancels character editing
func (cv *CharacterView) HandleCancel() {
	cv.app.HandleEvent(&CharacterCancelledEvent{
		BaseEvent: BaseEvent{action: CHARACTER_CANCEL},
	})
}

func (cv *CharacterView) HandleDuplicate() {
	if cv.GetSelectedCharacterID() == nil {
		cv.app.notification.ShowWarning("Select a character to duplicate")
		return
	}

	// Dispatch event to show confirmation
	cv.app.HandleEvent(&CharacterDuplicateConfirmEvent{
		BaseEvent: BaseEvent{action: CHARACTER_DUPLICATE_CONFIRM},
		Character: cv.GetSelectedCharacter(),
	})
}

// ConfirmDuplicate executes the actual duplication after user confirmation
func (cv *CharacterView) ConfirmDuplicate(characterID int64) {
	// Business logic: Duplicate the character
	char, err := cv.charService.Duplicate(characterID)
	if err != nil {
		// Dispatch failure event with error
		cv.app.HandleEvent(&CharacterDuplicateFailedEvent{
			BaseEvent: BaseEvent{action: CHARACTER_DUPLICATE_FAILED},
			Error:     err,
		})
		return
	}

	// Dispatch success event
	cv.app.HandleEvent(&CharacterDuplicatedEvent{
		BaseEvent: BaseEvent{action: CHARACTER_DUPLICATED},
		Character: char,
	})
}

// HandleDelete deletes the current character
func (cv *CharacterView) HandleDelete() {
	char := cv.Form.BuildDomain()

	// Only delete if it has an ID (exists in database)
	if char.ID == 0 {
		cv.app.HandleEvent(&CharacterCancelledEvent{
			BaseEvent: BaseEvent{action: CHARACTER_CANCEL},
		})
		return
	}

	// Dispatch event to show confirmation
	cv.app.HandleEvent(&CharacterDeleteConfirmEvent{
		BaseEvent: BaseEvent{action: CHARACTER_DELETE_CONFIRM},
		Character: char,
	})
}

// ConfirmDelete executes the actual deletion after user confirmation
func (cv *CharacterView) ConfirmDelete(characterID int64) {
	// Load the character to get the system name. This is needed to expand the
	// section of the tree where the character was displayed, if it still exists
	char, err := cv.charService.GetByID(characterID)
	if err != nil {
		// Dispatch failure event with error
		cv.app.HandleEvent(&CharacterDeleteFailedEvent{
			BaseEvent: BaseEvent{action: CHARACTER_DELETE_FAILED},
			Error:     err,
		})
		return
	}

	cv.expandSystem = &char.System

	// Business logic: Delete the character
	err = cv.charService.Delete(characterID)
	if err != nil {
		// Dispatch failure event with error
		cv.app.HandleEvent(&CharacterDeleteFailedEvent{
			BaseEvent: BaseEvent{action: CHARACTER_DELETE_FAILED},
			Error:     err,
		})
		return
	}

	// Forget the character was selected
	cv.selectedCharacterID = nil

	// Dispatch success event
	cv.app.HandleEvent(&CharacterDeletedEvent{
		BaseEvent: BaseEvent{action: CHARACTER_DELETED},
	})
}

// ShowModal displays the character form modal for creating a new character
func (cv *CharacterView) ShowModal() {
	cv.app.HandleEvent(&CharacterShowNewEvent{
		BaseEvent: BaseEvent{action: CHARACTER_SHOW_NEW},
	})
}

// ShowEditCharacterModal displays the character form modal for editing the selected character
func (cv *CharacterView) ShowEditCharacterModal() {
	if cv.GetSelectedCharacterID() == nil {
		return
	}

	cv.app.HandleEvent(&CharacterShowEditEvent{
		BaseEvent: BaseEvent{action: CHARACTER_SHOW_EDIT},
		Character: cv.GetSelectedCharacter(),
	})
}

// OpenFullSheet opens the link to the selected character's complete sheet
func (cv *CharacterView) OpenFullSheet() {
	char := cv.GetSelectedCharacter()
	if char == nil {
		cv.app.notification.ShowWarning("Select a character to open their full sheet")
		return
	}
	if char.SheetURL == "" {
		cv.app.notification.ShowWarning("No full sheet link. Edit the character to add one.")
		return
	}

	// It's checked when saved, but the database may have come from someone else
	if char.Validate().HasError("full sheet") {
		cv.app.notification.ShowWarning("The full sheet link isn't valid. Edit the character to fix it.")
		return
	}

	cv.app.HandleEvent(&CharacterOpenFullSheetEvent{
		BaseEvent: BaseEvent{action: CHARACTER_OPEN_FULL_SHEET},
		Character: char,
	})
}

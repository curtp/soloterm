package ui

import (
	"regexp"
	"slices"
	"soloterm/domain/character"
	sharedui "soloterm/shared/ui"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// urlRegex matches web addresses, leaving out punctuation that ends a sentence.
var urlRegex = regexp.MustCompile(`https?://[^\s\[\]]*[^\s\[\].,;:!?]`)

// linkURLs turns the web addresses in the text into terminal links. The terminal gets the
// whole address, so it can be opened even when only part of it fits on the screen.
func linkURLs(text string) string {
	return urlRegex.ReplaceAllString(text, "[::u:$0]$0[::U:-]")
}

// AttributeView provides attribute UI operations
type AttributeView struct {
	app         *App
	attrService *character.AttributeService
	attrOrder   []int64
	Table       *tview.Table
	Form        *AttributeForm
	Modal       *tview.Flex
	formModal   *sharedui.FormModal
}

// NewAttributeView creates a new attribute view
func NewAttributeView(app *App, attrService *character.AttributeService) *AttributeView {
	av := &AttributeView{
		app:         app,
		attrService: attrService,
	}
	av.Setup()
	return av
}

// Setup initializes all attribute-related UI components
func (av *AttributeView) Setup() {
	av.setupForm()
	av.setupTable()
	av.setupModal()
}

func (av *AttributeView) setupForm() {
	av.Form = NewAttributeForm()
}

// setupTable configures the attribute table
func (av *AttributeView) setupTable() {
	av.Table = tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false). // Make rows selectable
		SetFixed(1, 0)              // Fix the header and divider rows

	av.Table.SetSelectedStyle(tcell.Style{}.Background(tcell.ColorAqua).Foreground(tcell.ColorBlack))

	av.Table.SetBorder(false)

	// Set up input capture for attribute table
	av.Table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if av.app.GetSelectedCharacterID() == nil {
			av.app.notification.ShowWarning("Select a character before editing the sheet")
			return nil
		}

		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'n':
				av.ShowNewModal()
				return nil
			case 'e':
				attr := av.GetSelected()
				if attr != nil {
					av.ShowEditModal(attr)
				}
				return nil
			// u: move up, d: move down.
			// Headers/standalones (position 0) move their entire group.
			// Children (position > 0) move within their group only.
			case 'u':
				attr := av.GetSelected()
				if attr != nil {
					av.app.HandleEvent(&AttributeReorderEvent{
						BaseEvent:   BaseEvent{action: ATTRIBUTE_REORDER},
						AttributeID: attr.ID, CharacterID: attr.CharacterID, Direction: -1,
					})
				}
				return nil
			case 'd':
				attr := av.GetSelected()
				if attr != nil {
					av.app.HandleEvent(&AttributeReorderEvent{
						BaseEvent:   BaseEvent{action: ATTRIBUTE_REORDER},
						AttributeID: attr.ID, CharacterID: attr.CharacterID, Direction: 1,
					})
				}
				return nil
			}
		}

		return event
	})
}

// setupModal configures the attribute form modal
func (av *AttributeView) setupModal() {
	// Set up handlers
	av.Form.SetupHandlers(
		av.HandleSave,
		av.HandleCancel,
		av.HandleDelete,
	)

	av.formModal = sharedui.NewFormModal(av.Form, 11).SetHelpRows(3)
	av.Modal = av.formModal.Modal

	av.Form.SetFocusFunc(func() {
		av.app.SetModalHelpMessage(*av.Form.DataForm)
		av.formModal.SetBorderColor(Style.BorderFocusColor)
	})

	av.Form.SetBlurFunc(func() {
		av.formModal.SetBorderColor(Style.BorderColor)
	})
}

// LoadAndDisplay loads and displays attributes for a character
func (av *AttributeView) LoadAndDisplay(characterID int64) {
	// Load attributes for this character
	attrs, err := av.attrService.GetForCharacter(characterID)
	if err != nil {
		attrs = []*character.Attribute{}
	}

	// Clear and repopulate attribute table
	av.Table.Clear()
	// Clear the array of attribute IDs
	av.attrOrder = nil

	// Add header row
	av.Table.SetCell(0, 0, tview.NewTableCell("").
		SetTextColor(tcell.ColorYellow).
		SetAlign(tview.AlignLeft).
		SetSelectable(false))
	av.Table.SetCell(0, 1, tview.NewTableCell("").
		SetTextColor(tcell.ColorYellow).
		SetAlign(tview.AlignLeft).
		SetSelectable(false))

	// Add attribute rows (starting from row 1)
	for i, attr := range attrs {
		// Put the attribute ID in the attrOrder array to track what attribute is where.
		av.attrOrder = append(av.attrOrder, attr.ID)

		name := tview.Escape(attr.Name)

		if attr.PositionInGroup > 0 && attr.GroupCount > 1 && attr.GroupCountAfterZero > 0 {
			name = " " + name
		} else {
			if attr.PositionInGroup == 0 && attr.GroupCount > 1 && attr.GroupCountAfterZero > 0 {
				name = "[::u]" + name + "[::-]"
			}
		}

		row := i + 1
		av.Table.SetCell(row, 0, tview.NewTableCell(name).
			SetTextColor(tcell.ColorWhite).
			SetAlign(tview.AlignLeft).
			SetExpansion(0))
		av.Table.SetCell(row, 1, tview.NewTableCell(linkURLs(tview.Escape(attr.Value))).
			SetTextColor(tcell.ColorWhite).
			SetAlign(tview.AlignLeft).
			SetExpansion(1))
	}

	// Show message if no attributes
	if len(attrs) == 0 {
		av.Table.SetCell(2, 0, tview.NewTableCell("(No Entries - n to Add)").
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignCenter).
			SetExpansion(2))
	}
}

// Select selects an attribute by ID in the table
func (av *AttributeView) Select(attributeID int64) {
	// Get the index of the attribute ID to select
	index := slices.Index(av.attrOrder, attributeID)

	if index != -1 {
		// Add 1 to the index to account for the header row
		av.Table.Select(index+1, 0)
	}
}

// GetSelected returns the currently selected attribute
func (av *AttributeView) GetSelected() *character.Attribute {
	if av.app.GetSelectedCharacterID() == nil {
		return nil
	}

	// Load the attribute which is currently selected
	row, _ := av.Table.GetSelection()
	attrs, _ := av.attrService.GetForCharacter(*av.app.GetSelectedCharacterID())
	attrIndex := row - 1
	if attrIndex >= 0 && attrIndex < len(attrs) {
		return attrs[attrIndex]
	}

	return nil
}

// HandleSave saves the attribute from the form
func (av *AttributeView) HandleSave() {
	attr := av.Form.BuildDomain()

	// Validate and save
	savedAttr, err := av.attrService.Save(attr)
	if err != nil {
		// Check if it's a validation error
		if sharedui.HandleValidationError(err, av.Form) {
			return
		}
		av.app.notification.ShowError("Failed to save entry: " + err.Error())
		return
	}

	// Dispatch event with saved attribute
	av.app.HandleEvent(&AttributeSavedEvent{
		BaseEvent: BaseEvent{action: ATTRIBUTE_SAVED},
		Attribute: savedAttr,
	})
}

// HandleCancel cancels attribute editing
func (av *AttributeView) HandleCancel() {
	av.app.HandleEvent(&AttributeCancelledEvent{
		BaseEvent: BaseEvent{action: ATTRIBUTE_CANCEL},
	})
}

// HandleDelete deletes the current attribute
func (av *AttributeView) HandleDelete() {
	attr := av.Form.BuildDomain()

	// Only delete if it has an ID (exists in database)
	if attr.ID == 0 {
		av.app.HandleEvent(&AttributeCancelledEvent{
			BaseEvent: BaseEvent{action: ATTRIBUTE_CANCEL},
		})
		return
	}

	// Dispatch event to show confirmation
	av.app.HandleEvent(&AttributeDeleteConfirmEvent{
		BaseEvent: BaseEvent{action: ATTRIBUTE_DELETE_CONFIRM},
		Attribute: attr,
	})
}

// ConfirmDelete executes the actual deletion after user confirmation
func (av *AttributeView) ConfirmDelete(attributeID int64) {
	// Business logic: Delete the attribute
	err := av.attrService.Delete(attributeID)
	if err != nil {
		// Dispatch failure event with error
		av.app.HandleEvent(&AttributeDeleteFailedEvent{
			BaseEvent: BaseEvent{action: ATTRIBUTE_DELETE_FAILED},
			Error:     err,
		})
		return
	}

	// Dispatch success event
	av.app.HandleEvent(&AttributeDeletedEvent{
		BaseEvent: BaseEvent{action: ATTRIBUTE_DELETED},
	})
}

// ShowEditModal displays the attribute form modal for editing an existing attribute
func (av *AttributeView) ShowEditModal(attr *character.Attribute) {
	if attr == nil {
		return
	}

	av.app.HandleEvent(&AttributeShowEditEvent{
		BaseEvent: BaseEvent{action: ATTRIBUTE_SHOW_EDIT},
		Attribute: attr,
	})
}

// ShowNewModal displays the attribute form modal for creating a new attribute
func (av *AttributeView) ShowNewModal() {
	if av.app.GetSelectedCharacterID() == nil {
		return
	}

	// Get the currently selected attribute to use its group as default
	attr := av.GetSelected()

	av.app.HandleEvent(&AttributeShowNewEvent{
		BaseEvent:         BaseEvent{action: ATTRIBUTE_SHOW_NEW},
		CharacterID:       *av.app.GetSelectedCharacterID(),
		SelectedAttribute: attr, // Pass selected attribute for default values
	})
}

// ShowHelpModal displays the character sheet help modal
func (av *AttributeView) ShowHelpModal() {
	av.app.HandleEvent(&ShowHelpEvent{
		BaseEvent:   BaseEvent{action: SHOW_HELP},
		Title:       "Character Sheet Help",
		ReturnFocus: av.Table,
		Text: strings.NewReplacer(
			"[yellow]", "["+Style.HelpKeyTextColor+"]",
			"[white]", "["+Style.NormalTextColor+"]",
			"[green]", "["+Style.HelpSectionColor+"]",
		).Replace(`Scroll Down To View All Help Options

[green]What to Track?[white]

It's recommended to only track the bare essentials like health, or key pieces of information that may change during the adventure. Short names and values are recommended.

If the complete character sheet is online, edit the character and add a link to it as the Full Sheet.

[yellow]o[white]  Open the full sheet in your browser

[green]Sheet Entries[white]

[yellow]Name[white]: Name of the entry (HP, XP, Level). May be the name of a section header (Skills, Gear, Stats)
[yellow]Value[white]: Value to assign to the entry (10/10, 2, +2). It may be blank.
[yellow]Section[white]: Pick "- New -" to create a new section or pick an existing section to add the entry to.

[yellow]n[white]  Add a new entry
[yellow]e[white]  Edit the selected entry

[green]Moving Entries[white]

[yellow]u / d[white]  Move entry up or down.

Underlined entries (section headers) move with all their entries as a group.

Indented entries move within their section only.

To move an entry to a different section, edit it ([yellow]e[white]) and choose a new section.
`),
	})
}

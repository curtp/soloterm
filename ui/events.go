package ui

import (
	"soloterm/domain/character"
	"soloterm/domain/game"
	"soloterm/domain/oracle"
	"soloterm/domain/session"
	"soloterm/domain/snippet"
	"soloterm/domain/tag"
	"soloterm/shared/updater"

	"github.com/rivo/tview"
)

// UserAction represents user-triggered application events
type UserAction string

const (
	GAME_SAVED                  UserAction = "game_saved"
	GAME_DELETED                UserAction = "game_deleted"
	GAME_DELETE_CONFIRM         UserAction = "game_delete_confirm"
	GAME_DELETE_FAILED          UserAction = "game_delete_failed"
	GAME_CANCEL                 UserAction = "game_cancel"
	GAME_SHOW_NEW               UserAction = "game_show_new"
	GAME_SHOW_EDIT              UserAction = "game_show_edit"
	GAME_NOTES_SELECTED         UserAction = "game_notes_selected"
	CHARACTER_SAVED             UserAction = "character_saved"
	CHARACTER_DELETED           UserAction = "character_deleted"
	CHARACTER_DELETE_CONFIRM    UserAction = "character_delete_confirm"
	CHARACTER_DELETE_FAILED     UserAction = "character_delete_failed"
	CHARACTER_DUPLICATED        UserAction = "character_duplicated"
	CHARACTER_DUPLICATE_CONFIRM UserAction = "character_duplicate_confirm"
	CHARACTER_DUPLICATE_FAILED  UserAction = "character_duplicate_failed"
	CHARACTER_CANCEL            UserAction = "character_cancel"
	CHARACTER_SHOW_NEW          UserAction = "character_show_new"
	CHARACTER_SHOW_EDIT         UserAction = "character_show_edit"
	CHARACTER_OPEN_FULL_SHEET   UserAction = "character_open_full_sheet"
	ATTRIBUTE_SAVED             UserAction = "attribute_saved"
	ATTRIBUTE_DELETED           UserAction = "attribute_deleted"
	ATTRIBUTE_DELETE_CONFIRM    UserAction = "attribute_delete_confirm"
	ATTRIBUTE_DELETE_FAILED     UserAction = "attribute_delete_failed"
	ATTRIBUTE_CANCEL            UserAction = "attribute_cancel"
	ATTRIBUTE_SHOW_NEW          UserAction = "attribute_show_new"
	ATTRIBUTE_SHOW_EDIT         UserAction = "attribute_show_edit"
	ATTRIBUTE_REORDER           UserAction = "attribute_reorder"
	TAG_SELECTED                UserAction = "tag_selected"
	TAG_CANCEL                  UserAction = "tag_cancel"
	TAG_SHOW                    UserAction = "tag_show"
	SESSION_SHOW_NEW            UserAction = "session_show_new"
	SESSION_SHOW_EDIT           UserAction = "session_show_edit"
	SESSION_SAVED               UserAction = "session_saved"
	SESSION_CANCEL              UserAction = "session_cancel"
	SESSION_SELECTED            UserAction = "session_selected"
	SESSION_DELETE_CONFIRM      UserAction = "session_delete_confirm"
	SESSION_DELETE_FAILED       UserAction = "session_delete_failed"
	SESSION_DELETED             UserAction = "session_deleted"
	SESSION_SHOW_IMPORT         UserAction = "session_show_import"
	SESSION_SHOW_EXPORT         UserAction = "session_show_export"
	FILE_IMPORT                 UserAction = "file_import"
	FILE_EXPORT                 UserAction = "file_export"
	FILE_IMPORT_DONE            UserAction = "file_import_done"
	FILE_EXPORT_DONE            UserAction = "file_export_done"
	FILE_FORM_CANCEL            UserAction = "file_form_cancel"
	SHOW_HELP                   UserAction = "show_help"
	CLOSE_HELP                  UserAction = "close_help"
	UPDATE_AVAILABLE            UserAction = "update_available"
	DICE_SHOW                   UserAction = "dice_show"
	DICE_CANCEL                 UserAction = "dice_cancel"
	DICE_INSERT_RESULT          UserAction = "dice_insert_result"
	SEARCH_SHOW                 UserAction = "search_show"
	SEARCH_CANCEL               UserAction = "search_cancel"
	SEARCH_SELECT_RESULT        UserAction = "search_select_result"
	ORACLE_SHOW                 UserAction = "oracle_show"
	ORACLE_CANCEL               UserAction = "oracle_cancel"
	ORACLE_SHOW_NEW             UserAction = "oracle_show_new"
	ORACLE_SHOW_EDIT            UserAction = "oracle_show_edit"
	ORACLE_SAVED                UserAction = "oracle_saved"
	ORACLE_DELETE_CONFIRM       UserAction = "oracle_delete_confirm"
	ORACLE_DELETE_FAILED        UserAction = "oracle_delete_failed"
	ORACLE_DELETED              UserAction = "oracle_deleted"
	ORACLE_SHOW_IMPORT          UserAction = "oracle_show_import"
	ORACLE_SHOW_EXPORT          UserAction = "oracle_show_export"
	ORACLE_REORDER              UserAction = "oracle_reorder"

	SNIPPET_SHOW           UserAction = "snippet_show"
	SNIPPET_CANCEL         UserAction = "snippet_cancel"
	SNIPPET_SHOW_NEW       UserAction = "snippet_show_new"
	SNIPPET_SHOW_EDIT      UserAction = "snippet_show_edit"
	SNIPPET_FORM_CANCEL    UserAction = "snippet_form_cancel"
	SNIPPET_SAVED          UserAction = "snippet_saved"
	SNIPPET_DELETE_CONFIRM UserAction = "snippet_delete_confirm"
	SNIPPET_DELETED        UserAction = "snippet_deleted"
	SNIPPET_DELETE_FAILED  UserAction = "snippet_delete_failed"
	SNIPPET_USE            UserAction = "snippet_use"
	SNIPPET_REORDER        UserAction = "snippet_reorder"
)

// Base event interface
type Event interface {
	Action() UserAction
}

// dispatch type-asserts the event and calls the handler if it matches.
func dispatch[T any](event Event, handler func(T)) {
	if e, ok := any(event).(T); ok {
		handler(e)
	}
}

// Base event struct that all events embed
type BaseEvent struct {
	action UserAction
}

func (e BaseEvent) Action() UserAction {
	return e.action
}

// ====== GAME SPECIFIC EVENTS ======
type GameSavedEvent struct {
	BaseEvent
	Game *game.Game
}

type GameCancelledEvent struct {
	BaseEvent
}

type GameDeletedEvent struct {
	BaseEvent
}

type GameDeleteConfirmEvent struct {
	BaseEvent
	GameID int64
}

type GameDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type GameShowEditEvent struct {
	BaseEvent
	Game *game.Game
}

type GameShowNewEvent struct {
	BaseEvent
}

type GameNotesSelectedEvent struct {
	BaseEvent
	GameID int64
}

// ====== CHARACTER SPECIFIC EVENTS ======
type CharacterSavedEvent struct {
	BaseEvent
	Character *character.Character
}

type CharacterCancelledEvent struct {
	BaseEvent
}

type CharacterDeletedEvent struct {
	BaseEvent
}

type CharacterDeleteConfirmEvent struct {
	BaseEvent
	Character *character.Character
}

type CharacterDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type CharacterDuplicatedEvent struct {
	BaseEvent
	Character *character.Character
}

type CharacterDuplicateConfirmEvent struct {
	BaseEvent
	Character *character.Character
}

type CharacterDuplicateFailedEvent struct {
	BaseEvent
	Error error
}

type CharacterShowNewEvent struct {
	BaseEvent
}

type CharacterShowEditEvent struct {
	BaseEvent
	Character *character.Character
}

type CharacterOpenFullSheetEvent struct {
	BaseEvent
	Character *character.Character
}

// ====== ATTRIBUTE SPECIFIC EVENTS ======
type AttributeSavedEvent struct {
	BaseEvent
	Attribute *character.Attribute
}

type AttributeCancelledEvent struct {
	BaseEvent
}

type AttributeDeletedEvent struct {
	BaseEvent
}

type AttributeDeleteConfirmEvent struct {
	BaseEvent
	Attribute *character.Attribute
}

type AttributeDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type AttributeShowNewEvent struct {
	BaseEvent
	CharacterID       int64
	SelectedAttribute *character.Attribute // Optional: for default group/position
}

type AttributeShowEditEvent struct {
	BaseEvent
	Attribute *character.Attribute
}

type AttributeReorderEvent struct {
	BaseEvent
	AttributeID int64
	CharacterID int64
	Direction   int // -1 up, +1 down
}

// ====== TAG SPECIFIC EVENTS ======
type TagSelectedEvent struct {
	BaseEvent
	TagType *tag.TagType
}

type TagCancelledEvent struct {
	BaseEvent
}

type TagShowEvent struct {
	BaseEvent
}

// ====== HELP EVENTS ======
type ShowHelpEvent struct {
	BaseEvent
	Title       string
	Text        string
	ReturnFocus tview.Primitive
}

type CloseHelpEvent struct {
	BaseEvent
}

// ====== UPDATE EVENTS ======
type UpdateAvailableEvent struct {
	BaseEvent
	Release *updater.Release
}

// ====== SESSION SPECIFIC EVENTS ======
type SessionShowNewEvent struct {
	BaseEvent
}

type SessionShowEditEvent struct {
	BaseEvent
	Session   *session.Session
	SessionID *int64
}

type SessionSavedEvent struct {
	BaseEvent
	Session session.Session
}

type SessionCancelledEvent struct {
	BaseEvent
}

type SessionSelectedEvent struct {
	BaseEvent
	SessionID int64
	GameID    int64
}

type SessionDeleteConfirmEvent struct {
	BaseEvent
	Session *session.Session
}

type SessionDeletedEvent struct {
	BaseEvent
}

type SessionDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type SessionShowImportEvent struct {
	BaseEvent
}

type SessionShowExportEvent struct {
	BaseEvent
}

type FileImportEvent struct {
	BaseEvent
}

type FileExportEvent struct {
	BaseEvent
}

type FileImportDoneEvent struct {
	BaseEvent
}

type FileExportDoneEvent struct {
	BaseEvent
}

type FileFormCancelledEvent struct {
	BaseEvent
}

// ====== DICE SPECIFIC EVENTS ======
type DiceCancelledEvent struct {
	BaseEvent
}

type DiceShowEvent struct {
	BaseEvent
}

type DiceInsertResultEvent struct {
	BaseEvent
}

// ====== SEARCH SPECIFIC EVENTS ======
type SearchCancelledEvent struct {
	BaseEvent
}

type SearchShowEvent struct {
	BaseEvent
}

type SearchSelectResultEvent struct {
	BaseEvent
}

// ====== ORACLE SPECIFIC EVENTS ======
type OracleShowEvent struct {
	BaseEvent
}

type OracleCancelEvent struct {
	BaseEvent
}

type OracleShowNewEvent struct {
	BaseEvent
}

type OracleShowEditEvent struct {
	BaseEvent
	Oracle *oracle.Oracle
}

type OracleSavedEvent struct {
	BaseEvent
	Oracle *oracle.Oracle
	IsNew  bool
}

type OracleDeleteConfirmEvent struct {
	BaseEvent
	Oracle *oracle.Oracle
}

type OracleDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type OracleDeletedEvent struct {
	BaseEvent
	Oracle *oracle.Oracle
}

type OracleShowImportEvent struct {
	BaseEvent
}

type OracleShowExportEvent struct {
	BaseEvent
}

// OracleReorderEvent moves a category (OracleID==0) or an oracle within its category.
// direction: -1 = up, +1 = down.
type OracleReorderEvent struct {
	BaseEvent
	Category  string // set when moving a whole category
	OracleID  int64  // set when moving a single oracle
	Direction int
}

type SnippetShowEvent struct {
	BaseEvent
}

type SnippetCancelEvent struct {
	BaseEvent
}

type SnippetShowNewEvent struct {
	BaseEvent
}

type SnippetShowEditEvent struct {
	BaseEvent
	Snippet *snippet.Snippet
}

type SnippetFormCancelEvent struct {
	BaseEvent
}

type SnippetSavedEvent struct {
	BaseEvent
	Snippet *snippet.Snippet
	IsNew   bool
}

type SnippetDeleteConfirmEvent struct {
	BaseEvent
	SnippetID int64
}

type SnippetDeletedEvent struct {
	BaseEvent
}

type SnippetDeleteFailedEvent struct {
	BaseEvent
	Error error
}

type SnippetUseEvent struct {
	BaseEvent
	Content string
}

type SnippetReorderEvent struct {
	BaseEvent
	SnippetID int64
	Direction int // -1 up, +1 down
}

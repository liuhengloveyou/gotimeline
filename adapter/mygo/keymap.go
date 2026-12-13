package mygo

import "github.com/egoist/mygo/ui"

// Command is a timeline-editor action that can be assigned to a native shortcut.
type Command string

const (
	CommandAddMarker Command = "add-marker"
	CommandAddAnnotation Command = "add-annotation"
	CommandPreviousAnnotation Command = "previous-annotation"
	CommandNextAnnotation Command = "next-annotation"
	CommandLinkAnnotation Command = "link-annotation"
	CommandUnlinkAnnotation Command = "unlink-annotation"
	CommandSelectAll Command = "select-all"
	CommandClearSelection Command = "clear-selection"
	CommandNudgeLeft Command = "nudge-left"
	CommandNudgeRight Command = "nudge-right"
	CommandNudgeLeftLarge Command = "nudge-left-large"
	CommandNudgeRightLarge Command = "nudge-right-large"
	CommandPlayPause Command = "play-pause"
	CommandToggleLoop Command = "toggle-loop"
	CommandClearLoop Command = "clear-loop"
	CommandSplitAtPlayhead Command = "split-at-playhead"
	CommandCopy Command = "copy"
	CommandCut Command = "cut"
	CommandPaste Command = "paste"
	CommandDelete Command = "delete"
	CommandRippleDelete Command = "ripple-delete"
	CommandRippleDeleteAcrossTracks Command = "ripple-delete-across-tracks"
	CommandRippleInsertLoop Command = "ripple-insert-loop"
	CommandDuplicate Command = "duplicate"
	CommandUndo Command = "undo"
	CommandRedo Command = "redo"
	CommandFitSelection Command = "fit-selection"
	CommandFitAll Command = "fit-all"
	CommandGroup Command = "group"
	CommandUngroup Command = "ungroup"
	CommandLink Command = "link"
	CommandUnlink Command = "unlink"
)

// Shortcut identifies a key and its exact modifier combination.
type Shortcut struct {
	Modifiers ui.Modifiers
	Key ui.Key
}

// DefaultKeymap returns a copy of the adapter's default shortcut map.
func DefaultKeymap() map[Shortcut]Command {
	return map[Shortcut]Command{
		{ui.Cmd | ui.Shift, ui.KeyM}: CommandAddMarker,
		{ui.Cmd | ui.Shift, ui.KeyA}: CommandAddAnnotation,
		{ui.Cmd | ui.Alt, ui.KeyLeft}: CommandPreviousAnnotation,
		{ui.Cmd | ui.Alt, ui.KeyRight}: CommandNextAnnotation,
		{ui.Cmd | ui.Alt, ui.KeyK}: CommandLinkAnnotation,
		{ui.Cmd | ui.Alt | ui.Shift, ui.KeyK}: CommandUnlinkAnnotation,
		{ui.Cmd, ui.KeyA}: CommandSelectAll,
		{0, ui.KeyEscape}: CommandClearSelection,
		{0, ui.KeyLeft}: CommandNudgeLeft,
		{0, ui.KeyRight}: CommandNudgeRight,
		{ui.Shift, ui.KeyLeft}: CommandNudgeLeftLarge,
		{ui.Shift, ui.KeyRight}: CommandNudgeRightLarge,
		{0, ui.KeySpace}: CommandPlayPause,
		{0, ui.KeyL}: CommandToggleLoop,
		{ui.Cmd | ui.Shift, ui.KeyL}: CommandClearLoop,
		{ui.Cmd, ui.KeyB}: CommandSplitAtPlayhead,
		{ui.Cmd, ui.KeyC}: CommandCopy,
		{ui.Cmd | ui.Shift, ui.KeyF}: CommandFitSelection,
		{ui.Cmd, ui.Key0}: CommandFitAll,
		{ui.Cmd, ui.KeyX}: CommandCut,
		{ui.Cmd, ui.KeyV}: CommandPaste,
		{0, ui.KeyBackspace}: CommandDelete,
		{0, ui.KeyDelete}: CommandDelete,
		{ui.Cmd | ui.Shift, ui.KeyBackspace}: CommandRippleDelete,
		{ui.Cmd | ui.Shift | ui.Alt, ui.KeyBackspace}: CommandRippleDeleteAcrossTracks,
		{ui.Cmd | ui.Shift, ui.KeyI}: CommandRippleInsertLoop,
		{ui.Cmd, ui.KeyD}: CommandDuplicate,
		{ui.Cmd, ui.KeyZ}: CommandUndo,
		{ui.Cmd | ui.Shift, ui.KeyZ}: CommandRedo,
		{ui.Cmd, ui.KeyY}: CommandRedo,
		{ui.Cmd, ui.KeyG}: CommandGroup,
		{ui.Cmd | ui.Shift, ui.KeyG}: CommandUngroup,
		{ui.Cmd | ui.Alt, ui.KeyG}: CommandLink,
		{ui.Cmd | ui.Alt | ui.Shift, ui.KeyG}: CommandUnlink,
	}
}

func applyKeymap(el ui.Element, keymap map[Shortcut]Command, handlers map[Command]func()) ui.Element {
	if keymap == nil { keymap = DefaultKeymap() }
	for shortcut, command := range keymap {
		if handler := handlers[command]; handler != nil {
			el = el.OnShortcut(shortcut.Modifiers, shortcut.Key, handler)
		}
	}
	return el
}

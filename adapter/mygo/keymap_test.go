package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultKeymapIncludesEditingAndGroupCommands(t *testing.T) {
	keymap := DefaultKeymap()
	checks := map[Shortcut]Command{
		{Modifiers: ui.Cmd, Key: ui.KeyA}: CommandSelectAll,
		{Modifiers: ui.Cmd, Key: ui.KeyG}: CommandGroup,
		{Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyG}: CommandUngroup,
		{Modifiers: ui.Cmd | ui.Alt, Key: ui.KeyG}: CommandLink,
		{Modifiers: ui.Cmd | ui.Alt | ui.Shift, Key: ui.KeyG}: CommandUnlink,
		{Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyBackspace}: CommandRippleDelete,
	}
	for shortcut, want := range checks {
		if got := keymap[shortcut]; got != want {
			t.Fatalf("shortcut %+v maps to %q, want %q", shortcut, got, want)
		}
	}
	delete(keymap, Shortcut{Modifiers: ui.Cmd, Key: ui.KeyA})
	if _, ok := DefaultKeymap()[Shortcut{Modifiers: ui.Cmd, Key: ui.KeyA}]; !ok {
		t.Fatal("DefaultKeymap must return an independent map")
	}
}

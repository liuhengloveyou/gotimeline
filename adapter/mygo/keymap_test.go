package mygo

import (
	"testing"

	"github.com/egoist/mygo/style"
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

func TestApplyKeymapUsesHostProvidedBinding(t *testing.T) {
	calls := 0
	keymap := map[Shortcut]Command{{Modifiers: ui.Cmd, Key: ui.KeyG}: CommandGroup}
	tester := ui.NewTester(func() {
		el := ui.Box().Style(style.Width(160), style.Height(80)).Focusable()
		el = applyKeymap(el, keymap, map[Command]func(){CommandGroup: func() { calls++ }})
	}, 160, 80)
	tester.ClickAt(ui.Point{X: 20, Y: 20})
	tester.Key(ui.Cmd, ui.KeyG)
	if calls != 1 { t.Fatalf("custom shortcut calls = %d, want 1", calls) }
}

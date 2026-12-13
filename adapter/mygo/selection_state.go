package mygo

import (
	"github.com/liuhengloveyou/gotimeline/editing"
)

func setSelection(state *State, options Options, selection editing.Selection) {
	state.Selection.Set(selection)
	if options.OnSelectionChange != nil { options.OnSelectionChange(selection) }
}

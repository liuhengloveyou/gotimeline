package mygo

import "github.com/egoist/mygo/ui"

func (v *viewRuntime) onPointer(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		v.onPointerPress(ev)
	case ui.PointerMove:
		v.onPointerMove(ev)
	case ui.PointerRelease:
		v.onPointerRelease(ev)
	case ui.PointerCancel:
		v.onPointerCancel(ev)
	}
}

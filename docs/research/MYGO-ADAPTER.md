# MyGo Native UI adapter investigation

**Reviewed:** 2026-12-12  
**Pinned adapter dependency:** MyGo v1.0.0-beta.6 (matches the host application's current toolchain)  
**Upstream:** https://github.com/egoist/mygo  
**Documentation reviewed:** Native UI, custom widgets, input, drawing.

## Verified capabilities

The current Native UI documentation confirms that a custom widget can be a plain Go function returning `ui.Element`. The element can:

- Paint inside its bounds with `Element.Draw(func(*ui.Painter, ui.Rect))`.
- Receive pointer press/move/release/cancel through `OnPointer(func(ui.PointerEvent))`; a press captures the pointer until release or cancel.
- Receive wheel/touchpad scroll through `OnScroll` and pinch zoom through `OnPinch`.
- Receive keyboard input through `OnKey`, and use `ui.Shortcut` for window shortcuts.
- Control repaint and layout separately; custom drawing is read-only and should call `Repaint` when its data changes.
- Use `HitTest` where a custom-painted shape should take input only in painted regions.

This is sufficient to prototype a timeline as one custom-painted surface with an explicit pointer interaction state machine. It avoids relying on the toolkit's generic drag-and-drop behavior for clip editing.

## Adapter design

1. Keep the document, time mapping, snapping, edit operations, and history independent of MyGo.
2. The adapter owns only view state, toolkit event translation, painting, and accessibility metadata.
3. Use a single timeline canvas surface for the ruler and track content initially; keep the track header as a sibling column so horizontal time scrolling does not move labels.
4. Pointer down identifies the hit target and captures a gesture; move updates a preview; release commits one edit; cancel discards the preview.
5. The paint callback reads an immutable render snapshot and never mutates the document or performs media I/O.
6. Waveform peak requests are asynchronous and publish completed data back to the UI thread.

## Version and compatibility

The upstream documentation and API are evolving. The current docs describe MyGo 1.0-style retained UI APIs, including `ui.Element.Draw`, `OnPointer`, `OnScroll`, and `OnPinch`. Do not assume compatibility with an older beta merely because the package name is unchanged.

Before publishing the adapter API, pin a concrete MyGo module version, compile the example on the supported Go toolchain, and test pointer capture/cancel, DPI scaling, wheel and pinch behavior. The root core module must not inherit the adapter's MyGo or Go-version requirements.

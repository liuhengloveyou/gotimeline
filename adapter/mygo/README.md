# GoTimeline MyGo adapter

This optional Go module provides the first native UI adapter. It is intentionally isolated from the root module so applications that use only the timeline model and editing engine do not inherit MyGo or its UI dependencies.

## Requirements

- Go 1.27.5 toolchain
- MyGo v1.0.0-beta.12

The adapter tracks the latest MyGo release. Update this requirement when a newer release is published, and validate the integration against that release in CI.

## Implemented

`View` draws a native ruler, fixed track-header area, track rows, clip blocks, labeled annotation ranges, and playhead. An annotation with a `TrackID` is rendered in that row's upper annotation lane; press Cmd+Shift+A to add a three-second cue at the playhead on the selected clip's track (or the first track), drag the body to move it, and drag either edge to resize it. Each completed gesture is one undoable edit, pointer cancellation discards the preview, and Delete removes the selected annotation. Annotations without a `TrackID` remain document-level data and are not painted in a row.

Keyboard shortcuts use the default native command map, which hosts can replace through `Options.Keymap` using exported `Shortcut` and `Command` values. MyGo dispatches shortcuts only when focus is within the timeline and the focused text editor has not claimed the key.

Pointer interaction supports:

- Snapping to clip edges, playhead and markers; optional exact time-grid snapping through `Options.GridInterval` (zero disables the grid)


- Annotation range rendering, row-local hit testing, move/edge-resize preview and commit, pointer-cancel rollback, Delete, chronological keyboard navigation, and a standalone dialogue/speaker/hex-color inspector
- Playhead scrubbing
- Single-clip, selected-group, and persistent linked/group movement with preview and atomic commit
- Native clip context actions for Group, Ungroup, Link, and Unlink; grouped and linked relations persist in the host document
- Left/right edge trimming and snapping
- Modifier-key selection and marquee drag-selection
- Delete/Backspace, Undo (Cmd/Ctrl+Z), and Redo (Cmd/Ctrl+Shift+Z or Cmd/Ctrl+Y)
- Target-aware clip context menus: right-clicking an unselected clip selects it; split, duplicate, copy, cut, paste, mute, delete, and ripple-delete commands act on the target selection
- Target-aware track-row context menus: select all clips on the track, mute, solo, lock, and hide

Navigation supports:

- Horizontal trackpad scrolling
- Shift + mouse-wheel horizontal panning
- Mouse-wheel vertical track scrolling
- Ctrl/Cmd + wheel pointer-anchored zoom

The adapter keeps a bounded document history. A completed edit is recorded once at gesture commit; preview updates do not enter history. Explicit grouped transactions are available through State.BeginTransaction, UpdateTransaction, CommitTransaction, and AbortTransaction. Replacing the document resets selection, track scroll, and undo history. Track headers include mute, solo, lock, visibility, volume and pan controls, and a per-track color accent. Click the track name to select it; `TrackInspector` edits its name, color, volume and pan in one undoable operation. `MultiClipInspector` applies common linear gain, fade-in/out durations, or mute state to two or more selected clips atomically; mixed numeric/time values appear blank until explicitly set. these are validated editing commands, undoable, and reported through the document-change callback.

`TrackInspector(state, TrackInspectorOptions{OnDocumentChange: onChange})` edits the selected track. `ClipInspector(state, InspectorOptions{OnDocumentChange: onChange})` builds a separate native inspector panel. It edits one selected clip at a time and accepts exact `HH:MM:SS[.nnnnnnnnn]` timecodes for timeline start/end/duration and source in/out, rational playback rates such as `3/2`, linear gain, and fade durations. Changing duration maps back to the smallest source interval that can represent at least that timeline duration at the selected rate. All property changes are validated and committed as one undo step. `MultiClipInspector(state, MultiClipInspectorOptions{OnDocumentChange: onChange})` is the companion for two or more selected clips; it supports common gain, fade-in/out and mute changes as one atomic undo step. The single-clip inspector remains intentionally scoped to one clip.

Editor state and history lifecycle live in `state.go`; host configuration is defined in `options.go`; `timeline.go` owns the native view and input wiring. `context_targets.go` owns the transparent row/clip hit-target geometry and track context actions; `snapping.go` contains timeline snap-anchor and candidate construction; `time_labels.go` owns ruler tick spacing and time formatting; `viewport_helpers.go` contains fit-range navigation; `selection_state.go` centralizes selection signal updates and host notifications. Keep these helpers independent of the large view callback so the view can be decomposed further without changing core editing semantics. The host owns the document and receives committed document, playhead, and selection callbacks. Core editing semantics are kept in the root module; see [architecture and package boundaries](../../ARCHITECTURE.md). The adapter remains an actively developed editor component, not yet a complete professional timeline.

## Not yet implemented

- Dedicated cue/annotation track behavior
- The runnable audio-editor example includes a synthetic host playback clock with Play/Pause, scrub-to-seek, Stop, automatic stop-at-end, and loop-boundary enforcement. It intentionally does not output audio; media decoding and actual playback remain host responsibilities.
- Touch pinch zoom and full DPI/touch interaction review
- Multi-selection inspector currently edits common gain and mute state; additional batch properties and mixed-value UX remain to be expanded
- Linked annotation endpoints and dedicated cue/annotation track behavior

## Example

Run `go run ./examples/audio-editor` from this module to launch the native editor. The demo clock drives the playhead at roughly 60 Hz, supports seeking by scrubbing, stops at the 30-second document end, and wraps at the active loop region. The side panel switches between Clip, Cue, Marker, Track, and Multi-Clip inspectors; the sample document includes linked dialogue cues and a colored point marker. It is a transport/clock integration example, not an audio playback engine.

## Use

From this directory:

```sh
go test ./...
go vet ./...
```

See the root [roadmap](../../ROADMAP.md) and [feature acceptance specification](../../docs/FEATURE_PARITY.md) for the implementation contract.

### Internal view structure

The public `View` entry point creates a private `viewRuntime`. Runtime state is kept together in `view_runtime.go`; `timeline.go` only assembles the view and wires its lifecycle. The implementation is split by responsibility:

- `view_render.go`: custom painting, visible-track/clip rendering, waveform, automation, and annotation overlays.
- `view_pointer.go`: pointer event dispatch only; press, move, release and cancel phases live in `view_pointer_press.go`, `view_pointer_move.go`, `view_pointer_release.go`, and `view_pointer_cancel.go`.
- `view_scroll.go`: horizontal pan, vertical track scrolling and pointer-anchored zoom.
- `view_actions.go`: editing commands and their document/history callbacks.
- `view_context_menu.go`: target-aware track-row and clip context menus.

Keep UI-only transient state in `viewRuntime`; keep document mutations in Core editing commands. Do not expose the runtime controller as public API or duplicate editing semantics in event handlers.

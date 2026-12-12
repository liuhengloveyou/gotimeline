# GoTimeline MyGo adapter

This optional Go module provides the first native UI adapter. It is intentionally isolated from the root module so applications that use only the timeline model and editing engine do not inherit MyGo or its UI dependencies.

## Requirements

- Go 1.27.5 toolchain
- MyGo v1.0.0-beta.12

The adapter tracks the latest MyGo release. Update this requirement when a newer release is published, and validate the integration against that release in CI.

## Implemented

`View` draws a native ruler, fixed track-header area, track rows, clip blocks, and playhead. The ruler and clip area share one horizontal time viewport while track names remain fixed.

Pointer interaction supports:

- Playhead scrubbing
- Single-clip and selected-group movement with preview and atomic commit
- Left/right edge trimming and snapping
- Modifier-key selection and marquee drag-selection
- Delete/Backspace, Undo (Cmd/Ctrl+Z), and Redo (Cmd/Ctrl+Shift+Z or Cmd/Ctrl+Y)

Navigation supports:

- Horizontal trackpad scrolling
- Shift + mouse-wheel horizontal panning
- Mouse-wheel vertical track scrolling
- Ctrl/Cmd + wheel pointer-anchored zoom

The adapter keeps a bounded document history. A completed edit is recorded once at gesture commit; preview updates do not enter history. Replacing the document resets selection, track scroll, and undo history. Track headers include a mute toggle; mute changes are validated editing commands, undoable, and reported through the document-change callback.

The host owns the document and receives committed document, playhead, and selection callbacks. The adapter remains an actively developed editor component, not yet a complete professional timeline.

## Not yet implemented

- Visible-range waveform rendering and asynchronous waveform request orchestration in the MyGo view
- Track solo/volume/pan/lock/visibility controls
- Clip fade handles, gain envelopes, and automation editing
- Complete keyboard command map, context menus, and track/clip property panels
- Complete audio-editor demonstration with a host playback clock
- Touch pinch zoom and full DPI/touch interaction review

## Use

From this directory:

```sh
go test ./...
go vet ./...
```

See the root [roadmap](../../ROADMAP.md) and [feature acceptance specification](../../docs/FEATURE_PARITY.md) for the implementation contract.

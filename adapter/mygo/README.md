# GoTimeline MyGo adapter

This optional Go module provides the first native UI adapter. It is intentionally isolated from the root module so applications that use only the timeline model and editing engine do not inherit MyGo or its toolchain requirements.

## Requirements

- Go 1.27+
- MyGo v1.0.0-beta.6 (matching the current DubMan toolchain)

## Implemented prototype

`View` draws a ruler, track rows, clip blocks, and a playhead on a native MyGo custom-painted element. Pointer input supports playhead scrubbing, single-clip and selected-group movement, left/right edge trimming, snapping, modifier-key selection, and marquee drag-selection. Group moves preview all selected clips and commit through the core's atomic multi-clip operation.

The host owns the document and receives committed document, playhead, and selection callbacks. The adapter remains an early editor prototype rather than a finished professional timeline.

## Not yet implemented in the adapter

- Fixed track-header column with synchronized ruler/body scrolling
- Horizontal/vertical scroll and zoom controls, including touchpad gestures
- Keyboard command map, context menus, and undo/redo toolbar integration
- Waveform peak loading/rendering, fade handles, and track controls
- Complete audio-editor demonstration with a host playback clock

## Use

From this directory:

```sh
go test ./...
go vet ./...
```

See the root [roadmap](../../ROADMAP.md) and [feature acceptance specification](../../docs/FEATURE_PARITY.md) for the implementation contract.

# GoTimeline

A native multi-track timeline editor component for Go applications.

GoTimeline is an embeddable timeline editor, not a full digital audio workstation or video editor. It provides the editing model and interaction surface that host applications use to arrange time-based media.

The first implementation targets audio timelines: tracks, clips, waveform peaks, precise editing, snapping, selection, and undo/redo. The core is framework-independent Go. The optional [MyGo Native UI adapter](adapter/mygo) is implemented as a separate Go module, with no WebView or JavaScript dependency.

> **Status: early development.** Core editing primitives and an initial native editor are implemented. The public API and UI are not yet stable; see [ROADMAP.md](ROADMAP.md) for verified status.

## Goals

- Embed a reusable timeline editor in Go desktop applications.
- Keep the editing model independent of any UI toolkit or playback engine.
- Support accurate clip move, multi-clip move, trim, split, selection, snapping, and undo/redo.
- Render only the visible timeline region and use multiresolution waveform peaks.
- Make host integration explicit: the host owns media decoding, playback, persistence, and export.

## Non-goals

- Replacing a DAW or a complete nonlinear video editor.
- Decoding arbitrary media formats in the core package.
- Mixing, DSP, time-stretching, voice cloning, ASR, or final media export.
- Coupling the core model to DubMan or another host application's domain model.

## Architecture

```text
Host application
  ├── Media / playback / persistence
  └── GoTimeline UI adapter (MyGo Native UI)
        └── Framework-independent Go core
              ├── Document model and validation
              ├── Viewport, coordinate mapping, hit testing
              ├── Selection, interaction state, edit operations, history
              └── Waveform peak provider, LOD pyramid, bounded cache
```

The root module has no third-party dependencies. The MyGo adapter is isolated in its own Go module under `adapter/mygo`. UI adapters translate toolkit events into timeline intents and render editor state.

## Current implementation

- Document, media, track, clip, point-marker, and labeled range-annotation/cue models; nanosecond time and rational playback-rate model
- Viewport coordinate transforms, pan, pointer-anchored zoom, fit range, and immutable interval-tree clip hit testing plus visible-range clip culling (cached until document edits; 10k-clip query/build benchmarks)
- Clip move, edge trim, atomic selected-group left/right trim, split at playhead with Cmd+B, atomic multi-clip delete, atomic multi-clip move, and atomic multi-clip duplicate, multi-track clipboard copy/cut/paste
- Single, additive, toggle, range, select-all, and time-region selection models
- Snapping and bounded snapshot undo/redo history
- MyGo native editor with a fixed track-header area, shared ruler/body time viewport, wheel/touchpad navigation, pointer-anchored zoom, vertical track scrolling, scrubbing, single/group move, trim, modifier-key selection, marquee selection, native annotation ranges rendered in their configured hex colors, drag/resize preview and history commit, selected-annotation deletion, chronological cue navigation, and a standalone dialogue/speaker/color inspector, selected-clip fade-in/fade-out handles with constrained drag previews and history commits, selected-clip gain handles with a dB-scaled drag preview and history commits, a track-volume slider with dB readout and history commits, per-track mute, solo, pan, visibility, lock, variable-height rows, and drag-to-resize controls, and Copy/Cut/Paste/Delete/Duplicate/Undo/Redo shortcuts
- `waveform` package with per-channel min/max peak pyramids, LOD selection, context-aware range reads, a provider interface, a byte-bounded thread-safe LRU cache, and a bounded asynchronous worker loader with cancellation and orderly shutdown

Media decoding remains host-owned. When the host supplies `Options.WaveformProvider`, the MyGo adapter plans requests for visible clip/source intersections, selects an available pyramid level when the provider exposes `ChooseLevel(samplesPerPixel)`, fetches peaks asynchronously off the UI thread, and paints per-channel min/max peaks. Source mapping respects `SourceIn`, `SourceOut`, and the clip's rational playback rate, including partially visible first/last peak bins. Increment `Media.Revision` whenever the underlying media or its peak data changes so stale waveform results are not reused. Providers should honor context cancellation and return blocks indexed on the absolute source-sample grid. The runnable example uses generated stereo PCM as a visual fixture; production hosts should provide decoder- or index-backed peaks. Fade handles are exposed on selected clips: dragging previews a linear ramp, clamps the two fades so they cannot overlap, commits once on release, and rolls back on pointer cancellation. The selected-clip gain handle edits the clip linear gain across a -60 dB to +12 dB display range; dragging previews the level and commits once on release. The track-volume slider edits a linear gain multiplier and displays its equivalent dB value; dragging previews the level and commits once on release. Track solo and pan are stored as host-observable track properties; the host playback engine decides how solo monitoring and stereo panning are applied. Hidden tracks keep their headers available but do not paint or hit-test clips. Gain envelopes support linear, hold, and cubic Bezier interpolation in the core. Bezier control handles are stored relative to their anchor points, evaluated on a monotone time axis, and subdivided with De Casteljau when a clip is split or ripple-inserted. Existing documents without handles retain their prior linear/hold behavior. The MyGo adapter renders Bezier curves and their incoming/outgoing control handles. Drag handles with live preview; releasing commits one history entry, while pointer cancellation discards the preview. Cmd+Shift-click on an automation point cycles Linear → Hold → Bezier → Linear. On a selected clip, Cmd+Shift-click inserts a point, drag moves a point, Cmd+Shift-click an existing point toggles its outgoing interpolation, and Delete removes the selected point. Cmd+D duplicates the selected clip group to the right while preserving relative timing; the core requires caller-supplied unique IDs and validates overlap atomically. Markers can be added at the playhead with Cmd+Shift+M; they render across the arrangement, can be selected, dragged with preview/commit/cancel behavior, deleted with Delete, and participate in snapping. The core exposes validated add/move/delete marker commands and add/move/resize/label-update/delete annotation commands. Cross-track ripple edits remap annotation ranges and point markers with the timeline. Tracks can be reordered by dragging their header area; the operation is undoable. The clipboard supports copying and cutting multiple clips across tracks, then pasting at the host-controlled playhead while preserving relative offsets and gain envelopes. Cmd+Shift+Backspace performs an atomic per-track ripple delete for the selected clips; it closes gaps on affected tracks and rejects ambiguous overlaps with unselected clips rather than silently damaging them. The adapter exposes a replaceable native keymap through `Options.Keymap`; defaults cover selection, nudging, transport delegation, loop controls, split, clipboard, duplicate, delete/ripple, fit, undo/redo, and Group/Ungroup/Link/Unlink. MyGo's native shortcut dispatch respects text-input focus. Persistent clip groups and linked-edit sets are stored in the document. Moving or trimming any group/link member expands to the complete transitive relation, previews all affected clips, and commits atomically. Native clip context menus expose Group, Ungroup, Link, and Unlink. Duplicated and pasted clips are independent until explicitly grouped or linked. The native Bezier handle editor and its interaction tests are implemented. Remaining parity work is tracked in [ROADMAP.md](ROADMAP.md), including cue property editing/navigation, a complete host playback example, multi-selection property editing, extensibility, and cross-platform quality verification.

## Design references

The project studies established timeline editors without copying their UI frameworks:

- [waveform-playlist](https://github.com/naomiaro/waveform-playlist) — multi-track audio arrangement, editing operations, waveform presentation, and history behavior.
- [wavesjs/waves-ui](https://github.com/wavesjs/waves-ui) — timeline/track/layer separation, viewport mapping, and interaction states.
- [MyGo Native UI](https://mygo.run/docs/ui) — native Go rendering and input adapter.

See [docs/research/REFERENCES.md](docs/research/REFERENCES.md) for the source review and the limits of what is being adopted.

## Development

Core module:

```sh
go test ./...
go vet ./...
```

MyGo adapter and example:

```sh
cd adapter/mygo
go test ./...
go vet ./...
```

See [ROADMAP.md](ROADMAP.md), [ARCHITECTURE.md](ARCHITECTURE.md), and the [feature parity and acceptance specification](docs/FEATURE_PARITY.md).

## License

MIT. See [LICENSE](LICENSE).

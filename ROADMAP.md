# Roadmap

The roadmap tracks verified implementation status. A feature is marked complete only when its core behavior has tests and, where applicable, the MyGo adapter exposes it.

## Phase 0 — Repository and design foundation

- [x] Establish project scope and non-goals
- [x] Record architecture and reference projects
- [x] MIT license, contribution guide, and CI conventions
- [x] Verify and pin MyGo API version; establish native drawing/input adapter
- [x] Publish [feature parity and acceptance specification](docs/FEATURE_PARITY.md)

## Phase 1 — Framework-independent core

- [x] Document, track, media, and clip model
- [x] Document validation and stable IDs
- [x] Nanosecond time and rational playback-rate model
- [x] Exact timecode parse/format helpers supporting nanosecond precision
- [x] Viewport coordinate transforms
- [x] Pointer-anchored zoom, horizontal pan, visible-range query, and fit-range helper
- [x] Timeline clip hit testing
- [x] Immutable interval-tree hit index with cached adapter integration and 10k-clip query/build benchmarks
- [x] Visible-range clip culling and vertical track culling in the native renderer
- [ ] Large-document rendering and interaction profiling on named hardware
- [x] Track color metadata, validation, native rendering, header selection, and standalone Track Inspector (name/color/volume/pan)
- [x] Multi-selection property inspector for common gain and mute, with atomic Core batch commands
- [ ] Expand multi-selection inspector to fades, timing offsets, and mixed-value property coverage

## Phase 2 — Editing engine

- [x] Single, additive, toggle, range, select-all, region, and pruned clip selection model
- [x] Move and left/right trim operations with source-range constraints
- [x] Atomic multi-clip move preserving relative offsets and track assignments
- [x] Persistent clip groups and linked-edit sets with transitive relation expansion across tracks
- [x] Replaceable native keyboard command map with default editing, transport, navigation, and group/link bindings
- [x] Atomic multi-clip delete with locked-track and stale-reference validation
- [x] Split clip and selected clip groups at playhead with contiguous source/timeline ranges, fresh IDs, and gain-envelope continuity
- [x] Snap candidates for playhead, markers and clip edges with configurable pixel tolerance
- [x] Exact time-grid snapping with host-configurable interval and deterministic tie-breaking
- [x] Bounded document snapshot history, undo/redo, redo-branch invalidation, and no-op suppression
- [x] Atomic batch left/right trim and selected-group trim gestures across tracks
- [x] Atomic multi-clip duplication with stable caller-provided IDs and native Cmd+D shortcut
- [x] Multi-track clipboard copy/cut/paste with destination track mapping and native Cmd+C/X/V shortcuts
- [x] Atomic per-track ripple delete for selected clips; rejects ambiguous overlaps with unselected clips
- [x] Atomic cross-track ripple delete with merged global intervals, collision rejection, and one history commit
- [x] Per-track ripple insert with atomic validation, overflow and lock handling
- [x] Cross-track ripple insert with explicit-ID clip splitting, rational source mapping, fade/automation continuity, and atomic validation
- [x] Grouped history transactions with preview updates, single-step commit, abort rollback, and no-op suppression
- [x] Validated clip fade-duration and linear-gain editing commands

## Phase 3 — Native MyGo editor

- [x] Custom-painted ruler, track rows, clip blocks, and playhead
- [x] Playhead scrubbing, single-clip move preview, and edge trim preview
- [x] Persistent selected-clip state and selected styling
- [x] Command/Control toggle selection and Shift range selection
- [x] Marquee selection and drag-to-select UI
- [x] Multi-clip move preview and atomic commit UI
- [x] Fixed track-header column with ruler/body sharing one horizontal viewport
- [x] UI-integrated pointer-anchored zoom, horizontal pan, vertical track scrolling, and touchpad/wheel navigation
- [x] UI-integrated Select All, Escape, 10 ms/1 s keyboard nudge, split, delete/ripple, copy/paste, duplicate, marker, loop-region, and Undo/Redo shortcuts; Space delegates transport to host
- [x] Ruler loop region with Shift-drag creation, boundary resize, region move, preview/commit/cancel, host callbacks, and loop toggle intent
- [x] Atomic clip timing command for start/source-in/source-out/rational rate, plus clip mute and track rename commands
- [x] Target-aware clip context menus: right-click selects an unselected clip and exposes split, duplicate, copy, cut, mute, delete, ripple delete, and paste actions
- [x] Direct track-row context menus: select all clips on the track, mute, solo, lock, and hide
- [x] Transparent row/clip hit targets track vertical scroll, variable row heights, viewport zoom, and clip positions
- [x] Configurable keyboard command map and text-input focus arbitration
- [x] Runnable audio-editor example with host playback clock, Play/Pause, scrub-to-seek, Stop, stop-at-end, and host-enforced loop boundaries (clock-only demo; no audio engine)

## Phase 4 — Waveform and track editing

- [x] Context-aware peak provider contract with sample-range requests
- [x] Multiresolution min/max peak pyramid with per-channel data and LOD selection
- [x] Exact visible clip-to-source sample-range mapping with playback-rate-aware samples-per-pixel calculation
- [x] Byte-bounded thread-safe LRU cache with media/revision invalidation
- [x] Visible-range asynchronous multichannel waveform rendering in MyGo and runnable synthetic-PCM example
- [x] Bounded async worker queue, request cancellation, and orderly shutdown
- [x] Per-track mute, solo, lock, visibility, variable-height resizing, and track reordering controls with document history and host change notification; locked clips remain selectable but cannot be moved or trimmed
- [x] Core track-volume editing command with validation and tests
- [x] Native track-volume slider with linear-gain mapping, dB readout, preview, and history commit
- [x] Track solo, normalized stereo pan, and clip visibility controls
- [x] Selected-clip fade-in/fade-out handles with constrained drag preview, single history commit, and cancel rollback
- [x] Selected-clip gain handle with dB-scaled vertical drag, preview, and single history commit
- [x] Clip-relative gain envelopes with linear/hold interpolation, point insertion, drag, deletion, and history
- [x] Core cubic Bezier gain automation model, evaluation, handle validation, and De Casteljau split/ripple-insert continuity
- [x] MyGo Bezier curve rendering, incoming/outgoing handle hit testing, constrained drag preview, single history commit, and pointer-cancel rollback
- [x] Basic timeline marker model, validation, add/move/delete core commands, ruler/track rendering, snapping, add-at-playhead shortcut, and drag preview/commit/cancel
- [x] Core annotation/cue range model with validation, add/move/resize/metadata-update/atomic-delete commands and tests; cross-track ripple insert/delete remap cue ranges and markers
- [x] Native annotation range rendering on assigned track rows, hit testing, move/edge-resize previews, atomic history commit, pointer cancellation, and Delete
- [x] Add cue at playhead on active/first track through Cmd/Ctrl+Shift+A
- [x] Standalone cue inspector for dialogue, speaker, and validated hex color; all properties commit as one undo step
- [x] Chronological previous/next cue selection through Cmd/Ctrl+Alt+Left/Right
- [x] Reciprocal cue endpoint links with validation, resize/move propagation, unlink, and deletion cleanup; native link/unlink shortcuts
- [ ] Dedicated cue/annotation track behavior
- [x] Point-marker label/color core command and native standalone property inspector
- [ ] Dedicated cue/annotation track behavior
- [x] Standalone native clip inspector with exact start/end/duration/source-in/source-out timecodes, rational playback rate, gain, fade-in/out, and one-step history commit

## Phase 5 — Quality and integration

- [ ] Property-based and regression tests for editing invariants
- [ ] DPI, touchpad, keyboard-only, and multi-platform interaction review
- [ ] Touch pinch zoom and pointer gesture arbitration on touch-capable platforms
- [ ] Benchmarks for large track/clip counts and visible-range rendering
- [x] Host-driven playback-position API that stays outside document history, with optional viewport follow mode
- [x] Complete runnable audio-editor example: host playback clock, play/pause transport, seek, stop-at-end, and loop-boundary enforcement by the host (synthetic clock; no audio output)
- [ ] API stability review and tagged pre-release

## Later extensibility

- Full video/subtitle/annotation/automation track behavior and host integration
- Custom temporal layers and shapes / extensible layer API
- Advanced waveform/spectrogram visualizations

## Acceptance principles

A feature is not complete because it renders once. It needs tested model semantics, correct interaction behavior, cancellation/commit behavior, undo/redo integration where applicable, and a working example. Performance claims require reproducible benchmarks on named hardware and platform versions.

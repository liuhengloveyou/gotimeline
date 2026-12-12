# Roadmap

The roadmap is ordered around a usable, testable editor rather than a large up-front package tree. Items are plans, not claims that the feature already exists.

## Phase 0 — Repository and design foundation

- [x] Establish project scope and non-goals
- [x] Record initial architecture and reference projects
- [x] Preserve the MIT license already present in the repository
- [ ] Add contribution and CI conventions
- [ ] Verify MyGo API version and create a minimal native drawing/input spike

## Phase 1 — Framework-independent core

- [ ] Document, track, media, and clip model
- [ ] Validation and stable identifiers
- [ ] Time and source-frame conversion helpers
- [x] Viewport and coordinate transforms
- [x] Timeline hit testing (visible-range query optimization still pending)
- [ ] Unit tests for boundaries, overflow, and conversion rounding

## Phase 2 — Editing engine

- [x] Framework-independent clip selection model (single, additive, toggle, range, prune); UI selection binding remains pending
- [ ] Playhead state
- [x] Move and left/right trim operations with constraints
- [ ] Split and clip duplication
- [x] Snap candidates and configurable pixel tolerance
- [x] Bounded document snapshot history (one commit per completed gesture)
- [x] Undo/redo, redo-branch invalidation, history bounds, and no-op commit tests

## Phase 3 — Native UI prototype

- [x] MyGo custom-painted surface prototype with ruler, track rows, clip blocks, and playhead scrub
- [ ] Dedicated track-header column and synchronized horizontal viewport
- [x] Pointer capture for playhead scrubbing
- [ ] Clip pointer capture and drag previews
- [x] Clip move, edge trim, playhead scrub, and snapping
- [ ] Persistent clip selection and marquee selection
- [ ] Zoom and horizontal scrolling
- [ ] Keyboard shortcuts and context actions
- [ ] Runnable audio-timeline example

## Phase 4 — Waveform and track editing

- [ ] Peak provider interface
- [ ] Multiresolution min/max peak data
- [ ] Visible-range waveform rendering
- [ ] Async loading and cache policy
- [ ] Track mute/volume and clip fades
- [ ] Exact numeric property editing

## Phase 5 — Quality and integration

- [ ] Accessibility and keyboard-only operation review
- [ ] DPI, touchpad, and multi-platform interaction review
- [ ] Benchmarks for large track/clip counts
- [ ] Integration example for a host-provided playback clock
- [ ] API stability review and tagged pre-release

## Later

- Multi-select and batch operations
- Track reordering, locking, and resizable heights
- Clipboard, ripple editing, and automation envelopes
- Video, subtitle, marker, and annotation track types
- Advanced waveform/spectrogram visualizations

## Acceptance principles

A feature is not complete because it renders once. It needs tests for model semantics, correct interaction behavior, undo/redo, and a working example where applicable. Performance claims require reproducible benchmarks on named hardware and platform versions.

# Feature Parity and Acceptance Specification

This document turns the reference-project review into an implementation contract for GoTimeline. It is intentionally framework-independent: the core owns timeline semantics, while adapters render and translate input.

## Reference scope

- **waveform-playlist** (MIT): multi-track arrangement, clip move/trim/split, waveform rendering, zoom, fades, annotations, track controls, selection, keyboard interaction, and transaction-based undo/redo.
- **waves-ui** (BSD-3-Clause): Timeline → Track → Layer composition, shared temporal viewport, time/pixel mapping, centralized interaction states, selection/edit/zoom modes, and extensible temporal shapes.
- **MyGo Native UI**: the first native Go adapter. No browser, WebView, React, JavaScript, or framework dependency in the core.

We adopt concepts and observable behavior, not framework-specific code. Keep attribution and license notices if any source code is ever copied; the default approach is an independent Go implementation.

## Product boundary

GoTimeline is an embeddable timeline editor and temporal visualization component.

The host application owns media import and decoding, playback scheduling and clock, recording device access, mixing/DSP/effects, persistence, and final export. GoTimeline owns the document model, timeline editing, interaction, viewport, waveform presentation contracts, and editor UI.

## Feature parity matrix

| Area | Required behavior | Acceptance criteria |
|---|---|---|
| Document | Ordered tracks, media assets, clips, stable IDs, typed track/layer metadata | Validation rejects duplicate IDs, invalid ranges, missing media, overflow, and invalid properties; edits are atomic |
| Time model | Integer nanoseconds, rational playback rate, source/timeline mapping | Round-trip and boundary tests; repeated edits do not accumulate floating-point drift |
| Timeline viewport | Horizontal scroll, zoom, fit, zoom-to-selection, zoom around pointer | Anchor time remains under the pointer during zoom; scroll and zoom never mutate document time |
| Vertical viewport | Track scrolling, variable row heights, resize, reorder | Track header and content share cumulative row geometry; variable-height hit testing and resize preview/commit/cancel are covered by tests; visible rows are culled |
| Frozen panes | Fixed ruler and fixed track-header/control column; independently scrolling timeline body | Horizontal scroll never moves track headers or ruler; vertical scroll keeps headers aligned with rows |
| Ruler | Adaptive time ticks/labels, major/minor ticks, optional time formats | Tick density remains legible across zoom levels; no overflow at long project times |
| Selection | Single select, additive/toggle multi-select, range select, marquee select, select all, clear, persistent groups and linked sets | Selection is stable by IDs; group/link relations persist in the document, expand transitively across tracks for move/trim, and are explicitly grouped/ungrouped or linked/unlinked from native clip menus; multi-selection property inspector applies common gain, fade-in/out and mute to selected clips atomically |
| Clip move | Drag, nudge, multi-clip move, cross-track move where allowed | Persistent groups and linked sets expand transitively; moving or trimming one member previews and commits every related member atomically; locked tracks and collision policy are enforced |
| Clip trim | Left/right trim, source-boundary constraints, multi-trim where supported | Opposite edge stays fixed; source mapping remains exact to documented quantization; atomic numeric timing command validates timeline start, source in/out, rational rate and track collision policy |
| Split | Split selected clips at playhead or explicit time | Produces contiguous source intervals and adjacent timeline intervals; one undo restores original |
| Delete/duplicate | Delete, duplicate, copy/paste, cut/paste | Stable IDs are regenerated; paste position and track mapping are deterministic |
| Snapping | Clip edges, playhead, markers, range edges and optional time grid | Configurable tolerance in screen pixels; exact integer grid-line candidates; deterministic priority and tie-breaking; host can disable grid snapping with a zero interval |
| Ripple editing | Insert/delete time with downstream content movement | Per-track ripple delete and atomic linked cross-track ripple delete/insert are implemented. Ripple insert shifts downstream clips and markers; clips crossing the insertion point are split with fresh IDs, continuous source mapping, preserved outer fades and divided gain automation. Locked tracks requiring movement and invalid split identities reject the operation atomically. Selected deletion intervals are unioned globally, and unselected clips intersecting removed intervals are rejected rather than silently truncated. |
| Fades | Clip-relative fade-in/out, adjustable handles and curve type | Fade duration is validated; curve data is serializable and host-renderable |
| Gain/envelopes | Clip gain, editable points, Linear/Hold/cubic Bezier curves, incoming/outgoing control handles | Handle hit-testing, constrained drag preview, one-step history commit/cancel, curve evaluation, and De Casteljau split/ripple-insert continuity are tested |
| Waveform | Mono/stereo min/max peaks, multiresolution LOD, visible-range rendering | No media decode in paint; waveform aligns with source in/out and playback rate |
| Waveform pipeline | Async provider, cancellation, cache, invalidation, loading/error states | Fast pan/zoom uses cached LOD; stale requests cannot overwrite newer media revisions |
| Track controls | Name, mute, solo, volume, pan, lock, visibility, color, height | Core commands cover rename, color, clip/track mute, solo, volume, pan, lock, visibility and height; native Track Inspector edits name/color/volume/pan in one history entry; native clip inspector covers timing, source range, rate, gain and fades |
| Track/layer extensibility | Audio, video, subtitle, marker, annotation, automation and custom temporal shapes | Core supports typed track metadata and cue ranges assigned to existing track rows. Native cue lanes on existing track rows support range editing, labels, chronological keyboard navigation, metadata inspection, and linked endpoints. A generic Layer/Shape registration API, dedicated cue-track semantics, and cue import/export remain pending; a multi-clip inspector edits common gain, fade-in/out and mute state atomically; batch timing, source-range and automation editing remain pending |
| Playhead/range | Playhead, loop/range selection, point markers, range cues/annotations | Scrubbing reports host time; ruler loop region supports create/resize/move with cancellation and host notifications; playback-clock updates do not create undo entries; point markers have editable labels/colors; range cues have editable dialogue/speaker/color, chronological navigation, drag/resize, and reciprocal linked endpoints; host owns actual loop enforcement |
| Keyboard | Space transport intent, delete, split, undo/redo, arrows, modifiers, select all, zoom, cue navigation | Default shortcuts include per-track ripple (Cmd/Ctrl+Shift+Backspace), linked cross-track ripple (Cmd/Ctrl+Alt+Shift+Backspace), Group/Ungroup (Cmd/Ctrl+G / Cmd/Ctrl+Shift+G), clip Link/Unlink (Cmd/Ctrl+Alt+G / Cmd/Ctrl+Alt+Shift+G), cue navigation (Cmd/Ctrl+Alt+Left/Right), and cue endpoint Link/Unlink (Cmd/Ctrl+Alt+K / Cmd/Ctrl+Alt+Shift+K). Hosts can replace the complete map through Options.Keymap; MyGo's native shortcut dispatcher respects text-input focus |
| Context actions | Track and clip context menus, duplicate, split, delete, properties | Native context menus target the actual track row or clip block. Track actions include selecting all clips on the track, mute, solo, lock and hide. Right-clicking an unselected clip selects it before showing clip actions for split, duplicate, copy/cut/paste, mute, delete and ripple commands. Menus are positioned by overlay hit targets that follow track height, vertical scroll, viewport zoom and clip positions. |
| Drag/drop | Reorder tracks, move clips, host-provided media drop/import hooks | Drop targets and previews are explicit; file decoding remains host-owned |
| History | Transaction grouping, undo/redo, redo invalidation, bounded memory | A gesture or explicit grouped transaction is one history entry; intermediate updates stay out of history; no-op transactions do not add history; abort restores the original document |
| Rendering | Visible-range culling, cached geometry, stable layer ordering | Clip interval index serves visible-range rendering and hit tests; 10k-clip query/build benchmarks exist; full renderer profiling remains required |
| Input | Mouse, pen/touch, touchpad pan/zoom, high-DPI coordinates | Pointer capture/cancel, gesture arbitration, and DPI behavior are tested |
| Integration | Host playback clock, document change events, serialization boundary | Host can push a shared playback position without creating history entries; optional viewport follow keeps look-ahead; runnable MyGo example demonstrates Play/Pause, scrub-to-seek, Stop, stop-at-document-end, and host-side loop-boundary enforcement using a synthetic clock. It intentionally does not include an audio engine |
| Quality | Unit/property tests, adapter tests, examples, docs, CI | Every public operation has semantic tests; every UI gesture has interaction tests and a runnable demo |

## Explicitly out of scope for the timeline component

These are reference-project ecosystem features, but not timeline-editor responsibilities:

- Audio device recording, overdub, punch-in capture, monitoring and latency compensation.
- Audio mixing, effect/plugin hosting, DSP, time-stretch processing and metering.
- Media decoding, transcoding, WAV/MP3 export and final render.
- MIDI synthesis or a full piano-roll instrument editor.

The component may expose host integration points and visual representations for these capabilities, but must not own their execution engines.

## Implementation order

### A. Editing correctness
1. Selection model and commands.
2. Split, delete, duplicate, batch move and trim.
3. Transactional history with begin/commit/abort and no-op suppression.
4. Context actions and keyboard command map.

### B. Professional viewport and layout
1. Stable viewport API: scroll, zoom, fit, zoom-to-range, pointer-anchored zoom.
2. Independent vertical track viewport and variable row heights.
3. Frozen ruler/header panes and synchronized scrolling.
4. Touchpad and pointer gesture arbitration.

### C. Professional track/clip UI
1. Persistent selection, marquee, multi-select and visual handles.
2. Track headers and controls.
3. Clip labels, trim handles, fade handles, gain/envelope overlays.
4. Context menus, shortcuts and property editing.

### D. Waveform
1. Peak format and provider contract.
2. Multiresolution min/max pyramid and channel layout.
3. Async requests, cancellation, cache and invalidation.
4. Visible-range renderer and stress benchmarks.

### E. Advanced timeline behavior
1. Point markers, range annotations/cues, and subtitle regions.
2. Grid/timecode/beat snapping providers.
3. Ripple operations and clipboard.
4. Extensible custom layers/shapes.

### F. Release quality
1. Complete runnable MyGo example.
2. API documentation and host integration guide.
3. Unit, property, interaction and regression tests.
4. Cross-platform/DPI/touchpad verification and benchmark report.
5. Versioned public API only after parity acceptance.

## Definition of done

A feature is complete only when:
- Its data semantics and failure cases are specified.
- The core operation is independently testable.
- UI interaction supports preview, commit, cancellation, and undo/redo where applicable.
- It is demonstrated in the MyGo example.
- Relevant tests and documentation are committed.
- Performance statements are backed by reproducible benchmarks.

A visual placeholder or a callback without complete editing semantics does not count as implementation.

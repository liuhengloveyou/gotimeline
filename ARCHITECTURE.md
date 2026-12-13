# Architecture

**Status:** Initial design, subject to revision as the first working editor is built.

## 1. Package boundaries

The public surface stays small, while source files are split by domain responsibility. Packages should be split only when a boundary is justified by independent responsibilities or dependencies.

| Area | Responsibility | Dependency policy |
|---|---|---|
| `timeline` | Document model, IDs, validation, time values | Standard library only |
| `engine` | Viewport mapping, snapping, hit testing, layout | Depends on model |
| `editing` | Commands, transactions, undo/redo | Depends on model |
| `waveform` | Peak data, level selection, cache/provider contracts | Standard library only |
| `adapter/mygo` | Native controls, painting, pointer/keyboard translation | Optional MyGo dependency |

The model and editing engine must remain usable in headless programs and tests. The MyGo adapter is an optional integration, not a dependency of the core.

## 1.1 Editing source-file boundaries

The `editing` package is one Go package, but its files are organized by domain:

- `commands.go`: atomic clip deletion and relation cleanup.
- `split.go`: single-clip splitting and automation partitioning at the split boundary.
- `clip.go`, `move_clips.go`, `trim_clips.go`, `split_clips.go`: clip arrangement geometry.
- `clip_properties.go`: clip gain and fades.
- `automation.go`: gain-envelope point and interpolation-mode operations.
- `track_properties.go`, `track_order.go`: track controls and arrangement order.
- `groups.go`: persistent group/link relations and related-selection expansion.
- `clipboard.go`, `duplicate.go`: copy, cut, paste and duplicate.
- `markers.go`, `selection*.go`, `history*.go`: independent marker, selection and history domains.

Keep each file focused on one domain. Do not put unrelated exported commands into a generic catch-all file merely because they share a package.

## 2. Document model

A document contains ordered tracks. Tracks contain clips. A clip refers to a media asset and describes a source interval placed on the project timeline.

The model must distinguish:

- **Timeline position:** where the clip appears in the project.
- **Source interval:** which portion of the media is used.
- **Playback rate:** how source time maps to timeline time.
- **Presentation state:** gain, mute, fades, and other editable properties.
- **Media metadata:** sample rate, channel count, duration, and optional waveform provider data.

Clip identity is independent of host concepts such as dialogue line IDs. A host may map its own entities to clip IDs, but those entities do not enter the core model.

Intervals are half-open: `[start, end)`. Adjacent clips can meet without overlapping. Overlap policy is configurable per track; it is not globally hard-coded.

## 3. Time representation

The public timeline API initially uses signed 64-bit nanoseconds for timeline positions and durations. This gives a common unit across audio, video, and annotation tracks, and avoids floating-point values in the persistent model.

Conversions to pixels and media frames happen at explicit boundaries:

- UI coordinates use floating-point device-independent pixels.
- Timeline time remains integer nanoseconds.
- Audio source access uses integer sample/frame indices.
- Frame/sample conversion must document its rounding policy and must not silently accumulate rounding error during repeated edits.

If sample-exact editing proves to require a rational project timebase, the model can add an explicit timebase before the public API is declared stable. Do not mix floating-point seconds into persisted clip state.

## 4. Editing semantics

- **Move:** changes timeline placement; source in/out remain unchanged.
- **Trim start:** advances the source in-point and moves the timeline start while preserving the opposite edge, subject to playback rate and media bounds.
- **Trim end:** changes the source out-point while preserving the timeline start.
- **Split:** creates two clips whose source intervals are contiguous and whose timeline intervals meet at the split point.
- **Rate change:** changes the mapping between source duration and timeline duration. Actual time-stretch/pitch processing belongs to the host playback engine.
- **Fade:** stores a clip-relative envelope; rendering and DSP interpretation are host responsibilities.
- **Gain automation:** points are clip-relative timeline offsets. Each point owns the outgoing segment interpolation mode (Linear, Hold, or cubic Bezier). Bezier segments use time/value control handles relative to their anchor points; missing handles default to one-third/two-thirds linear controls for backward compatibility. Time control points must remain monotone, and gain control values must remain non-negative.
- **Automation split:** splitting a Bezier segment uses De Casteljau subdivision and creates a split anchor with independent incoming/outgoing handles. The right clip starts with the split anchor at offset zero. Split and ripple-insert must preserve the curve on both sides; clip move and timeline placement do not change clip-relative offsets.

Every edit is validated atomically. Editing functions return a new document or an error; invalid edits must not leave the caller's document or nested slices partially modified. UI adapters must call these core operations rather than duplicating lock, overlap, group/link, ripple or automation rules.

## 5. Viewport and coordinates

All tracks share one horizontal time mapping. The viewport owns a visible time range and a scale (pixels per second or an equivalent stable representation).

The mapping is conceptually:

`x = originX + (time - originTime) * pixelsPerNanosecond`

The inverse mapping is used for pointer-to-time conversion. Implementations must guard overflow, invalid scales, and precision loss at large timeline offsets. Prefer subtracting a nearby origin before converting to float.

Vertical layout is separate from time mapping. Track headers and timeline content may scroll or resize independently, but must share a consistent track geometry model.

## 6. Interaction

Pointer gestures are explicit state transitions, not ad-hoc mutations from paint callbacks. The interaction layer identifies an operation on pointer-down, previews changes during movement, and commits one edit transaction on pointer-up.

Initial interaction modes:

- idle / hover
- clip selection
- marquee selection
- clip move
- left-edge trim
- right-edge trim
- playhead scrub
- viewport pan / zoom

Modifier keys and snapping are resolved by the interaction layer. Rendering is read-only and must not mutate the document.

## 7. Commands and history

The initial implementation uses bounded, validated document snapshots. The editor commits only once when a gesture ends, never on every pointer-move event. This favors correctness and simple recovery while documents are small; benchmark real project sizes before replacing snapshots with command deltas.

History requirements:

- begin / commit / abort transaction
- no history entry for a no-op gesture
- bounded history
- undo/redo restores the complete edited state
- continuous edits may be coalesced only when they are semantically one operation

Track mixer state (mute, volume, pan) must have an explicit history policy; it must not be accidentally omitted from snapshots.

## 8. Waveforms

The timeline UI must never decode a large media file synchronously during painting. The host or an optional media adapter supplies waveform peaks asynchronously.

The waveform layer should support:

- multiresolution min/max peak pyramids
- choosing a level appropriate to pixels per source frame
- visible-range queries
- cancellation and cache eviction
- stable media identity and source-range mapping

The core does not mandate FFmpeg. A host may provide decoded PCM, precomputed peaks, or an optional decoder integration.

## 9. Rendering and performance

- Paint only visible tracks and clips.
- Query clips intersecting the visible time range rather than scanning the entire document on every pointer event.
- Cache layout and waveform data by document/viewport/media revision.
- Keep expensive decoding and peak generation off the UI thread.
- Coalesce high-frequency pointer previews and playback-head updates.
- Measure before introducing spatial indexes or complex GPU batching.

Performance targets will be set from a runnable prototype and repeatable benchmarks, not claimed in advance.

## 10. Host responsibilities

The host application owns persistence, media files, decoding, playback synchronization, mixing, DSP, export, and business-specific data. GoTimeline emits editing changes and exposes the document state; it does not pretend to be the audio playback clock.

## 11. Reference projects

See [docs/research/REFERENCES.md](docs/research/REFERENCES.md). The implementation should borrow proven concepts, not transplant framework-specific code.

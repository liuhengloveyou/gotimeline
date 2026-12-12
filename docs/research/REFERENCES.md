# Reference project review

This is an initial architectural review, not a line-by-line code audit. The links point to upstream projects and documentation. Re-check the upstream source and license before copying any implementation.

## 1. waveform-playlist

Repository: https://github.com/naomiaro/waveform-playlist  
License: MIT (repository metadata)  
Role: primary reference for multitrack audio editing behavior and engine boundaries.

Useful ideas observed in its current project documentation and structure:

- A framework-independent engine is separated from React presentation and playout.
- The arrangement owns tracks, clip edits, transactions, and undo history.
- Clip move/trim/split logic is expressed as operations rather than being buried in UI components.
- Playout is behind an adapter contract.
- Waveform peak extraction is a separate concern from the editor UI.

GoTimeline should adopt these separation principles, while keeping its own smaller Go API. It should not copy React hooks, browser audio APIs, or Tone.js playback code.

## 2. waves-ui

Repository: https://github.com/wavesjs/waves-ui  
License: BSD-3-Clause (repository documentation)  
Role: reference for time-oriented visualization and interaction modeling.

Useful ideas:

- A timeline coordinates multiple tracks and layers.
- The viewport exposes offset, zoom, pixels-per-second, and visible width.
- Interaction modes are explicit states (selection, edition, zoom) that interpret pointer and keyboard events.
- Shapes and behaviors are separated, so rendering and editing policy are not the same object.

GoTimeline should use explicit interaction states and one shared time coordinate system. Its implementation should not depend on DOM elements or browser event dispatch.

## 3. MyGo Native UI

Documentation: https://mygo.run/docs/ui  
Drawing: https://mygo.run/docs/ui/drawing  
Architecture: https://mygo.run/docs/architecture  
Repository: https://github.com/egoist/mygo

MyGo provides a Go-native retained UI toolkit and GPU-backed drawing. Its drawing API includes a painter with rectangles, lines, paths, clipping, images, and text. Its UI architecture separates the toolkit from platform surfaces and renderers.

This makes MyGo a plausible first adapter, but the adapter must be written against a pinned release and verified APIs. Do not assume that a general-purpose UI element has the pointer-capture or drag semantics required by an editor until a small spike proves it.

## Design decisions informed by the review

1. Keep the document/editing model framework-independent.
2. Keep playback and media decoding host-provided.
3. Treat interactions as state machines and commands.
4. Keep viewport mapping shared across tracks.
5. Build a minimal native prototype before committing to a large UI package hierarchy.

## Source links

- https://github.com/naomiaro/waveform-playlist
- https://github.com/wavesjs/waves-ui
- https://github.com/egoist/mygo
- https://mygo.run/docs/ui/drawing

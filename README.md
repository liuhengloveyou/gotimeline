# GoTimeline

A native multi-track timeline editor component for Go applications.

GoTimeline is an embeddable timeline editor, not a full digital audio workstation or video editor. It provides the editing model and interaction surface that host applications can use to arrange time-based media.

The first implementation targets audio timelines: tracks, clips, waveform peaks, precise editing, snapping, selection, and undo/redo. The core is framework-independent Go. An optional [MyGo Native UI adapter](adapter/mygo) is included as a separate module, with no WebView or JavaScript dependency. The framework-independent core remains in the root module.

> **Status: early development.** Public APIs and package boundaries are not stable yet. The repository is being built in small, tested increments.

## Goals

- Embed a reusable timeline editor in Go desktop applications.
- Keep the editing model independent of any UI toolkit or playback engine.
- Support accurate clip move, trim, split, selection, snapping, and undo/redo.
- Render only the visible timeline region and use multiresolution waveform peaks.
- Make host integration explicit: the host owns media decoding, playback, persistence, and export.

## Non-goals

- Replacing a DAW or a complete nonlinear video editor.
- Decoding arbitrary media formats in the core package.
- Mixing, DSP, time-stretching, voice cloning, ASR, or final media export.
- Coupling the core model to DubMan or another host application's domain model.

## Architecture at a glance

```text
Host application
  ├── Media / playback / persistence
  └── GoTimeline UI adapter (planned: MyGo Native UI)
        └── Timeline engine
              ├── Model and validation
              ├── Viewport, coordinate mapping, hit testing
              ├── Interaction state and edit commands
              └── Waveform peak data and cache interfaces
```

The core module has no third-party dependencies. UI adapters translate toolkit events into timeline intents and render a snapshot of the editor state.

## Planned capabilities

- Multi-track timeline, ruler, viewport zoom and horizontal scrolling
- Clip selection, movement, edge trimming, splitting and snapping
- Playhead and time-range selection
- Undo/redo with gesture transactions
- Track controls and clip properties
- Waveform peak display with level-of-detail selection
- Keyboard and pointer interaction
- A runnable native-UI example

See [ROADMAP.md](ROADMAP.md), [ARCHITECTURE.md](ARCHITECTURE.md), and the detailed [feature parity and acceptance specification](docs/FEATURE_PARITY.md).

## Design references

The project studies established timeline editors without copying their UI frameworks:

- [waveform-playlist](https://github.com/naomiaro/waveform-playlist) — framework-independent editing engine, arrangement ownership, transactions, and pluggable playout.
- [waves-ui](https://github.com/wavesjs/waves-ui) — timeline/track/layer separation, viewport mapping, and interaction states.
- [MyGo Native UI](https://mygo.run/docs/ui) — the planned Go-native rendering and input adapter.

See [docs/research/REFERENCES.md](docs/research/REFERENCES.md) for the initial source review and the limits of what is being adopted.

## Development

The core is standard Go and can be tested without opening a window:

```sh
go test ./...
```

The MyGo adapter and example will be added after the core API and the currently supported MyGo drawing/input APIs have been verified against the pinned version.

## License

MIT. See [LICENSE](LICENSE).

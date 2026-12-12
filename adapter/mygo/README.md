# GoTimeline MyGo adapter

This is an optional Go module. It is intentionally isolated from the root module so applications that use only the timeline model and editing engine do not inherit MyGo or its toolchain requirements.

## Requirements

- Go 1.27+
- MyGo v0.11.1

## Current prototype

`View` draws a ruler, track rows, clip blocks, and a playhead on a native MyGo custom-painted element. Pointer input scrubs the playhead and reports it through `Options.OnPlayheadChange`.

This is a rendering/input spike, not the finished editor. Clip selection, move/trim gestures, zoom/pan, keyboard commands, waveform peaks, and accessibility details are still in progress.

## Use

From this directory:

```sh
go test ./...
```

See the root roadmap for the implementation sequence.

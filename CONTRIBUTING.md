# Contributing

GoTimeline is early-stage software. The public API is not stable; discuss substantial design changes before depending on them.

## Before changing code

1. Read [README.md](README.md) and [ARCHITECTURE.md](ARCHITECTURE.md).
2. Keep the core independent of MyGo and media playback libraries.
3. Prefer small changes with tests over speculative abstractions.
4. Explain behavior changes and compatibility implications in the pull request.

## Development checks

Run:

```sh
gofmt -w .
go test ./...
go vet ./...
```

When a UI adapter is added, include a runnable example and document the tested MyGo version and platforms.

## Design rules

- Do not put host-specific business entities in the core model.
- Do not perform media decoding or blocking I/O in paint or pointer handlers.
- Do not mutate document state from rendering callbacks.
- Preserve integer time values in the model; document conversion and rounding at boundaries.
- Treat a complete user gesture as one undoable transaction.
- Add tests for edge cases: zero-length intervals, media bounds, adjacent clips, overlaps, and large timeline offsets.

## Pull requests

A useful pull request includes:

- What problem it solves
- The design choice and alternatives considered
- Tests and platform checks performed
- Screenshots or a short recording for UI changes
- Any known limitations

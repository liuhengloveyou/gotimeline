# Host playback clock integration

GoTimeline is an editor, not a media transport or playback engine. The host
application owns the authoritative clock and must update the timeline from the
same clock used by video and every audio track.

## Updating the playhead

Call `State.UpdatePlaybackPosition` from the host playback clock. This updates
the visible playhead and optionally follows it, but never changes the document
or creates an Undo/Redo entry.

```go
state := timelineui.NewState(document, viewport)
state.SetPlaybackFollow(true)

// In the host's playback-clock callback, using the same media clock that
// drives the video frame and the mixed audio output:
if err := state.UpdatePlaybackPosition(position); err != nil {
    log.Printf("timeline clock update: %v", err)
}
```

The host should stop sending clock updates while paused, or continue sending
the frozen position if that better matches its transport architecture. The
follow preference is independent of play/pause.

## Loop playback

The timeline exposes `State.LoopRegion` and `State.LoopEnabled`. Enabling a
loop is an intent notification, not loop execution. The host must read the
current range, seek the shared playback clock to the range start when playback
reaches its end, and keep video and all audio tracks on that same clock.
Do not implement looping independently in each track.

## Threading and cadence

The host may call `UpdatePlaybackPosition` at its playback UI cadence. It
should coalesce updates to the UI frame rate rather than dispatching every audio
sample or decoder callback. Document edits remain separate and continue through
`CommitDocument` so history is unaffected by transport ticks.

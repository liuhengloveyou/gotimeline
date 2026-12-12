package waveform

import (
	"context"
	"errors"
	"testing"
)

type countingProvider struct {
	calls int
	pyramid *Pyramid
}

func (p *countingProvider) ReadPeaks(ctx context.Context, request Request) (Block, error) {
	p.calls++
	return p.pyramid.ReadPeaks(ctx, request)
}

func TestCachedProviderReusesAndCopiesBlocks(t *testing.T) {
	pyramid, err := Build("voice", 4, 48000, [][]float32{{0, 1, -1, 0.5}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	source := &countingProvider{pyramid: pyramid}
	cache, err := NewCachedProvider(source, 1024)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{MediaID: "voice", Revision: 4, SamplesPerPeak: 1, StartSample: 0, EndSample: 4}
	first, err := cache.ReadPeaks(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	first.Channels[0][0].Min = 99
	second, err := cache.ReadPeaks(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if source.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", source.calls)
	}
	if second.Channels[0][0].Min != 0 {
		t.Fatal("cache returned a mutable alias")
	}
	if entries, bytes := cache.Stats(); entries != 1 || bytes != 32 {
		t.Fatalf("cache stats = (%d,%d), want (1,32)", entries, bytes)
	}
}

func TestCachedProviderInvalidationAndRevisionIsolation(t *testing.T) {
	pyramid, err := Build("voice", 4, 48000, [][]float32{{0, 1, -1, 0.5}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	source := &countingProvider{pyramid: pyramid}
	cache, err := NewCachedProvider(source, 1024)
	if err != nil {
		t.Fatal(err)
	}
	req := Request{MediaID: "voice", Revision: 4, SamplesPerPeak: 1, StartSample: 0, EndSample: 2}
	if _, err := cache.ReadPeaks(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	req.Revision = 5
	if _, err := cache.ReadPeaks(context.Background(), req); err == nil {
		t.Fatal("expected provider to reject unavailable revision")
	}
	if removed := cache.InvalidateRevision("voice", 4); removed != 1 {
		t.Fatalf("invalidated entries = %d, want 1", removed)
	}
	if entries, bytes := cache.Stats(); entries != 0 || bytes != 0 {
		t.Fatalf("cache not empty after invalidation: (%d,%d)", entries, bytes)
	}
}

func TestCachedProviderEvictsLeastRecentlyUsed(t *testing.T) {
	pyramid, err := Build("voice", 1, 48000, [][]float32{{0, 1, 2, 3}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	source := &countingProvider{pyramid: pyramid}
	cache, err := NewCachedProvider(source, 16)
	if err != nil {
		t.Fatal(err)
	}
	first := Request{MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 2}
	second := Request{MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 2, EndSample: 4}
	if _, err := cache.ReadPeaks(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.ReadPeaks(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.ReadPeaks(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if source.calls != 3 {
		t.Fatalf("provider calls = %d, want 3 after LRU eviction", source.calls)
	}
	if entries, bytes := cache.Stats(); entries != 1 || bytes != 16 {
		t.Fatalf("cache stats = (%d,%d), want (1,16)", entries, bytes)
	}
}

func TestCachedProviderRejectsInvalidProviderBlocks(t *testing.T) {
	bad := staticProvider{block: Block{
		MediaID: "voice", Revision: 1, SamplesPerPeak: 1, FirstPeak: 0,
		Channels: [][]Peak{{{Min: 1, Max: -1}}},
	}}
	cache, err := NewCachedProvider(bad, 1024)
	if err != nil {
		t.Fatal(err)
	}
	_, err = cache.ReadPeaks(context.Background(), Request{
		MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1,
	})
	if err == nil {
		t.Fatal("expected invalid peak block error")
	}
}

func TestNewCachedProviderRequiresProviderAndPositiveLimit(t *testing.T) {
	if _, err := NewCachedProvider(nil, 10); err == nil {
		t.Fatal("expected nil provider error")
	}
	if _, err := NewCachedProvider(staticProvider{}, 0); err == nil {
		t.Fatal("expected invalid cache size error")
	}
}

type staticProvider struct {
	block Block
	err error
}

func (p staticProvider) ReadPeaks(context.Context, Request) (Block, error) {
	if p.err != nil {
		return Block{}, p.err
	}
	return p.block, nil
}

var _ Provider = staticProvider{}
var _ = errors.New

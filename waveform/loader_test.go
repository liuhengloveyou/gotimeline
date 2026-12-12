package waveform

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type blockingProvider struct {
	calls atomic.Int32
	started chan struct{}
}

func (p *blockingProvider) ReadPeaks(ctx context.Context, request Request) (Block, error) {
	p.calls.Add(1)
	if p.started != nil {
		select { case p.started <- struct{}{}: default: }
	}
	select {
	case <-ctx.Done():
		return Block{}, ctx.Err()
	case <-time.After(5 * time.Millisecond):
		return Block{MediaID: request.MediaID, Revision: request.Revision,
			SamplesPerPeak: request.SamplesPerPeak, FirstPeak: request.StartSample/request.SamplesPerPeak,
			Channels: [][]Peak{{{Min: -1, Max: 1}}}}, nil
	}
}

func TestLoaderExecutesRequestsOffCallerAndReturnsResult(t *testing.T) {
	provider := &blockingProvider{started: make(chan struct{}, 1)}
	loader, err := NewLoader(provider, 1, 2)
	if err != nil { t.Fatal(err) }
	defer loader.Close()
	result, err := loader.TryRequest(context.Background(), Request{
		MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1,
	})
	if err != nil { t.Fatal(err) }
	select {
	case <-provider.started:
	case <-time.After(time.Second): t.Fatal("worker did not start")
	}
	select {
	case got := <-result:
		if got.Err != nil { t.Fatal(got.Err) }
		if got.Block.MediaID != "voice" { t.Fatalf("unexpected block: %+v", got.Block) }
	case <-time.After(time.Second):
		t.Fatal("request did not complete")
	}
	if provider.calls.Load() != 1 { t.Fatalf("calls = %d, want 1", provider.calls.Load()) }
}

func TestLoaderRejectsFullQueueWithoutBlocking(t *testing.T) {
	provider := &blockingProvider{started: make(chan struct{}, 1)}
	loader, err := NewLoader(provider, 1, 1)
	if err != nil { t.Fatal(err) }
	defer loader.Close()
	request := Request{MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1}
	first, err := loader.TryRequest(context.Background(), request)
	if err != nil { t.Fatal(err) }
	select {
	case <-provider.started:
	case <-time.After(time.Second): t.Fatal("worker did not take first request")
	}
	second, err := loader.TryRequest(context.Background(), request)
	if err != nil { t.Fatal(err) }
	_, err = loader.TryRequest(context.Background(), request)
	if err == nil { t.Fatal("expected full queue error") }
	<-first
	<-second
}

func TestLoaderHonorsCancellation(t *testing.T) {
	provider := &blockingProvider{started: make(chan struct{}, 1)}
	loader, err := NewLoader(provider, 1, 1)
	if err != nil { t.Fatal(err) }
	defer loader.Close()
	ctx, cancel := context.WithCancel(context.Background())
	result, err := loader.TryRequest(ctx, Request{
		MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1,
	})
	if err != nil { t.Fatal(err) }
	cancel()
	select {
	case got, ok := <-result:
		if ok && !errors.Is(got.Err, context.Canceled) {
			t.Fatalf("result error = %v, want cancellation", got.Err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled request did not complete")
	}
}

func TestLoaderRejectsRequestsAfterClose(t *testing.T) {
	loader, err := NewLoader(&blockingProvider{}, 1, 1)
	if err != nil { t.Fatal(err) }
	loader.Close()
	_, err = loader.TryRequest(context.Background(), Request{
		MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1,
	})
	if err == nil { t.Fatal("expected closed loader error") }
}

func TestNewLoaderValidatesConfiguration(t *testing.T) {
	if _, err := NewLoader(nil, 1, 1); err == nil { t.Fatal("expected nil provider error") }
	if _, err := NewLoader(&blockingProvider{}, 0, 1); err == nil { t.Fatal("expected worker error") }
	if _, err := NewLoader(&blockingProvider{}, 1, 0); err == nil { t.Fatal("expected queue error") }
}

func TestLoaderCloseCompletesQueuedRequests(t *testing.T) {
	provider := &blockingProvider{started: make(chan struct{}, 1)}
	loader, err := NewLoader(provider, 1, 2)
	if err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first, err := loader.TryRequest(ctx, Request{MediaID:"voice", Revision:1, SamplesPerPeak:1, StartSample:0, EndSample:1})
	if err != nil { t.Fatal(err) }
	select {
	case <-provider.started:
	case <-time.After(time.Second): t.Fatal("worker did not start")
	}
	second, err := loader.TryRequest(context.Background(), Request{MediaID:"voice", Revision:1, SamplesPerPeak:1, StartSample:1, EndSample:2})
	if err != nil { t.Fatal(err) }
	loader.Close()
	for name, result := range map[string]<-chan Result{"in-flight":first, "queued":second} {
		select {
		case got, ok := <-result:
			if !ok { t.Fatalf("%s result channel closed without a result", name) }
			if got.Err == nil { t.Fatalf("%s request should be cancelled by Close", name) }
		case <-time.After(time.Second):
			t.Fatalf("%s request did not complete during Close", name)
		}
	}
}

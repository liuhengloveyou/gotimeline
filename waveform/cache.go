package waveform

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
)

type cacheKey struct {
	mediaID string
	revision uint64
	samplesPerPeak uint64
	startSample uint64
	endSample uint64
}

type cacheEntry struct {
	key cacheKey
	block Block
	bytes int64
}

// CachedProvider wraps a peak provider in a byte-bounded LRU cache. Cached
// blocks are copied on both insertion and retrieval so callers cannot mutate
// shared cache storage. Cache keys include media revision and exact sample
// range; hosts must advance revisions or invalidate entries when media changes.
type CachedProvider struct {
	provider Provider
	maxBytes int64
	mu sync.Mutex
	usedBytes int64
	items map[cacheKey]*list.Element
	lru *list.List
}

func NewCachedProvider(provider Provider, maxBytes int64) (*CachedProvider, error) {
	if provider == nil {
		return nil, errors.New("waveform provider is required")
	}
	if maxBytes <= 0 {
		return nil, errors.New("cache size must be positive")
	}
	return &CachedProvider{
		provider: provider,
		maxBytes: maxBytes,
		items: make(map[cacheKey]*list.Element),
		lru: list.New(),
	}, nil
}

func (c *CachedProvider) ReadPeaks(ctx context.Context, request Request) (Block, error) {
	if c == nil {
		return Block{}, errors.New("cached provider is nil")
	}
	if ctx == nil {
		return Block{}, errors.New("waveform request context is nil")
	}
	if err := validateRequest(request); err != nil {
		return Block{}, err
	}
	if err := ctx.Err(); err != nil {
		return Block{}, err
	}
	key := cacheKey{
		mediaID: request.MediaID,
		revision: request.Revision,
		samplesPerPeak: request.SamplesPerPeak,
		startSample: request.StartSample,
		endSample: request.EndSample,
	}
	c.mu.Lock()
	if element, ok := c.items[key]; ok {
		c.lru.MoveToFront(element)
		block := cloneBlock(element.Value.(*cacheEntry).block)
		c.mu.Unlock()
		return block, nil
	}
	c.mu.Unlock()

	block, err := c.provider.ReadPeaks(ctx, request)
	if err != nil {
		return Block{}, err
	}
	if err := validateBlockForRequest(block, request); err != nil {
		return Block{}, err
	}
	size, err := blockSize(block)
	if err != nil {
		return Block{}, err
	}
	result := cloneBlock(block)
	if size > c.maxBytes {
		return result, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.items[key]; ok {
		c.lru.MoveToFront(existing)
		return cloneBlock(existing.Value.(*cacheEntry).block), nil
	}
	entry := &cacheEntry{key: key, block: cloneBlock(block), bytes: size}
	element := c.lru.PushFront(entry)
	c.items[key] = element
	c.usedBytes += size
	for c.usedBytes > c.maxBytes {
		oldest := c.lru.Back()
		if oldest == nil {
			break
		}
		c.removeElement(oldest)
	}
	return result, nil
}

// InvalidateMedia removes every cached revision and range for a media asset.
func (c *CachedProvider) InvalidateMedia(mediaID string) int {
	if c == nil || mediaID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	for element := c.lru.Back(); element != nil; {
		previous := element.Prev()
		entry := element.Value.(*cacheEntry)
		if entry.key.mediaID == mediaID {
			c.removeElement(element)
			removed++
		}
		element = previous
	}
	return removed
}

// InvalidateRevision removes all ranges for one exact media revision.
func (c *CachedProvider) InvalidateRevision(mediaID string, revision uint64) int {
	if c == nil || mediaID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	for element := c.lru.Back(); element != nil; {
		previous := element.Prev()
		entry := element.Value.(*cacheEntry)
		if entry.key.mediaID == mediaID && entry.key.revision == revision {
			c.removeElement(element)
			removed++
		}
		element = previous
	}
	return removed
}

// Stats reports the current number of entries and their approximate payload
// size in bytes. It is intended for diagnostics, not synchronization decisions.
func (c *CachedProvider) Stats() (entries int, bytes int64) {
	if c == nil {
		return 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items), c.usedBytes
}

func (c *CachedProvider) removeElement(element *list.Element) {
	entry := element.Value.(*cacheEntry)
	delete(c.items, entry.key)
	c.usedBytes -= entry.bytes
	c.lru.Remove(element)
}

func validateRequest(request Request) error {
	if request.MediaID == "" {
		return errors.New("media ID is required")
	}
	if request.SamplesPerPeak == 0 {
		return errors.New("samples per peak must be positive")
	}
	if request.StartSample >= request.EndSample {
		return errors.New("waveform request sample range is invalid")
	}
	return nil
}

func validateBlockForRequest(block Block, request Request) error {
	if block.MediaID != request.MediaID || block.Revision != request.Revision {
		return errors.New("provider returned a block for a different media revision")
	}
	if block.SamplesPerPeak != request.SamplesPerPeak {
		return errors.New("provider returned a different waveform level")
	}
	first := request.StartSample / request.SamplesPerPeak
	last := request.EndSample / request.SamplesPerPeak
	if request.EndSample%request.SamplesPerPeak != 0 {
		last++
	}
	if block.FirstPeak != first {
		return fmt.Errorf("provider returned first peak %d; expected %d", block.FirstPeak, first)
	}
	expected := last - first
	if len(block.Channels) == 0 {
		return errors.New("provider returned no waveform channels")
	}
	for channelIndex, peaks := range block.Channels {
		if uint64(len(peaks)) != expected {
			return fmt.Errorf("provider channel %d returned %d peaks; expected %d", channelIndex, len(peaks), expected)
		}
		for peakIndex, peak := range peaks {
			if math.IsNaN(float64(peak.Min)) || math.IsNaN(float64(peak.Max)) ||
				math.IsInf(float64(peak.Min), 0) || math.IsInf(float64(peak.Max), 0) || peak.Min > peak.Max {
				return fmt.Errorf("provider returned invalid peak at channel %d index %d", channelIndex, peakIndex)
			}
		}
	}
	return nil
}

func blockSize(block Block) (int64, error) {
	var count uint64
	for _, channel := range block.Channels {
		if uint64(len(channel)) > math.MaxUint64-count {
			return 0, errors.New("waveform block size overflows")
		}
		count += uint64(len(channel))
	}
	if count > uint64(math.MaxInt64)/8 {
		return 0, errors.New("waveform block size overflows")
	}
	return int64(count * 8), nil
}

func cloneBlock(block Block) Block {
	out := block
	out.Channels = make([][]Peak, len(block.Channels))
	for i, channel := range block.Channels {
		out.Channels[i] = append([]Peak(nil), channel...)
	}
	return out
}

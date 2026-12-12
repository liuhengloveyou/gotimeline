package waveform

import (
	"context"
	"errors"
	"sync"
)

// Result is the completion of one asynchronous peak request.
type Result struct {
	Block Block
	Err error
}

type loadTask struct {
	ctx context.Context
	cancel context.CancelFunc
	request Request
	result chan Result
}

// Loader executes peak requests on a fixed worker pool. TryRequest never waits
// for queue capacity, so it is safe to call from pointer/render callbacks.
// Each caller gets a private result channel and copied blocks from the provider.
type Loader struct {
	provider Provider
	queue chan loadTask
	done chan struct{}
	root context.Context
	cancelRoot context.CancelFunc
	mu sync.Mutex
	workers sync.WaitGroup
	closeOnce sync.Once
}

// NewLoader creates a bounded asynchronous loader. queueCapacity limits pending
// requests; workers limits concurrent provider reads.
func NewLoader(provider Provider, workers, queueCapacity int) (*Loader, error) {
	if provider == nil {
		return nil, errors.New("waveform provider is required")
	}
	if workers < 1 {
		return nil, errors.New("worker count must be positive")
	}
	if queueCapacity < 1 {
		return nil, errors.New("queue capacity must be positive")
	}
	root, cancelRoot := context.WithCancel(context.Background())
	loader := &Loader{
		provider: provider,
		queue: make(chan loadTask, queueCapacity),
		done: make(chan struct{}),
		root: root,
		cancelRoot: cancelRoot,
	}
	loader.workers.Add(workers)
	for i := 0; i < workers; i++ {
		go loader.run()
	}
	return loader, nil
}

// TryRequest queues a request without waiting. The returned channel receives
// exactly one Result and is then closed. If the queue is full, the request is
// rejected immediately; callers can retry on a later frame.
func (l *Loader) TryRequest(ctx context.Context, request Request) (<-chan Result, error) {
	if l == nil {
		return nil, errors.New("waveform loader is nil")
	}
	if ctx == nil {
		return nil, errors.New("request context is nil")
	}
	if err := validateRequest(request); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	requestCtx, cancel := context.WithCancel(ctx)
	stopRootCancel := context.AfterFunc(l.root, cancel)
	result := make(chan Result, 1)
	task := loadTask{ctx: requestCtx, cancel: func() {
		stopRootCancel()
		cancel()
	}, request: request, result: result}

	l.mu.Lock()
	defer l.mu.Unlock()
	select {
	case <-l.done:
		task.cancel()
		return nil, errors.New("waveform loader is closed")
	default:
	}
	select {
	case l.queue <- task:
		return result, nil
	default:
		task.cancel()
		return nil, errors.New("waveform request queue is full")
	}
}

func (l *Loader) run() {
	defer l.workers.Done()
	for {
		select {
		case <-l.done:
			return
		case task := <-l.queue:
			if err := task.ctx.Err(); err != nil {
				task.result <- Result{Err: err}
				task.cancel()
				close(task.result)
				continue
			}
			block, err := l.provider.ReadPeaks(task.ctx, task.request)
			if task.ctx.Err() != nil {
				err = task.ctx.Err()
			}
			task.result <- Result{Block: block, Err: err}
			task.cancel()
			close(task.result)
		}
	}
}

// Close cancels in-flight reads, stops workers, and completes queued requests.
// Providers must honor request context cancellation for prompt shutdown.
func (l *Loader) Close() {
	if l == nil {
		return
	}
	l.closeOnce.Do(func() {
		l.mu.Lock()
		close(l.done)
		l.cancelRoot()
		l.mu.Unlock()
		l.workers.Wait()
		for {
			select {
			case task := <-l.queue:
				task.cancel()
				task.result <- Result{Err: errors.New("waveform loader is closed")}
				close(task.result)
			default:
				return
			}
		}
	})
}

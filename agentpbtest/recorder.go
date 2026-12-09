package agentpbtest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/allodium-co/contract/agentpb"
)

var ErrStreamEnded = errors.New("agentpbtest: stream ended")

func endedError(when string, cause error) error {
	if cause == nil {
		return fmt.Errorf("%w %s", ErrStreamEnded, when)
	}
	return fmt.Errorf("%w %s: %w", ErrStreamEnded, when, cause)
}

type recorder struct {
	mu      sync.Mutex
	frames  []*agentpb.AgentMessage
	changed chan struct{}
	ended   bool
	err     error
}

func newRecorder() *recorder {
	return &recorder{changed: make(chan struct{})}
}

func (r *recorder) add(m *agentpb.AgentMessage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frames = append(r.frames, m)
	r.notifyLocked()
}

func (r *recorder) end(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ended {
		return
	}
	r.ended = true
	r.err = err
	r.notifyLocked()
}

func (r *recorder) notifyLocked() {
	close(r.changed)
	r.changed = make(chan struct{})
}

func (r *recorder) snapshot() []*agentpb.AgentMessage {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]*agentpb.AgentMessage(nil), r.frames...)
}

func (r *recorder) endErr() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

func (r *recorder) waitFor(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return r.waitFrom(ctx, 0, match)
}

func (r *recorder) waitForNext(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	r.mu.Lock()
	next := len(r.frames)
	r.mu.Unlock()
	return r.waitFrom(ctx, next, match)
}

func (r *recorder) waitFrom(ctx context.Context, next int, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	for {
		r.mu.Lock()
		frames := r.frames[next:len(r.frames):len(r.frames)]
		ended, err, changed := r.ended, r.err, r.changed
		r.mu.Unlock()

		for _, m := range frames {
			if match(m) {
				return m, nil
			}
		}
		next += len(frames)
		if ended {
			return nil, endedError("before a matching frame arrived", err)
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for a matching frame: %w", ctx.Err())
		case <-changed:
		}
	}
}

package agentpbtest

import (
	"context"
	"slices"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/allodium-co/contract/agentpb"
)

type ackOnReceive struct{ grpc.EmptyServerOption }

func AckOnReceive() grpc.ServerOption { return ackOnReceive{} }

func asksForAckOnReceive(opts []grpc.ServerOption) bool {
	return slices.ContainsFunc(opts, func(opt grpc.ServerOption) bool {
		_, ok := opt.(ackOnReceive)
		return ok
	})
}

func (f *FakeControlPlane) ackOnReceipt(s *AgentStream, m *agentpb.AgentMessage) error {
	if !f.acksOnReceive || m.Usage == nil {
		return nil
	}
	return s.SendUsageAck(m.Usage.SampleID)
}

func HoldUsageSendUntilAckHandled() grpc.DialOption {
	return grpc.WithChainStreamInterceptor(holdUsageSendUntilAckHandled)
}

func holdUsageSendUntilAckHandled(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	cs, err := streamer(ctx, desc, cc, method, opts...)
	if err != nil {
		return nil, err
	}
	return &ackHoldingStream{
		ClientStream: cs,
		ctx:          ctx,
		awaiting:     map[string]chan struct{}{},
		ended:        make(chan struct{}),
	}, nil
}

type ackHoldingStream struct {
	grpc.ClientStream
	ctx context.Context

	mu                  sync.Mutex
	awaiting            map[string]chan struct{}
	receivedNotYetFreed []string

	endOnce sync.Once
	ended   chan struct{}
	endErr  error
}

func (h *ackHoldingStream) SendMsg(m any) error {
	sampleID, isUsage := usageSampleID(m)
	if !isUsage {
		return h.ClientStream.SendMsg(m)
	}
	handled := h.await(sampleID)
	if err := h.ClientStream.SendMsg(m); err != nil {
		h.stopAwaiting(sampleID)
		return err
	}
	return h.waitUntilHandled(sampleID, handled)
}

func (h *ackHoldingStream) waitUntilHandled(sampleID string, handled <-chan struct{}) error {
	var cause error
	select {
	case <-handled:
		return nil
	case <-h.ended:
		cause = h.endErr
	case <-h.ctx.Done():
		cause = status.FromContextError(h.ctx.Err()).Err()
	}
	select {
	case <-handled:
		return nil
	default:
	}
	h.stopAwaiting(sampleID)
	return endedError("before the usage sample's ack was handled", cause)
}

func (h *ackHoldingStream) RecvMsg(m any) error {
	h.freeSendsWhoseAckWasHandled()
	if err := h.ClientStream.RecvMsg(m); err != nil {
		h.end(err)
		return err
	}
	if msg, ok := m.(*agentpb.AgentMessage); ok && msg.UsageAck != nil {
		h.mu.Lock()
		h.receivedNotYetFreed = append(h.receivedNotYetFreed, msg.UsageAck.SampleID)
		h.mu.Unlock()
	}
	return nil
}

func (h *ackHoldingStream) freeSendsWhoseAckWasHandled() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, sampleID := range h.receivedNotYetFreed {
		if handled, ok := h.awaiting[sampleID]; ok {
			close(handled)
			delete(h.awaiting, sampleID)
		}
	}
	h.receivedNotYetFreed = nil
}

func (h *ackHoldingStream) await(sampleID string) <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	handled := make(chan struct{})
	h.awaiting[sampleID] = handled
	return handled
}

func (h *ackHoldingStream) stopAwaiting(sampleID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.awaiting, sampleID)
}

func (h *ackHoldingStream) end(err error) {
	h.endOnce.Do(func() {
		h.endErr = err
		close(h.ended)
	})
}

func usageSampleID(m any) (string, bool) {
	msg, ok := m.(*agentpb.AgentMessage)
	if !ok || msg.Usage == nil {
		return "", false
	}
	return msg.Usage.SampleID, true
}

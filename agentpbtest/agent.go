package agentpbtest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

type FakeAgent struct {
	conn   *grpc.ClientConn
	stream agentpb.AgentService_StreamCommandsClient
	cancel context.CancelFunc
	frames *recorder
	done   chan struct{}
	err    error

	sendMu sync.Mutex
}

type AgentOption func(*agentConfig)

type agentConfig struct {
	md       metadata.MD
	dialOpts []grpc.DialOption
}

func WithMetadata(kv ...string) AgentOption {
	return func(c *agentConfig) { c.md = metadata.Join(c.md, metadata.Pairs(kv...)) }
}

func WithDialOptions(opts ...grpc.DialOption) AgentOption {
	return func(c *agentConfig) { c.dialOpts = append(c.dialOpts, opts...) }
}

func NewFakeAgent(t testing.TB, target string, opts ...AgentOption) *FakeAgent {
	t.Helper()
	cfg := agentConfig{dialOpts: []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype(agentpb.ContentSubtype)),
	}}
	for _, opt := range opts {
		opt(&cfg)
	}

	conn, err := grpc.NewClient(target, cfg.dialOpts...)
	if err != nil {
		t.Fatalf("agentpbtest: dial %s: %v", target, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if cfg.md != nil {
		ctx = metadata.NewOutgoingContext(ctx, cfg.md)
	}
	stream, err := agentpb.NewAgentServiceClient(conn).StreamCommands(ctx)
	if err != nil {
		cancel()
		_ = conn.Close()
		t.Fatalf("agentpbtest: open stream to %s: %v", target, err)
	}

	a := &FakeAgent{
		conn:   conn,
		stream: stream,
		cancel: cancel,
		frames: newRecorder(),
		done:   make(chan struct{}),
	}
	go a.recvLoop()
	t.Cleanup(a.Close)
	return a
}

func (a *FakeAgent) recvLoop() {
	for {
		m, err := a.stream.Recv()
		if err != nil {
			a.err = err
			close(a.done)
			a.frames.end(err)
			return
		}
		a.frames.add(m)
	}
}

func (a *FakeAgent) Send(msg *agentpb.AgentMessage) error {
	a.sendMu.Lock()
	defer a.sendMu.Unlock()
	err := a.stream.Send(msg)
	if errors.Is(err, io.EOF) {
		<-a.done
		return endedError("before the frame was sent", a.err)
	}
	if err != nil {
		return fmt.Errorf("agentpbtest: send: %w", err)
	}
	return nil
}

func (a *FakeAgent) SendStatus(st *agentpb.ClusterStatus) error {
	return a.Send(&agentpb.AgentMessage{Status: st})
}

func (a *FakeAgent) SendObserved(st *clusterspec.ClusterStatus) error {
	return a.Send(&agentpb.AgentMessage{Observed: st})
}

func (a *FakeAgent) SendUsage(u *agentpb.UsageReport) error {
	return a.Send(&agentpb.AgentMessage{Usage: u})
}

func (a *FakeAgent) Received() []*agentpb.AgentMessage { return a.frames.snapshot() }

func (a *FakeAgent) WaitFor(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return a.frames.waitFor(ctx, match)
}

func (a *FakeAgent) WaitForNext(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return a.frames.waitForNext(ctx, match)
}

func (a *FakeAgent) WaitForDesired(ctx context.Context) (*clusterspec.ClusterSpec, error) {
	m, err := a.WaitFor(ctx, HasDesired)
	if err != nil {
		return nil, err
	}
	return m.Desired, nil
}

func (a *FakeAgent) CloseSend() error {
	a.sendMu.Lock()
	defer a.sendMu.Unlock()
	return a.stream.CloseSend()
}

func (a *FakeAgent) Close() {
	a.cancel()
	<-a.done
	_ = a.conn.Close()
}

func (a *FakeAgent) Done() <-chan struct{} { return a.done }

func (a *FakeAgent) Err() error {
	select {
	case <-a.done:
		return a.err
	default:
		return nil
	}
}

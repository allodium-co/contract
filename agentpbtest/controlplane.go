package agentpbtest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

type FakeControlPlane struct {
	srv    *grpc.Server
	lis    net.Listener
	frames *recorder

	acksOnReceive bool

	mu       sync.Mutex
	streams  []*AgentStream
	accepted int
	arrived  chan struct{}
}

func NewFakeControlPlane(t testing.TB, opts ...grpc.ServerOption) *FakeControlPlane {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("agentpbtest: listen: %v", err)
	}
	f := &FakeControlPlane{
		srv:     grpc.NewServer(append([]grpc.ServerOption{grpc.WaitForHandlers(true)}, opts...)...),
		lis:     lis,
		frames:  newRecorder(),
		arrived: make(chan struct{}),

		acksOnReceive: asksForAckOnReceive(opts),
	}
	agentpb.RegisterAgentServiceServer(f.srv, (*fakeAgentService)(f))
	go func() { _ = f.srv.Serve(lis) }()
	t.Cleanup(f.Close)
	return f
}

func (f *FakeControlPlane) Addr() string { return f.lis.Addr().String() }

func (f *FakeControlPlane) Close() {
	f.srv.Stop()
	f.frames.end(errors.New("fake control plane closed"))
}

func (f *FakeControlPlane) Accept(ctx context.Context) (*AgentStream, error) {
	for {
		f.mu.Lock()
		if f.accepted < len(f.streams) {
			s := f.streams[f.accepted]
			f.accepted++
			f.mu.Unlock()
			return s, nil
		}
		arrived := f.arrived
		f.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for an agent stream: %w", ctx.Err())
		case <-arrived:
		}
	}
}

func (f *FakeControlPlane) Received() []*agentpb.AgentMessage { return f.frames.snapshot() }

func (f *FakeControlPlane) WaitFor(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return f.frames.waitFor(ctx, match)
}

func (f *FakeControlPlane) WaitForNext(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return f.frames.waitForNext(ctx, match)
}

func (f *FakeControlPlane) register(s *AgentStream) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.streams = append(f.streams, s)
	close(f.arrived)
	f.arrived = make(chan struct{})
}

type fakeAgentService FakeControlPlane

func (svc *fakeAgentService) StreamCommands(stream agentpb.AgentService_StreamCommandsServer) error {
	f := (*FakeControlPlane)(svc)
	md, _ := metadata.FromIncomingContext(stream.Context())
	s := &AgentStream{
		md:      md.Copy(),
		frames:  newRecorder(),
		sends:   make(chan sendRequest),
		closing: make(chan error, 1),
		done:    make(chan struct{}),
	}
	f.register(s)

	recvErr := make(chan error, 1)
	go func() {
		for {
			m, err := stream.Recv()
			if err != nil {
				recvErr <- err
				return
			}
			f.frames.add(m)
			s.frames.add(m)
			if err := f.ackOnReceipt(s, m); err != nil {
				recvErr <- err
				return
			}
		}
	}()

	err := s.serve(stream, recvErr)
	s.err = err
	close(s.done)
	s.frames.end(err)
	return err
}

type AgentStream struct {
	md      metadata.MD
	frames  *recorder
	sends   chan sendRequest
	closing chan error
	done    chan struct{}
	err     error
}

type sendRequest struct {
	msg    *agentpb.AgentMessage
	result chan error
}

func (s *AgentStream) serve(stream agentpb.AgentService_StreamCommandsServer, recvErr <-chan error) error {
	for {
		select {
		case req := <-s.sends:
			if err := stream.Send(req.msg); err != nil {
				req.result <- err
				return err
			}
			req.result <- nil
		case err := <-s.closing:
			return err
		case err := <-recvErr:
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}

func (s *AgentStream) Metadata() metadata.MD { return s.md }

func (s *AgentStream) Send(msg *agentpb.AgentMessage) error {
	req := sendRequest{msg: msg, result: make(chan error, 1)}
	select {
	case s.sends <- req:
		return <-req.result
	case <-s.done:
		return endedError("before the frame was sent", s.err)
	}
}

func (s *AgentStream) SendDesired(spec *clusterspec.ClusterSpec) error {
	return s.Send(&agentpb.AgentMessage{Desired: spec})
}

func (s *AgentStream) SendUsageAck(sampleID string) error {
	return s.Send(&agentpb.AgentMessage{UsageAck: &agentpb.UsageAck{SampleID: sampleID}})
}

func (s *AgentStream) Received() []*agentpb.AgentMessage { return s.frames.snapshot() }

func (s *AgentStream) WaitFor(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return s.frames.waitFor(ctx, match)
}

func (s *AgentStream) WaitForNext(ctx context.Context, match func(*agentpb.AgentMessage) bool) (*agentpb.AgentMessage, error) {
	return s.frames.waitForNext(ctx, match)
}

func (s *AgentStream) Close(err error) {
	select {
	case s.closing <- err:
	default:
	}
	<-s.done
}

func (s *AgentStream) Done() <-chan struct{} { return s.done }

func (s *AgentStream) Err() error {
	select {
	case <-s.done:
		return s.err
	default:
		return nil
	}
}

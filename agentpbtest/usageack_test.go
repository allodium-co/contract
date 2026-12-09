package agentpbtest_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/agentpbtest"
)

func usageSample(sampleID string) *agentpb.AgentMessage {
	m := agentpbtest.UsageFrame()
	m.Usage.SampleID = sampleID
	return m
}

func openStreamHoldingUsageSends(t *testing.T, addr string) agentpb.AgentService_StreamCommandsClient {
	t.Helper()
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype(agentpb.ContentSubtype)),
		agentpbtest.HoldUsageSendUntilAckHandled())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	stream, err := agentpb.NewAgentServiceClient(conn).StreamCommands(testCtx(t))
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	return stream
}

type ackHandlingAgent struct {
	ackArrived chan string
	finishAck  chan struct{}
	ended      chan error

	mu      sync.Mutex
	handled []string
}

func startAckHandlingAgent(stream agentpb.AgentService_StreamCommandsClient, ackArrived chan string, finishAck chan struct{}) *ackHandlingAgent {
	a := &ackHandlingAgent{ackArrived: ackArrived, finishAck: finishAck, ended: make(chan error, 1)}
	go a.receive(stream)
	return a
}

func (a *ackHandlingAgent) receive(stream agentpb.AgentService_StreamCommandsClient) {
	for {
		m, err := stream.Recv()
		if err != nil {
			a.ended <- err
			return
		}
		if m.UsageAck != nil {
			a.handle(m.UsageAck.SampleID)
		}
	}
}

func (a *ackHandlingAgent) handle(sampleID string) {
	if a.ackArrived != nil {
		a.ackArrived <- sampleID
		<-a.finishAck
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.handled = append(a.handled, sampleID)
}

func (a *ackHandlingAgent) handledAcks() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.handled)
}

func TestFakeControlPlaneAckOnReceiveAcksEachUsageSampleOnItsStream(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t, agentpbtest.AckOnReceive())
	client := openRawStream(t, cp.Addr())

	for _, m := range []*agentpb.AgentMessage{usageSample("s-1"), agentpbtest.StatusFrame(), usageSample("s-2")} {
		if err := client.Send(m); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{"s-1", "s-2"} {
		got, err := client.Recv()
		if err != nil {
			t.Fatal(err)
		}
		if got.UsageAck == nil || got.UsageAck.SampleID != want {
			t.Fatalf("agent received %+v, want the ack of %s", got, want)
		}
	}

	s, err := cp.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(s.Received()); got != 3 {
		t.Errorf("stream recorded %d frames, want all 3 the agent sent", got)
	}
}

func TestHeldUsageSendReturnsOnlyAfterTheAgentHandledItsAck(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t, agentpbtest.AckOnReceive())
	stream := openStreamHoldingUsageSends(t, cp.Addr())
	ackArrived := make(chan string)
	finishAck := make(chan struct{})
	agent := startAckHandlingAgent(stream, ackArrived, finishAck)

	sent := make(chan error, 1)
	go func() { sent <- stream.Send(usageSample("s-1")) }()

	select {
	case got := <-ackArrived:
		if got != "s-1" {
			t.Fatalf("agent received the ack of %s, want s-1", got)
		}
	case err := <-sent:
		t.Fatalf("Send returned %v before the agent received the ack", err)
	case <-ctx.Done():
		t.Fatal("the fake never acked the usage sample")
	}
	select {
	case err := <-sent:
		t.Fatalf("Send returned %v while the agent was still handling the ack", err)
	default:
	}
	close(finishAck)

	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	if got := agent.handledAcks(); !slices.Equal(got, []string{"s-1"}) {
		t.Errorf("when Send returned the agent had handled acks %v, want [s-1]", got)
	}
}

func TestHeldUsageSendSeesEverySampleAckedOnceInOrder(t *testing.T) {
	cp := agentpbtest.NewFakeControlPlane(t, agentpbtest.AckOnReceive())
	stream := openStreamHoldingUsageSends(t, cp.Addr())
	agent := startAckHandlingAgent(stream, nil, nil)

	var want []string
	for _, id := range []string{"s-1", "s-2", "s-3"} {
		if err := stream.Send(usageSample(id)); err != nil {
			t.Fatal(err)
		}
		want = append(want, id)
		if got := agent.handledAcks(); !slices.Equal(got, want) {
			t.Fatalf("after sending %s the agent had handled acks %v, want %v", id, got, want)
		}
	}
}

func TestHeldUsageSendFailsWhenTheStreamEndsBeforeAnAck(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t)
	stream := openStreamHoldingUsageSends(t, cp.Addr())
	agent := startAckHandlingAgent(stream, nil, nil)

	if err := stream.Send(agentpbtest.StatusFrame()); err != nil {
		t.Fatalf("a frame other than usage was held: %v", err)
	}
	sent := make(chan error, 1)
	go func() { sent <- stream.Send(usageSample("s-1")) }()

	s, err := cp.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.WaitFor(ctx, agentpbtest.HasUsage); err != nil {
		t.Fatal(err)
	}
	s.Close(status.Error(codes.Unavailable, "control plane restarting"))

	err = <-sent
	if !errors.Is(err, agentpbtest.ErrStreamEnded) || status.Code(err) != codes.Unavailable {
		t.Errorf("Send = %v, want ErrStreamEnded with Unavailable", err)
	}
	if got := agent.handledAcks(); len(got) != 0 {
		t.Errorf("agent handled acks %v, want none", got)
	}
	<-agent.ended
}

func TestHeldUsageSendReturnsWhenTheStreamContextIsCancelled(t *testing.T) {
	cp := agentpbtest.NewFakeControlPlane(t, agentpbtest.AckOnReceive())
	conn, err := grpc.NewClient(cp.Addr(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype(agentpb.ContentSubtype)),
		agentpbtest.HoldUsageSendUntilAckHandled())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx, cancel := context.WithCancel(testCtx(t))
	stream, err := agentpb.NewAgentServiceClient(conn).StreamCommands(ctx)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}

	sent := make(chan error, 1)
	go func() { sent <- stream.Send(usageSample("s-1")) }()
	s, err := cp.Accept(testCtx(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.WaitFor(testCtx(t), agentpbtest.HasUsage); err != nil {
		t.Fatal(err)
	}
	cancel()

	err = <-sent
	if !errors.Is(err, agentpbtest.ErrStreamEnded) || status.Code(err) != codes.Canceled {
		t.Errorf("Send = %v, want ErrStreamEnded with Canceled", err)
	}
}

type samplesAwaitingAck struct {
	mu   sync.Mutex
	sent map[string]bool
}

func (s *samplesAwaitingAck) recordSent(sampleID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent[sampleID] = true
}

func (s *samplesAwaitingAck) ack(sampleID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sent, sampleID)
}

func (s *samplesAwaitingAck) stillAwaiting(sampleID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sent[sampleID]
}

func (s *samplesAwaitingAck) ackEach(stream agentpb.AgentService_StreamCommandsClient) {
	for {
		m, err := stream.Recv()
		if err != nil {
			return
		}
		if m.UsageAck != nil {
			s.ack(m.UsageAck.SampleID)
		}
	}
}

func TestHeldUsageSendTellsApartRecordingASampleBeforeAndAfterSendingIt(t *testing.T) {
	for _, tc := range []struct {
		name               string
		recordBeforeSend   bool
		wantStillAwaitsAck bool
	}{
		{name: "recorded as sent before the send is acked", recordBeforeSend: true, wantStillAwaitsAck: false},
		{name: "recorded as sent after the send returned misses the ack", recordBeforeSend: false, wantStillAwaitsAck: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cp := agentpbtest.NewFakeControlPlane(t, agentpbtest.AckOnReceive())
			stream := openStreamHoldingUsageSends(t, cp.Addr())
			samples := &samplesAwaitingAck{sent: map[string]bool{}}
			go samples.ackEach(stream)

			if tc.recordBeforeSend {
				samples.recordSent("s-1")
			}
			if err := stream.Send(usageSample("s-1")); err != nil {
				t.Fatal(err)
			}
			if !tc.recordBeforeSend {
				samples.recordSent("s-1")
			}

			if got := samples.stillAwaiting("s-1"); got != tc.wantStillAwaitsAck {
				t.Errorf("sample still awaiting its ack = %v, want %v", got, tc.wantStillAwaitsAck)
			}
		})
	}
}

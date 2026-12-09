package agentpbtest_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/agentpbtest"
)

func TestFakeAgentAgainstFakeControlPlane(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t)
	agent := agentpbtest.NewFakeAgent(t, cp.Addr(),
		agentpbtest.WithMetadata("agent-id", "agent-acme", "workspace-id", "ws-1"))

	stream, err := cp.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := stream.Metadata().Get("workspace-id"); !reflect.DeepEqual(got, []string{"ws-1"}) {
		t.Errorf("workspace-id = %v, want [ws-1]", got)
	}

	if err := agent.SendStatus(agentpbtest.StatusFrame().Status); err != nil {
		t.Fatal(err)
	}
	if err := agent.SendObserved(agentpbtest.ObservedFrame().Observed); err != nil {
		t.Fatal(err)
	}
	if err := agent.SendUsage(agentpbtest.UsageFrame().Usage); err != nil {
		t.Fatal(err)
	}
	for _, up := range []struct {
		match func(*agentpb.AgentMessage) bool
		want  *agentpb.AgentMessage
	}{
		{agentpbtest.HasStatus, agentpbtest.StatusFrame()},
		{agentpbtest.HasObserved, agentpbtest.ObservedFrame()},
		{agentpbtest.HasUsage, agentpbtest.UsageFrame()},
	} {
		got, err := cp.WaitFor(ctx, up.match)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, up.want) {
			t.Errorf("control plane received\n %+v\nwant\n %+v", got, up.want)
		}
	}

	if err := stream.SendUsageAck(agentpbtest.UsageFrame().Usage.SampleID); err != nil {
		t.Fatal(err)
	}
	ack, err := agent.WaitFor(ctx, agentpbtest.AcksSample(agentpbtest.UsageFrame().Usage.SampleID))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ack, agentpbtest.UsageAckFrame()) {
		t.Errorf("agent received\n %+v\nwant\n %+v", ack, agentpbtest.UsageAckFrame())
	}

	want := agentpbtest.DesiredFrame().Desired
	if err := stream.SendDesired(want); err != nil {
		t.Fatal(err)
	}
	got, err := agent.WaitForDesired(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("agent received\n %+v\nwant\n %+v", got, want)
	}

	stream.Close(status.Error(codes.Unavailable, "control plane restarting"))
	<-agent.Done()
	if code := status.Code(agent.Err()); code != codes.Unavailable {
		t.Errorf("agent saw %v, want Unavailable", agent.Err())
	}
}

type preContentSubtypeAgentCodec struct{}

func (preContentSubtypeAgentCodec) Marshal(v any) ([]byte, error) { return json.Marshal(v) }
func (preContentSubtypeAgentCodec) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
func (preContentSubtypeAgentCodec) Name() string { return "" }

func TestFakeAgentStreamIsGRPCJSON(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t)
	agentpbtest.NewFakeAgent(t, cp.Addr())

	stream, err := cp.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stream.Metadata().Get("content-type"), []string{"application/grpc+json"}; !reflect.DeepEqual(got, want) {
		t.Errorf("content-type = %v, want %v", got, want)
	}
}

func TestFakeControlPlaneRejectsJSONSentWithoutContentSubtype(t *testing.T) {
	ctx := testCtx(t)
	cp := agentpbtest.NewFakeControlPlane(t)
	agent := agentpbtest.NewFakeAgent(t, cp.Addr(), agentpbtest.WithDialOptions(
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype(""), grpc.ForceCodec(preContentSubtypeAgentCodec{})),
	))

	stream, err := cp.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stream.Metadata().Get("content-type"), []string{"application/grpc"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("content-type = %v, want %v", got, want)
	}
	if err := agent.SendUsage(agentpbtest.UsageFrame().Usage); err != nil && status.Code(err) != codes.Internal {
		t.Fatal(err)
	}

	select {
	case <-agent.Done():
	case <-ctx.Done():
		t.Fatalf("stream is still open after a frame sent without a content-subtype; control plane decoded %d frames", len(cp.Received()))
	}
	if code := status.Code(agent.Err()); code != codes.Internal {
		t.Errorf("agent saw %v, want Internal", agent.Err())
	}
	if got := cp.Received(); len(got) != 0 {
		t.Errorf("control plane decoded %d frames sent without a content-subtype, want none: %+v", len(got), got)
	}
}

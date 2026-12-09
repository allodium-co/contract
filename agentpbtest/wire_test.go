package agentpbtest_test

import (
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

func TestFakeControlPlaneAcceptsEitherCodecName(t *testing.T) {
	for _, tc := range []struct {
		name            string
		dialOpts        []grpc.DialOption
		wantContentType string
	}{
		{
			name:            "json content-subtype",
			dialOpts:        []grpc.DialOption{grpc.WithDefaultCallOptions(grpc.CallContentSubtype(agentpb.ContentSubtype))},
			wantContentType: "application/grpc+json",
		},
		{
			name:            "no content-subtype",
			wantContentType: "application/grpc",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testCtx(t)
			cp := agentpbtest.NewFakeControlPlane(t)
			agent := agentpbtest.NewFakeAgent(t, cp.Addr(), agentpbtest.WithDialOptions(tc.dialOpts...))

			if err := agent.SendUsage(agentpbtest.UsageFrame().Usage); err != nil {
				t.Fatal(err)
			}
			stream, err := cp.Accept(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got := stream.Metadata().Get("content-type"); !reflect.DeepEqual(got, []string{tc.wantContentType}) {
				t.Errorf("content-type = %v, want [%s]", got, tc.wantContentType)
			}
			up, err := stream.WaitFor(ctx, agentpbtest.HasUsage)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(up, agentpbtest.UsageFrame()) {
				t.Errorf("control plane received\n %+v\nwant\n %+v", up, agentpbtest.UsageFrame())
			}

			want := agentpbtest.DesiredFrame().Desired
			if err := stream.SendDesired(want); err != nil {
				t.Fatal(err)
			}
			down, err := agent.WaitForDesired(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(down, want) {
				t.Errorf("agent received\n %+v\nwant\n %+v", down, want)
			}
		})
	}
}

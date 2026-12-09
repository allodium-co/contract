package agentpb_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"google.golang.org/grpc/encoding"

	"github.com/allodium-co/contract/agentpb"
)

func TestImportingAgentpbLeavesGRPCProtoCodecAlone(t *testing.T) {
	if c := encoding.GetCodec("proto"); c != nil {
		t.Errorf(`encoding.GetCodec("proto") = %T, want nil: grpc registers only a CodecV2 under "proto"`, c)
	}
	c := encoding.GetCodecV2("proto")
	if c == nil {
		t.Fatal(`encoding.GetCodecV2("proto") = nil, want grpc's protobuf codec`)
	}
	if got, want := reflect.TypeOf(c).Elem().PkgPath(), "google.golang.org/grpc/encoding/proto"; got != want {
		t.Errorf(`encoding.GetCodecV2("proto") is from %s, want %s`, got, want)
	}
	if _, err := c.Marshal(&agentpb.AgentMessage{}); err == nil {
		t.Error(`grpc's "proto" codec marshalled an AgentMessage, so it is not protobuf`)
	}
}

func TestJSONCodecIsRegisteredUnderContentSubtype(t *testing.T) {
	c := encoding.GetCodec(agentpb.ContentSubtype)
	if c == nil {
		t.Fatalf("encoding.GetCodec(%q) = nil", agentpb.ContentSubtype)
	}
	msg := &agentpb.AgentMessage{UsageAck: &agentpb.UsageAck{SampleID: "s1"}}
	buf, err := c.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf) != string(want) {
		t.Errorf("wire bytes = %s, want %s", buf, want)
	}
	var back agentpb.AgentMessage
	if err := c.Unmarshal(buf, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&back, msg) {
		t.Errorf("round trip = %+v, want %+v", &back, msg)
	}
}

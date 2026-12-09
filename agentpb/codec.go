package agentpb

import (
	"encoding/json"

	"google.golang.org/grpc/encoding"
)

const ContentSubtype = "json"

const replacesGRPCDefaultProtoCodec = "proto"

func init() {
	encoding.RegisterCodec(jsonCodec{name: ContentSubtype})
	encoding.RegisterCodec(jsonCodec{name: replacesGRPCDefaultProtoCodec})
}

type jsonCodec struct{ name string }

func (jsonCodec) Marshal(v interface{}) ([]byte, error)      { return json.Marshal(v) }
func (jsonCodec) Unmarshal(data []byte, v interface{}) error { return json.Unmarshal(data, v) }
func (c jsonCodec) Name() string                             { return c.name }

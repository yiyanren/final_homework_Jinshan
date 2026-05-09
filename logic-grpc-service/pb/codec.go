package pb

import (
	"encoding/json"

	"google.golang.org/grpc/encoding"
)

// JSONCodec overrides the default "proto" codec so that plain Go structs with
// json tags can be sent over gRPC without running protoc.
type JSONCodec struct{}

func (JSONCodec) Marshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func (JSONCodec) Unmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

func (JSONCodec) Name() string { return "proto" }

func init() {
	encoding.RegisterCodec(JSONCodec{})
}

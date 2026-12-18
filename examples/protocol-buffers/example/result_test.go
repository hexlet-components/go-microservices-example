package result

import (
	"google.golang.org/protobuf/proto"
	"hexlet.local/protocol-buffers/checks"
	"testing"
)

func TestWireFormat(t *testing.T) {
	for _, ms := range []*int64{nil, proto.Int64(0)} {
		in := &checks.GetResultResponse{AuditId: "a1", ResultId: "r1", ElapsedMs: ms}
		data, err := proto.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		out := new(checks.GetResultResponse)
		if err := proto.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
		if !proto.Equal(in, out) {
			t.Fatal(out)
		}
		t.Logf("bytes=%x elapsed present=%v", data, out.ElapsedMs != nil)
	}
}

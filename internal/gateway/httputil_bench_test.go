package gateway

import (
	"encoding/json"
	"testing"
)

func BenchmarkJSONMarshalRequestLog(b *testing.B) {
	type requestLog struct {
		TraceID string `json:"traceID"`
		Latency int64  `json:"latencyMs"`
		Path    string `json:"path"`
	}
	log := requestLog{TraceID: "trace-123", Latency: 142, Path: "/orders"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(log)
	}
}

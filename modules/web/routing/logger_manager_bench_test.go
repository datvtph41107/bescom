package routing

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

// Match ingress: the cleanup stays in the request goroutine. Keep this outside
// b.Loop so the compiler can optimize the Track call as it does in ingress.
func trackOne(m *LoggerRequestManager, ctx context.Context, id string) {
	end := m.Track(ctx, id)
	defer end()
}

// Isolate one registration and removal on an initialized, otherwise empty map.
// Context, record and request ID creation are shared by all three cases.
func BenchmarkRequestTracking(b *testing.B) {
	ctx := WithHTTPRecord(b.Context(), "GET", "/api/v1/me/workspaces/42/settings", "127.0.0.1:54321")
	record := getRequestRecord(ctx)
	id := fmt.Sprintf("%032x", 1024)
	var key any = id
	var entries sync.Map
	entries.Store(key, record)
	entries.CompareAndDelete(key, record)
	b.Run("MapBoxed", func(b *testing.B) {
		for b.Loop() {
			entries.Store(key, record)
			entries.CompareAndDelete(key, record)
		}
	})
	b.Run("MapString", func(b *testing.B) {
		for b.Loop() {
			entries.Store(id, record)
			entries.CompareAndDelete(id, record)
		}
	})
	b.Run("Track", func(b *testing.B) {
		var m LoggerRequestManager
		trackOne(&m, ctx, id)
		for b.Loop() {
			trackOne(&m, ctx, id)
		}
		m.Range(func(string, RequestRecordInfo) bool {
			b.Fatal("leaked request")
			return false
		})
	})
}

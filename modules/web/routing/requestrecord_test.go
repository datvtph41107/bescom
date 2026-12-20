package routing

import (
	"context"
	"sync"
	"testing"
)

func TestRequestRecordLifecycle(t *testing.T) {
	parent := t.Context()
	first := GetFuncInfo(TestRequestRecordLifecycle)
	second := GetFuncInfo(TestRequestRecordConcurrentReaders)
	RecordRoutePattern(parent, "GET /ignored")
	RecordFuncInfo(parent, first)()
	if got := GetRequestRecordInfo(parent); got != (RequestRecordInfo{}) {
		t.Fatalf("unexpected record: %+v", got)
	}

	ctx := WithRequestRecord(parent)
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	if getRequestRecord(ctx) != getRequestRecord(child) {
		t.Fatal("lost record on derived context")
	}
	initial := GetRequestRecordInfo(ctx)
	if !initial.HasRecord || initial.StartTime.IsZero() || initial.FuncInfo != nil || initial.Pattern != "" {
		t.Fatal(initial)
	}
	RecordRoutePattern(child, "GET /settings")
	end := RecordFuncInfo(child, first)
	live := GetRequestRecordInfo(ctx)
	if live.StartTime != initial.StartTime || live.FuncInfo != first || live.Pattern != "GET /settings" {
		t.Fatal(live)
	}
	RecordFuncInfo(child, second)()
	end()
	cancel()
	if got := GetRequestRecordInfo(ctx); got.FuncInfo != second || live.FuncInfo != first {
		t.Fatal("last handler or snapshot lost", got, live)
	}
	fresh := WithRequestRecord(ctx)
	if getRequestRecord(fresh) == getRequestRecord(ctx) || GetRequestRecordInfo(fresh).FuncInfo != nil {
		t.Fatal("new request inherited metadata")
	}
}

func TestRequestRecordConcurrentReaders(t *testing.T) {
	ctx := WithRequestRecord(t.Context())
	fn := GetFuncInfo(TestRequestRecordConcurrentReaders)
	start := GetRequestRecordInfo(ctx).StartTime
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				info := GetRequestRecordInfo(ctx)
				if !info.HasRecord || info.StartTime != start || (info.Pattern != "" && info.Pattern != "GET /settings") || (info.FuncInfo != nil && info.FuncInfo != fn) {
					t.Errorf("unexpected snapshot: %+v", info)
					return
				}
			}
		})
	}
	for range 1000 {
		RecordRoutePattern(ctx, "GET /settings")
		RecordFuncInfo(ctx, fn)()
	}
	wg.Wait()
}

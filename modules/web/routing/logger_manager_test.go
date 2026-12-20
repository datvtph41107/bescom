package routing

import "testing"

func TestRequestManagerOwnership(t *testing.T) {
	var m, other LoggerRequestManager
	first := WithRequestRecord(t.Context())
	second := WithRequestRecord(t.Context())
	m.Track(t.Context(), "missing")()
	m.Track(first, "")()
	end := m.Track(first, "one")
	other.Range(func(string, RequestRecordInfo) bool { t.Fatal("record shared across managers"); return false })
	// Simulate a reused key and a late end from the previous request.
	finish := m.Track(second, "one")
	end()
	RecordRoutePattern(second, "GET /settings")
	visits := 0
	m.Range(func(id string, info RequestRecordInfo) bool {
		visits++
		if id != "one" || info != GetRequestRecordInfo(second) {
			t.Fatalf("unexpected record %q %+v", id, info)
		}
		// A visitor must be able to publish metadata after the snapshot.
		RecordFuncInfo(second, GetFuncInfo(TestRequestManagerOwnership))()
		return true
	})
	finish()
	finish()
	if visits != 1 || GetRequestRecordInfo(second).FuncInfo == nil {
		t.Fatal("record lifetime or snapshot mismatch")
	}
	m.Range(func(string, RequestRecordInfo) bool { t.Fatal("record leaked"); return false })
}

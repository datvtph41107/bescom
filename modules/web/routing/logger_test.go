package routing

import (
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestRouterOutcome(t *testing.T) {
	const limit = 3 * time.Second
	for _, tc := range []struct {
		name   string
		event  RequestLog
		level  log.Level
		action string
	}{
		{"fast", RequestLog{Status: 200, Elapsed: limit - time.Nanosecond}, log.INFO, "completed"},
		{"threshold", RequestLog{Status: 200, Elapsed: limit}, log.WARN, "slow_completed"},
		{"above", RequestLog{Status: 200, Elapsed: limit + time.Nanosecond}, log.WARN, "slow_completed"},
		{"already slow", RequestLog{Status: 200, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.INFO, "completed"},
		{"client error without handler", RequestLog{Status: 499}, log.INFO, "completed"},
		{"server error", RequestLog{Status: 500}, log.ERROR, "completed"},
		{"write error", RequestLog{Status: 200, WriteFailed: true}, log.WARN, "failed"},
		{"slow write error", RequestLog{Status: 200, Elapsed: limit, WriteFailed: true}, log.WARN, "failed"},
		{"write error during error response", RequestLog{Status: 500, WriteFailed: true}, log.ERROR, "failed"},
		{"slow server error", RequestLog{Status: 503, Elapsed: limit}, log.ERROR, "slow_completed"},
		{"server error after warning", RequestLog{Status: 599, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.ERROR, "completed"},
		{"aborted before write", RequestLog{Aborted: true}, log.WARN, "failed"},
		{"aborted after write", RequestLog{Status: 200, Aborted: true, Elapsed: limit}, log.WARN, "failed"},
		{"aborted after warning", RequestLog{Status: 200, Aborted: true, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.WARN, "failed"},
		{"aborted server error", RequestLog{Status: 500, Aborted: true}, log.ERROR, "failed"},
		{"inner recovery", RequestLog{Status: 500, RequestRecordInfo: RequestRecordInfo{RecoveredPanic: true}}, log.ERROR, "failed"},
	} {
		level, action := routerOutcome(tc.event, limit)
		if level != tc.level || action != tc.action {
			t.Errorf("%s: got %v %s, want %v %s", tc.name, level, action, tc.level, tc.action)
		}
	}
	if level, action := routerOutcome(RequestLog{Status: 200, Elapsed: limit}, 0); level != log.INFO || action != "completed" {
		t.Errorf("disabled threshold: %v %s", level, action)
	}
}

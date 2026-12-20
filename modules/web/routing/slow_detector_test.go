package routing

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestSlowDetectorThreshold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var m LoggerRequestManager
		ctx := WithRequestRecord(t.Context())
		end := m.Track(ctx, "settings")
		defer end()
		var count int
		stop := m.StartSlowQueryDetector(t.Context(), 3*time.Second, func(id string, info RequestRecordInfo, elapsed time.Duration) {
			count++
			if id != "settings" || info.Pattern != "GET /settings" || elapsed != 3*time.Second || !info.SlowReported {
				t.Errorf("id=%s info=%+v elapsed=%s", id, info, elapsed)
			}
			// The callback owns a snapshot and can take the metadata lock again.
			RecordFuncInfo(ctx, GetFuncInfo(TestSlowDetectorThreshold))()
		})
		defer stop()
		synctest.Wait()
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if count != 0 {
			t.Fatal("warned too early")
		}
		RecordRoutePattern(ctx, "GET /settings")
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if count != 1 || GetRequestRecordInfo(ctx).FuncInfo == nil {
			t.Fatalf("warnings=%d", count)
		}
		m.Range(func(string, RequestRecordInfo) bool { t.Fatal("reported request still in scan"); return false })
	})
}

func TestSlowDetectorStop(t *testing.T) {
	for _, mode := range []string{"disabled", "cancel", "stop"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var m LoggerRequestManager
				parent, cancel := context.WithCancel(t.Context())
				defer cancel()
				threshold := time.Second
				if mode == "disabled" {
					threshold = 0
				}
				ctx := WithRequestRecord(t.Context())
				defer m.Track(ctx, "pending")()
				stop := m.StartSlowQueryDetector(parent, threshold, func(string, RequestRecordInfo, time.Duration) {
					t.Error("unexpected slow warning")
				})
				synctest.Wait()
				switch mode {
				case "cancel":
					cancel()
				case "stop":
					stop()
				}
				time.Sleep(5 * time.Second)
				synctest.Wait()
				stop()
				if GetRequestRecordInfo(ctx).SlowReported {
					t.Fatal("unexpected claim")
				}
			})
		})
	}
}

func TestSlowDetectorEndAndShutdownWaitForWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var m LoggerRequestManager
		ctx := WithRequestRecord(t.Context())
		end := m.Track(ctx, "a")
		entered, release := make(chan struct{}), make(chan struct{})
		stop := m.StartSlowQueryDetector(t.Context(), time.Second, func(string, RequestRecordInfo, time.Duration) {
			close(entered)
			<-release
		})
		<-entered
		finished, stopped := make(chan struct{}), make(chan struct{})
		go func() { end(); close(finished) }()
		go func() { stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-finished:
			t.Error("completion overtook the warning")
		case <-stopped:
			t.Error("shutdown returned during a scan")
		default:
		}
		close(release)
		<-finished
		<-stopped
	})
}

func TestSlowDetectorStaleRange(t *testing.T) {
	var m LoggerRequestManager
	ctx := WithRequestRecord(t.Context())
	end := m.Track(ctx, "same")
	stale := getRequestRecord(ctx)
	end()
	other := WithRequestRecord(t.Context())
	defer m.Track(other, "same")()
	m.reportSlow("same", stale, time.Second, func(string, RequestRecordInfo, time.Duration) { t.Fatal("stale warning") })
	if v, ok := m.reqRecords.Load("same"); !ok || v != getRequestRecord(other) {
		t.Fatal("replacement lost")
	}
}

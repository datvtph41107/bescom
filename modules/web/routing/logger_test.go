package routing

import (
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestRouterOutcome(t *testing.T) {
	const limit = 3 * time.Second
	for _, tc := range []struct {
		elapsed, threshold time.Duration
		aborted, reported  bool
		level              log.Level
		action             string
	}{
		{limit - time.Nanosecond, limit, false, false, log.INFO, "completed"},
		{limit, limit, false, false, log.WARN, "slow_completed"},
		{limit + time.Nanosecond, limit, false, false, log.WARN, "slow_completed"},
		{limit, 0, false, false, log.INFO, "completed"},
		{limit, limit, true, false, log.WARN, "failed"},
		{limit, limit, false, true, log.INFO, "completed"},
		{limit, limit, true, true, log.WARN, "failed"},
	} {
		level, action := routerOutcome(tc.aborted, tc.reported, tc.elapsed, tc.threshold)
		if level != tc.level || action != tc.action {
			t.Errorf("%+v: %v %s", tc, level, action)
		}
	}
}

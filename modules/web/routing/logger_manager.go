package routing

// Event identifies the point in the request lifecycle.
type Event int

const (
	StartEvent Event = iota
	EndEvent
)

type logPrinterFunc func(Event, *requestRecord)

type loggerRequestManager struct {
	logPrint logPrinterFunc
}

// Defer the returned function directly so it can observe and propagate a panic.
func (m *loggerRequestManager) handleRequestRecord(record *requestRecord) func() {
	m.logPrint(StartEvent, record)
	return func() {
		p := recover()
		record.panicked = p != nil
		m.logPrint(EndEvent, record)
		if p != nil {
			panic(p)
		}
	}
}

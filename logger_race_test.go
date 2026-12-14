package log_test

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"charm.land/log/v2"
)

// TestConcurrentLogAndConfigure pins the race from #176: a logger that keeps
// logging while another goroutine changes its configuration must not read the
// configuration fields it is writing. Before the fix, `go test -race` reports
// a data race on the prefix, the formatter, the time function and the styles,
// and a torn read of those fields is what prints garbage or panics.
func TestConcurrentLogAndConfigure(t *testing.T) {
	var buf bytes.Buffer
	l := log.New(&buf)

	var stop atomic.Bool
	var wg sync.WaitGroup

	// The writer goroutines only log.
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				l.Info("concurrent", "key", "value")
			}
		}()
	}

	// The configurator changes every field the log path reads.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			l.SetPrefix("p")
			l.SetFormatter(log.TextFormatter)
			l.SetTimeFunction(func(t time.Time) time.Time { return t })
			l.SetReportCaller(true)
			l.SetStyles(log.DefaultStyles())
			l.SetReportTimestamp(true)
		}
		stop.Store(true)
	}()

	wg.Wait()
}

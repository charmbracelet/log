package log

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
)

func TestSubLogger(t *testing.T) {
	var buf bytes.Buffer
	l := New(colorprofile.NewWriter(&buf, os.Environ()))
	cases := []struct {
		name     string
		expected string
		msg      string
		fields   []any
		kvs      []any
	}{
		{
			name:     "sub logger nil fields",
			expected: "INFO  info\n",
			msg:      "info",
			fields:   nil,
			kvs:      nil,
		},
		{
			name:     "sub logger info",
			expected: "INFO  info foo=bar\n",
			msg:      "info",
			fields:   []any{"foo", "bar"},
			kvs:      nil,
		},
		{
			name:     "sub logger info with kvs",
			expected: "INFO  info foo=bar foobar=baz\n",
			msg:      "info",
			fields:   []any{"foo", "bar"},
			kvs:      []any{"foobar", "baz"},
		},
		{
			name:     "emoji",
			expected: "INFO  👍 🐱\n",
			msg:      "👍 🐱",
			fields:   nil,
			kvs:      nil,
		},
	}
	for _, c := range cases {
		buf.Reset()
		t.Run(c.name, func(t *testing.T) {
			l.With(c.fields...).Info(c.msg, c.kvs...)
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestWrongLevel(t *testing.T) {
	var buf bytes.Buffer
	cases := []struct {
		name     string
		expected string
		level    Level
	}{
		{
			name:     "wrong level",
			expected: "",
			level:    Level(999),
		},
		{
			name:     "wrong level negative",
			expected: "INFO  info\n",
			level:    Level(-999),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buf.Reset()
			l := New(colorprofile.NewWriter(&buf, os.Environ()))
			l.SetLevel(c.level)
			l.Info("info")
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestLogFormatter(t *testing.T) {
	var buf bytes.Buffer
	l := New(colorprofile.NewWriter(&buf, os.Environ()))
	l.SetLevel(DebugLevel)
	cases := []struct {
		name     string
		format   string
		args     []any
		fun      func(string, ...any)
		expected string
	}{
		{
			name:     "info format",
			format:   "%s %s",
			args:     []any{"foo", "bar"},
			fun:      l.Infof,
			expected: "INFO  foo bar\n",
		},
		{
			name:     "debug format",
			format:   "%s %s",
			args:     []any{"foo", "bar"},
			fun:      l.Debugf,
			expected: "DEBUG foo bar\n",
		},
		{
			name:     "warn format",
			format:   "%s %s",
			args:     []any{"foo", "bar"},
			fun:      l.Warnf,
			expected: "WARN  foo bar\n",
		},
		{
			name:     "error format",
			format:   "%s %s",
			args:     []any{"foo", "bar"},
			fun:      l.Errorf,
			expected: "ERROR foo bar\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buf.Reset()
			c.fun(c.format, "foo", "bar")
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestEmptyMessage(t *testing.T) {
	var buf bytes.Buffer
	l := New(colorprofile.NewWriter(&buf, os.Environ()))
	cases := []struct {
		name     string
		expected string
		msg      string
		fields   []any
		kvs      []any
	}{
		{
			name:     "empty message nil fields",
			expected: "INFO \n",
			msg:      "",
			fields:   nil,
			kvs:      nil,
		},
		{
			name:     "empty message with fields",
			expected: "INFO  foo=bar\n",
			msg:      "",
			fields:   []any{"foo", "bar"},
			kvs:      nil,
		},
		{
			name:     "empty message with fields & kvs",
			expected: "INFO  foo=bar foobar=baz\n",
			msg:      "",
			fields:   []any{"foo", "bar"},
			kvs:      []any{"foobar", "baz"},
		},
	}
	for _, c := range cases {
		buf.Reset()
		t.Run(c.name, func(t *testing.T) {
			l.With(c.fields...).Info(c.msg, c.kvs...)
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestLogWithPrefix(t *testing.T) {
	var buf bytes.Buffer
	cases := []struct {
		name     string
		expected string
		prefix   string
		msg      string
	}{
		{
			name:     "with prefix",
			expected: "INFO  prefix: info\n",
			prefix:   "prefix",
			msg:      "info",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buf.Reset()
			l := New(colorprofile.NewWriter(&buf, os.Environ()))
			l.SetPrefix(c.prefix)
			l.Info(c.msg)
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestLogWithRaceCondition(t *testing.T) {
	w := io.Discard
	cases := []struct {
		name string
	}{
		{
			name: "must be run with -race",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := New(w)

			var done sync.WaitGroup

			longArgs := make([]any, 0, 1000)
			for i := 0; i < 1000; i++ {
				longArgs = append(longArgs, fmt.Sprintf("arg%d", i), fmt.Sprintf("val%d", i))
			}
			l = l.With(longArgs...)

			for i := 0; i < 100; i++ {
				done.Add(1)
				go func() {
					ll := l.With("arg1", "val1", "arg2", "val2")
					ll.Info("kinda long long log message")
					done.Done()
				}()

				done.Add(1)
				go func() {
					l.Info("kinda long log message")
					done.Done()
				}()
			}
			done.Wait()
		})
	}
}

type blockingWriter struct {
	entered    chan struct{}
	release    chan struct{}
	overlapped chan struct{}
	overlap    sync.Once
	active     atomic.Int32
	first      atomic.Bool
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	w.active.Add(1)
	if w.first.CompareAndSwap(false, true) {
		close(w.entered)
		<-w.release
	} else if w.active.Load() > 1 {
		w.overlap.Do(func() { close(w.overlapped) })
	}
	w.active.Add(-1)
	return len(p), nil
}

func TestWithSerializesSharedWriter(t *testing.T) {
	w := &blockingWriter{
		entered:    make(chan struct{}),
		release:    make(chan struct{}),
		overlapped: make(chan struct{}),
	}
	parent := New(w)
	child := parent.With("source", "child")
	done := make(chan struct{}, 2)

	go func() {
		parent.Info("parent")
		done <- struct{}{}
	}()
	<-w.entered

	go func() {
		child.Info("child")
		done <- struct{}{}
	}()

	select {
	case <-w.overlapped:
		t.Error("With() should serialize writes shared with its parent")
	case <-time.After(time.Second):
	}

	close(w.release)
	for range 2 {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("logging did not complete")
		}
	}
}

func TestRace(t *testing.T) {
	t.Parallel()

	w := io.Discard
	l := New(w)
	for i := 0; i < 100; i++ {
		t.Run("race", func(t *testing.T) {
			t.Parallel()
			s := l.StandardLog()
			l.Info("foo")
			l.GetLevel()
			l.Print("foo")

			s.Print("foo")
			s.Writer().Write([]byte("bar"))
			s.Output(1, "baz")

			l.SetOutput(w)
			l.Debug("foo")
			l.SetLevel(InfoLevel)
			l.GetPrefix()

			o := l.With("foo", "bar")
			o.Printf("foo %s", "bar")
			o.SetTimeFormat(time.Kitchen)
			o.Warn("foo")
			o.SetOutput(w)
			o.Error("foo")
			o.SetFormatter(JSONFormatter)
		})
	}
}

func TestCustomLevel(t *testing.T) {
	var buf bytes.Buffer
	level500 := Level(500)
	l := New(&buf)
	l.SetLevel(level500)
	l.Logf(level500, "foo")
	assert.Equal(t, "foo\n", buf.String())
}

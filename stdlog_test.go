package log

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStdLog(t *testing.T) {
	var buf bytes.Buffer
	l := New(colorprofile.NewWriter(&buf, os.Environ()))
	cases := []struct {
		f        func(l *log.Logger)
		name     string
		expected string
	}{
		{
			name:     "simple",
			expected: "INFO  info\n",
			f:        func(l *log.Logger) { l.Print("info") },
		},
		{
			name:     "without level",
			expected: "INFO  coffee\n",
			f:        func(l *log.Logger) { l.Print("coffee") },
		},
		{
			name:     "error level",
			expected: "ERROR coffee\n",
			f:        func(l *log.Logger) { l.Print("ERROR coffee") },
		},
		{
			name:     "short error level",
			expected: "ERROR coffee\n",
			f:        func(l *log.Logger) { l.Print("ERR coffee") },
		},
		{
			name:     "colon after a level",
			expected: "ERROR : coffee\n",
			f:        func(l *log.Logger) { l.Print("ERROR: coffee") },
		},
		{
			name:     "word starting with debug",
			expected: "INFO  DEBUGGER waiting\n",
			f:        func(l *log.Logger) { l.Print("DEBUGGER waiting") },
		},
		{
			name:     "word starting with info",
			expected: "INFO  INFORMATION ready\n",
			f:        func(l *log.Logger) { l.Print("INFORMATION ready") },
		},
		{
			name:     "error code starting with err",
			expected: "INFO  ERR_42\n",
			f:        func(l *log.Logger) { l.Print("ERR_42") },
		},
		{
			name:     "unicode letter after info",
			expected: "INFO  INFOé\n",
			f:        func(l *log.Logger) { l.Print("INFOé") },
		},
	}
	for _, c := range cases {
		buf.Reset()
		t.Run(c.name, func(t *testing.T) {
			l.SetOutput(colorprofile.NewWriter(&buf, os.Environ()))
			l.SetTimeFunction(_zeroTime)
			c.f(l.StandardLog())
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestStdLog_forceLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := New(colorprofile.NewWriter(&buf, os.Environ()))
	cases := []struct {
		name     string
		expected string
		level    Level
	}{
		{
			name:     "debug",
			expected: "",
			level:    DebugLevel,
		},
		{
			name:     "info",
			expected: "INFO  coffee\n",
			level:    InfoLevel,
		},
		{
			name:     "error",
			expected: "ERROR coffee\n",
			level:    ErrorLevel,
		},
	}
	for _, c := range cases {
		buf.Reset()
		t.Run(c.name, func(t *testing.T) {
			l := logger.StandardLog(StandardLogOptions{ForceLevel: c.level})
			l.Print("coffee")
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

func TestStdLog_writer(t *testing.T) {
	var buf bytes.Buffer
	logger := New(colorprofile.NewWriter(&buf, os.Environ()))
	logger.SetReportCaller(true)
	_, file, line, ok := runtime.Caller(0)
	require.True(t, ok)
	cases := []struct {
		name     string
		expected string
		level    Level
	}{
		{
			name:     "debug",
			expected: "",
			level:    DebugLevel,
		},
		{
			name:     "info",
			expected: fmt.Sprintf("INFO  <log/%s:%d> coffee\n", filepath.Base(file), line+27),
			level:    InfoLevel,
		},
		{
			name:     "error",
			expected: fmt.Sprintf("ERROR <log/%s:%d> coffee\n", filepath.Base(file), line+27),
			level:    ErrorLevel,
		},
	}
	for _, c := range cases {
		buf.Reset()
		t.Run(c.name, func(t *testing.T) {
			l := log.New(logger.StandardLog(StandardLogOptions{ForceLevel: c.level}).Writer(), "", 0)
			l.Print("coffee")
			assert.Equal(t, c.expected, buf.String())
		})
	}
}

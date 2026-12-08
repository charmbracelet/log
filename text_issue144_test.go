package log

import (
	"bytes"
	"strings"
	"testing"
)

// A message containing a carriage return, tab or other control character must
// not be written to the terminal verbatim: a CR rewrites the current line, and
// control sequences can drive the terminal. Issue #144.
func TestTextFormatterEscapesControlCharactersInMessage(t *testing.T) {
	tests := []struct {
		name     string
		msg      string
		expected string
	}{
		{name: "carriage return", msg: "a\rb", expected: `a\rb`},
		{name: "tab", msg: "a\tb", expected: `a\tb`},
		{name: "bell", msg: "a\ab", expected: `a\u0007b`},
		{name: "ansi escape", msg: "a\x1b[31mb", expected: `a\u001b[31mb`},
		{name: "newline preserved", msg: "a\nb", expected: "a\nb"},
		// A CR is escaped but the newline that follows it is preserved, so the
		// message still occupies two lines.
		{name: "carriage return and newline", msg: "a\r\nb", expected: "a\\r\nb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := New(&buf)
			logger.SetFormatter(TextFormatter)
			logger.SetLevel(DebugLevel)
			logger.Error(tt.msg)

			got := buf.String()
			if !strings.Contains(got, tt.expected) {
				t.Fatalf("message %q: expected output to contain %q, got %q",
					tt.msg, tt.expected, got)
			}
			if strings.ContainsAny(got, "\r") {
				t.Fatalf("message %q: output still contains a raw carriage return: %q",
					tt.msg, got)
			}
		})
	}
}

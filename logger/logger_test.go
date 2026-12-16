package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoggerTextOutput(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	l := &Logger{w: &buf, json: false}

	l.Info("test message", "key", "value")
	output := buf.String()

	if !strings.Contains(output, "INFO") {
		t.Error("missing INFO level")
	}
	if !strings.Contains(output, "test message") {
		t.Error("missing message")
	}
	if !strings.Contains(output, "key") {
		t.Error("missing key")
	}
}

func TestLoggerJSONOutput(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	l := &Logger{w: &buf, json: true}

	l.Info("test message", "count", 42)
	output := buf.String()

	if !strings.Contains(output, `"level":"INFO"`) {
		t.Error("missing level in JSON")
	}
	if !strings.Contains(output, `"msg":"test message"`) {
		t.Error("missing msg in JSON")
	}
	if !strings.Contains(output, `"count":42`) {
		t.Error("missing count in JSON")
	}
}

func TestLoggerSteps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		json bool
		want string
	}{
		{
			name: "step text",
			json: false,
			want: "▶",
		},
		{
			name: "step json",
			json: true,
			want: `"STEP"`,
		},
		{
			name: "done text",
			json: false,
			want: "✓",
		},
		{
			name: "done json",
			json: true,
			want: `"DONE"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			l := &Logger{w: &buf, json: tt.json}

			if tt.want == "▶" || tt.want == `"STEP"` {
				l.Step("working...")
			} else {
				l.Done("finished")
			}

			output := buf.String()
			if !strings.Contains(output, tt.want) {
				t.Errorf("output %q missing %q", output, tt.want)
			}
		})
	}
}

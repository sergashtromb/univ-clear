package logger

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Logger provides structured logging to stdout.
type Logger struct {
	w      io.Writer
	json   bool
	prefix string
}

// New creates a new Logger.
// If json is true, all output is JSON-formatted.
func New(json bool) *Logger {
	return &Logger{
		w:    os.Stdout,
		json: json,
	}
}

// Info logs an informational message.
func (l *Logger) Info(msg string, keysAndValues ...any) {
	l.log("INFO", msg, keysAndValues...)
}

// Warn logs a warning.
func (l *Logger) Warn(msg string, keysAndValues ...any) {
	l.log("WARN", msg, keysAndValues...)
}

// Error logs an error.
func (l *Logger) Error(msg string, keysAndValues ...any) {
	l.log("ERROR", msg, keysAndValues...)
}

// Debug logs a debug message (only when verbose).
func (l *Logger) Debug(msg string, keysAndValues ...any) {
	l.log("DEBUG", msg, keysAndValues...)
}

// Step logs a step/progress message.
func (l *Logger) Step(msg string) {
	if l.json {
		l.log("STEP", msg)
	} else {
		fmt.Fprintf(l.w, "  ▶ %s\n", msg)
	}
}

// Done logs a completion message.
func (l *Logger) Done(msg string) {
	if l.json {
		l.log("DONE", msg)
	} else {
		fmt.Fprintf(l.w, "  ✓ %s\n", msg)
	}
}

func (l *Logger) log(level, msg string, kv ...any) {
	ts := time.Now().Format("15:04:05")

	if l.json {
		fmt.Fprintf(l.w, `{"time":"%s","level":"%s","msg":"%s"`, ts, level, msg)
		for i := 0; i+1 < len(kv); i += 2 {
			fmt.Fprintf(l.w, `,"%v":%v`, kv[i], jsonVal(kv[i+1]))
		}
		fmt.Fprintln(l.w, "}")
	} else {
		fmt.Fprintf(l.w, "[%s] %s %s", ts, level, msg)
		for _, v := range kv {
			fmt.Fprintf(l.w, " %v", v)
		}
		fmt.Fprintln(l.w)
	}
}

// jsonVal formats a value for JSON output.
func jsonVal(v any) string {
	switch val := v.(type) {
	case string:
		return `"` + val + `"`
	case int, int64, float64:
		return fmt.Sprintf("%v", val)
	case bool:
		return fmt.Sprintf("%v", val)
	default:
		return `"` + fmt.Sprintf("%v", val) + `"`
	}
}

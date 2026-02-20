package chainedlog

import (
	"fmt"
	"io"
	"time"
)

// Event is a builder interface for logging events.
type Event interface {
	Any(key string, value any) Event
	String(key, value string) Event
	Int(key string, value int) Event
	Int64(key string, value int64) Event
	Uint64(key string, value uint64) Event
	Float64(key string, value float64) Event
	Bool(key string, value bool) Event
	Time(key string, value time.Time) Event
	Duration(key string, value time.Duration) Event
	Err(err error) Event
	Stringer(key string, value fmt.Stringer) Event
	Strs(key string, values []string) Event
	Ints(key string, values []int) Event
	Dict(key string, dict map[string]any) Event

	Msg(msg string)
	Msgf(format string, args ...any)
	Send()
}

// Logger is a structured logging interface.
type Logger interface {
	Trace() Event
	Debug() Event
	Info() Event
	Warn() Event
	Error() Event
	Panic() Event
	Fatal() Event

	With() Context
	WithLevel(level Level) Event
	SetWriters(ws ...io.Writer)
}

// Context is a builder for creating sub-loggers.
type Context interface {
	Any(key string, value any) Context
	String(key, value string) Context
	Int(key string, value int) Context
	Int64(key string, value int64) Context
	Uint64(key string, value uint64) Context
	Float64(key string, value float64) Context
	Bool(key string, value bool) Context
	Time(key string, value time.Time) Context
	Duration(key string, value time.Duration) Context
	Err(err error) Context
	Stringer(key string, value fmt.Stringer) Context
	Strs(key string, values []string) Context
	Ints(key string, values []int) Context
	Dict(key string, dict map[string]any) Context
	Logger() Logger
}

// Level is a logging level.
type Level int8

const (
	TraceLevel Level = iota + 1
	DebugLevel
	InfoLevel
	WarnLevel
	ErrorLevel
	PanicLevel
	FatalLevel
)

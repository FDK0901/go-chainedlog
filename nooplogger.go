package chainedlog

import (
	"fmt"
	"io"
	"time"
)

type noopEvent struct{}

var _noopEvent noopEvent

func (e *noopEvent) Any(key string, value any) Event                { return e }
func (e *noopEvent) String(key, value string) Event                 { return e }
func (e *noopEvent) Int(key string, value int) Event                { return e }
func (e *noopEvent) Int64(key string, value int64) Event            { return e }
func (e *noopEvent) Uint64(key string, value uint64) Event          { return e }
func (e *noopEvent) Float64(key string, value float64) Event        { return e }
func (e *noopEvent) Bool(key string, value bool) Event              { return e }
func (e *noopEvent) Time(key string, value time.Time) Event         { return e }
func (e *noopEvent) Duration(key string, value time.Duration) Event { return e }
func (e *noopEvent) Err(err error) Event                            { return e }
func (e *noopEvent) Stringer(key string, value fmt.Stringer) Event  { return e }
func (e *noopEvent) Strs(key string, values []string) Event         { return e }
func (e *noopEvent) Ints(key string, values []int) Event            { return e }
func (e *noopEvent) Dict(key string, dict map[string]any) Event     { return e }
func (e *noopEvent) Msg(msg string)                                 {}
func (e *noopEvent) Msgf(format string, args ...any)                {}
func (e *noopEvent) Send()                                          {}

type noopContext struct{}

var _noopContext noopContext

func (c *noopContext) Any(key string, value any) Context                { return c }
func (c *noopContext) String(key, value string) Context                 { return c }
func (c *noopContext) Int(key string, value int) Context                { return c }
func (c *noopContext) Int64(key string, value int64) Context            { return c }
func (c *noopContext) Uint64(key string, value uint64) Context          { return c }
func (c *noopContext) Float64(key string, value float64) Context        { return c }
func (c *noopContext) Bool(key string, value bool) Context              { return c }
func (c *noopContext) Time(key string, value time.Time) Context         { return c }
func (c *noopContext) Duration(key string, value time.Duration) Context { return c }
func (c *noopContext) Err(err error) Context                            { return c }
func (c *noopContext) Stringer(key string, value fmt.Stringer) Context  { return c }
func (c *noopContext) Strs(key string, values []string) Context         { return c }
func (c *noopContext) Ints(key string, values []int) Context            { return c }
func (c *noopContext) Dict(key string, dict map[string]any) Context     { return c }
func (c *noopContext) Logger() Logger { return &_noopLogger }

type noopLogger struct{}

var _noopLogger noopLogger

func NewNoOpLogger() Logger { return &_noopLogger }

func (l *noopLogger) Trace() Event                { return &_noopEvent }
func (l *noopLogger) Debug() Event                { return &_noopEvent }
func (l *noopLogger) Info() Event                 { return &_noopEvent }
func (l *noopLogger) Warn() Event                 { return &_noopEvent }
func (l *noopLogger) Error() Event                { return &_noopEvent }
func (l *noopLogger) Panic() Event                { return &_noopEvent }
func (l *noopLogger) Fatal() Event                { return &_noopEvent }
func (l *noopLogger) With() Context               { return &_noopContext }
func (l *noopLogger) WithLevel(level Level) Event { return &_noopEvent }
func (l *noopLogger) SetWriters(ws ...io.Writer)  {}

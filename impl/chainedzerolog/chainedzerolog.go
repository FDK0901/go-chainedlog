package chainedzerolog

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/FDK0901/go-chainedlog"
	"github.com/rs/zerolog"
)

type chainedZerologLogger struct {
	zl zerolog.Logger
}

func NewZerologBase() zerolog.Logger {
	output := zerolog.MultiLevelWriter(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339Nano,
	})
	return zerolog.New(output).With().Timestamp().Logger()
}

func NewZerolog(zl zerolog.Logger) chainedlog.Logger {
	return &chainedZerologLogger{zl: zl}
}

func (l *chainedZerologLogger) Trace() chainedlog.Event { return &zerologEvent{e: l.zl.Trace()} }
func (l *chainedZerologLogger) Debug() chainedlog.Event { return &zerologEvent{e: l.zl.Debug()} }
func (l *chainedZerologLogger) Info() chainedlog.Event  { return &zerologEvent{e: l.zl.Info()} }
func (l *chainedZerologLogger) Warn() chainedlog.Event  { return &zerologEvent{e: l.zl.Warn()} }
func (l *chainedZerologLogger) Error() chainedlog.Event { return &zerologEvent{e: l.zl.Error()} }
func (l *chainedZerologLogger) Panic() chainedlog.Event { return &zerologEvent{e: l.zl.Panic()} }
func (l *chainedZerologLogger) Fatal() chainedlog.Event { return &zerologEvent{e: l.zl.Fatal()} }

func (l *chainedZerologLogger) With() chainedlog.Context {
	return &zerologContext{ctx: l.zl.With()}
}

func (l *chainedZerologLogger) WithLevel(level chainedlog.Level) chainedlog.Event {
	return &zerologEvent{e: l.zl.WithLevel(toZerologLevel(level))}
}

func (l *chainedZerologLogger) SetWriters(ws ...io.Writer) {
	output := make([]io.Writer, 0, len(ws)+1)
	for _, w := range ws {
		if _, ok := w.(zerolog.ConsoleWriter); ok {
			continue
		} else {
			output = append(output, w)
		}
	}
	output = append(output, zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339Nano,
	})
	l.zl = l.zl.Output(zerolog.MultiLevelWriter(output...))
}

type zerologEvent struct {
	e *zerolog.Event
}

func (e *zerologEvent) Any(key string, value any) chainedlog.Event {
	e.e = e.e.Any(key, value)
	return e
}

func (e *zerologEvent) String(key, value string) chainedlog.Event {
	e.e = e.e.Str(key, value)
	return e
}

func (e *zerologEvent) Stringer(key string, value fmt.Stringer) chainedlog.Event {
	e.e = e.e.Stringer(key, value)
	return e
}

func (e *zerologEvent) Int(key string, value int) chainedlog.Event {
	e.e = e.e.Int(key, value)
	return e
}

func (e *zerologEvent) Int64(key string, value int64) chainedlog.Event {
	e.e = e.e.Int64(key, value)
	return e
}

func (e *zerologEvent) Uint64(key string, value uint64) chainedlog.Event {
	e.e = e.e.Uint64(key, value)
	return e
}

func (e *zerologEvent) Float64(key string, value float64) chainedlog.Event {
	e.e = e.e.Float64(key, value)
	return e
}

func (e *zerologEvent) Bool(key string, value bool) chainedlog.Event {
	e.e = e.e.Bool(key, value)
	return e
}

func (e *zerologEvent) Time(key string, value time.Time) chainedlog.Event {
	e.e = e.e.Time(key, value)
	return e
}

func (e *zerologEvent) Duration(key string, value time.Duration) chainedlog.Event {
	e.e = e.e.Dur(key, value)
	return e
}

func (e *zerologEvent) Err(err error) chainedlog.Event {
	e.e = e.e.Stack().Err(err)
	return e
}

func (e *zerologEvent) Strs(key string, values []string) chainedlog.Event {
	e.e = e.e.Strs(key, values)
	return e
}

func (e *zerologEvent) Ints(key string, values []int) chainedlog.Event {
	e.e = e.e.Ints(key, values)
	return e
}

func (e *zerologEvent) Dict(key string, dict map[string]any) chainedlog.Event {
	d := zerolog.Dict()
	for k, v := range dict {
		d = d.Any(k, v)
	}
	e.e = e.e.Dict(key, d)
	return e
}

func (e *zerologEvent) Msg(msg string) {
	e.e.Msg(msg)
}

func (e *zerologEvent) Msgf(format string, args ...any) {
	e.e.Msgf(format, args...)
}

func (e *zerologEvent) Send() {
	e.e.Send()
}

type zerologContext struct {
	ctx zerolog.Context
}

func (c *zerologContext) Any(key string, value any) chainedlog.Context {
	c.ctx = c.ctx.Any(key, value)
	return c
}

func (c *zerologContext) String(key, value string) chainedlog.Context {
	c.ctx = c.ctx.Str(key, value)
	return c
}

func (c *zerologContext) Int(key string, value int) chainedlog.Context {
	c.ctx = c.ctx.Int(key, value)
	return c
}

func (c *zerologContext) Int64(key string, value int64) chainedlog.Context {
	c.ctx = c.ctx.Int64(key, value)
	return c
}

func (c *zerologContext) Uint64(key string, value uint64) chainedlog.Context {
	c.ctx = c.ctx.Uint64(key, value)
	return c
}

func (c *zerologContext) Float64(key string, value float64) chainedlog.Context {
	c.ctx = c.ctx.Float64(key, value)
	return c
}

func (c *zerologContext) Bool(key string, value bool) chainedlog.Context {
	c.ctx = c.ctx.Bool(key, value)
	return c
}

func (c *zerologContext) Time(key string, value time.Time) chainedlog.Context {
	c.ctx = c.ctx.Time(key, value)
	return c
}

func (c *zerologContext) Duration(key string, value time.Duration) chainedlog.Context {
	c.ctx = c.ctx.Dur(key, value)
	return c
}

func (c *zerologContext) Stringer(key string, value fmt.Stringer) chainedlog.Context {
	c.ctx = c.ctx.Stringer(key, value)
	return c
}

func (c *zerologContext) Strs(key string, values []string) chainedlog.Context {
	c.ctx = c.ctx.Strs(key, values)
	return c
}

func (c *zerologContext) Ints(key string, values []int) chainedlog.Context {
	c.ctx = c.ctx.Ints(key, values)
	return c
}

func (c *zerologContext) Dict(key string, dict map[string]any) chainedlog.Context {
	d := zerolog.Dict()
	for k, v := range dict {
		d = d.Any(k, v)
	}
	c.ctx = c.ctx.Dict(key, d)
	return c
}

func (c *zerologContext) Err(err error) chainedlog.Context {
	c.ctx = c.ctx.Err(err)
	return c
}

func (c *zerologContext) Logger() chainedlog.Logger {
	return &chainedZerologLogger{zl: c.ctx.Logger()}
}

func toZerologLevel(level chainedlog.Level) zerolog.Level {
	switch level {
	case chainedlog.TraceLevel:
		return zerolog.TraceLevel
	case chainedlog.DebugLevel:
		return zerolog.DebugLevel
	case chainedlog.InfoLevel:
		return zerolog.InfoLevel
	case chainedlog.WarnLevel:
		return zerolog.WarnLevel
	case chainedlog.ErrorLevel:
		return zerolog.ErrorLevel
	case chainedlog.PanicLevel:
		return zerolog.PanicLevel
	case chainedlog.FatalLevel:
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}

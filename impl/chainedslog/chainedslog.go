package chainedslog

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/FDK0901/go-chainedlog"
	"github.com/lmittmann/tint"
)

const (
	LevelTrace slog.Level = -8
	LevelDebug slog.Level = slog.LevelDebug
	LevelInfo  slog.Level = slog.LevelInfo
	LevelWarn  slog.Level = slog.LevelWarn
	LevelError slog.Level = slog.LevelError
	LevelFatal slog.Level = 12
	LevelPanic slog.Level = 16
)

const (
	colorBlack = iota
	colorRed
	colorGreen
	colorYellow
	colorBlue
	colorMagenta
	colorCyan
	colorWhite

	colorBold     = 1
	colorDarkGray = 90
)

var (
	FormattedLevels = map[slog.Level]string{
		LevelTrace: "TRC",
		LevelDebug: "DBG",
		LevelInfo:  "INF",
		LevelWarn:  "WRN",
		LevelError: "ERR",
		LevelFatal: "FTL",
		LevelPanic: "PNC",
	}
	LevelColors = map[slog.Level]int{
		LevelTrace: colorBlue,
		LevelDebug: colorWhite,
		LevelInfo:  colorGreen,
		LevelWarn:  colorYellow,
		LevelError: colorRed,
		LevelFatal: colorRed,
		LevelPanic: colorRed,
	}
)

type chainedSlogLogger struct {
	sl *slog.Logger
}

func newTintHandler(w io.Writer) slog.Handler {
	return tint.NewHandler(w, &tint.Options{
		TimeFormat: time.RFC3339,
		Level:      LevelTrace,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey && len(groups) == 0 {
				level := a.Value.Any().(slog.Level)
				return tint.Attr(
					uint8(LevelColors[level]),
					slog.String(a.Key, FormattedLevels[level]),
				)
			} else if a.Key == slog.TimeKey {
				return tint.Attr(
					255,
					slog.Time("time", a.Value.Time()),
				)
			} else if a.Key == slog.MessageKey {
				return tint.Attr(
					colorWhite,
					slog.Any(a.Key, a.Value.Any()),
				)
			} else {
				return a
				//return tint.Attr(colorWhite, slog.Any(a.Key, a.Value.Any()))
			}
			/*
				return tint.Attr(
					colorMagenta,
					tint.Attr(colorWhite, slog.Any("value", a.Value.Any())),
				)
			*/
		},
	})
}

func NewSlogBase() *slog.Logger {
	hdlr := newTintHandler(os.Stderr)
	return slog.New(hdlr)
}

func NewSlog(sl *slog.Logger) chainedlog.Logger {
	return &chainedSlogLogger{sl: sl}
}

func (l *chainedSlogLogger) Trace() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelDebug-4, false, false)
}

func (l *chainedSlogLogger) Debug() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelDebug, false, false)
}

func (l *chainedSlogLogger) Info() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelInfo, false, false)
}

func (l *chainedSlogLogger) Warn() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelWarn, false, false)
}

func (l *chainedSlogLogger) Error() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelError, false, false)
}

func (l *chainedSlogLogger) Panic() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelError+4, true, false)
}

func (l *chainedSlogLogger) Fatal() chainedlog.Event {
	return newSlogEvent(l.sl, slog.LevelError+8, false, true)
}

func (l *chainedSlogLogger) With() chainedlog.Context {
	return &slogContext{sl: l.sl, attrs: nil}
}

func (l *chainedSlogLogger) WithLevel(level chainedlog.Level) chainedlog.Event {
	return newSlogEvent(l.sl, toSlogLevel(level), false, false)
}

func (l *chainedSlogLogger) SetWriters(ws ...io.Writer) {
	writers := make([]io.Writer, 0, len(ws)+1)
	for _, w := range ws {
		if w != nil {
			writers = append(writers, w)
		}
	}
	writers = append(writers, os.Stderr)

	var out io.Writer
	if len(writers) == 1 {
		out = writers[0]
	} else {
		out = io.MultiWriter(writers...)
	}

	l.sl = slog.New(newTintHandler(out))
}

type slogEvent struct {
	sl      *slog.Logger
	level   slog.Level
	attrs   []slog.Attr
	doPanic bool
	doFatal bool
}

func newSlogEvent(sl *slog.Logger, level slog.Level, doPanic, doFatal bool) *slogEvent {
	return &slogEvent{
		sl:      sl,
		level:   level,
		attrs:   make([]slog.Attr, 0, 8),
		doPanic: doPanic,
		doFatal: doFatal,
	}
}

func (e *slogEvent) Any(key string, value any) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Any(key, value))
	return e
}

func (e *slogEvent) String(key, value string) chainedlog.Event {
	e.attrs = append(e.attrs, slog.String(key, value))
	return e
}

func (e *slogEvent) Stringer(key string, value fmt.Stringer) chainedlog.Event {
	if value != nil {
		e.attrs = append(e.attrs, slog.String(key, value.String()))
	}
	return e
}

func (e *slogEvent) Int(key string, value int) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Int(key, value))
	return e
}

func (e *slogEvent) Int64(key string, value int64) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Int64(key, value))
	return e
}

func (e *slogEvent) Uint64(key string, value uint64) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Uint64(key, value))
	return e
}

func (e *slogEvent) Float64(key string, value float64) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Float64(key, value))
	return e
}

func (e *slogEvent) Bool(key string, value bool) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Bool(key, value))
	return e
}

func (e *slogEvent) Time(key string, value time.Time) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Time(key, value))
	return e
}

func (e *slogEvent) Duration(key string, value time.Duration) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Duration(key, value))
	return e
}

func (e *slogEvent) Err(err error) chainedlog.Event {
	if err != nil {
		e.attrs = append(e.attrs, slog.String("error", err.Error()))
	}
	return e
}

func (e *slogEvent) Strs(key string, values []string) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Any(key, values))
	return e
}

func (e *slogEvent) Ints(key string, values []int) chainedlog.Event {
	e.attrs = append(e.attrs, slog.Any(key, values))
	return e
}

func (e *slogEvent) Dict(key string, dict map[string]any) chainedlog.Event {
	attrs := make([]any, 0, len(dict))
	for k, v := range dict {
		attrs = append(attrs, slog.Any(k, v))
	}
	e.attrs = append(e.attrs, slog.Group(key, attrs...))
	return e
}

func (e *slogEvent) Msg(msg string) {
	e.log(msg)
}

func (e *slogEvent) Msgf(format string, args ...any) {
	e.log(fmt.Sprintf(format, args...))
}

func (e *slogEvent) Send() {
	e.log("")
}

func (e *slogEvent) log(msg string) {
	// slog.Attr를 []any로 변환
	args := make([]any, len(e.attrs))
	for i, attr := range e.attrs {
		args[i] = attr
	}

	e.sl.Log(context.Background(), e.level, msg, args...)

	if e.doPanic {
		panic(msg)
	}
	if e.doFatal {
		os.Exit(1)
	}
}

type slogContext struct {
	sl    *slog.Logger
	attrs []any
}

func (c *slogContext) Any(key string, value any) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Any(key, value))
	return c
}

func (c *slogContext) String(key, value string) chainedlog.Context {
	c.attrs = append(c.attrs, slog.String(key, value))
	return c
}

func (c *slogContext) Int(key string, value int) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Int(key, value))
	return c
}

func (c *slogContext) Int64(key string, value int64) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Int64(key, value))
	return c
}

func (c *slogContext) Uint64(key string, value uint64) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Uint64(key, value))
	return c
}

func (c *slogContext) Float64(key string, value float64) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Float64(key, value))
	return c
}

func (c *slogContext) Bool(key string, value bool) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Bool(key, value))
	return c
}

func (c *slogContext) Time(key string, value time.Time) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Time(key, value))
	return c
}

func (c *slogContext) Duration(key string, value time.Duration) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Duration(key, value))
	return c
}

func (c *slogContext) Stringer(key string, value fmt.Stringer) chainedlog.Context {
	if value != nil {
		c.attrs = append(c.attrs, slog.String(key, value.String()))
	}
	return c
}

func (c *slogContext) Strs(key string, values []string) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Any(key, values))
	return c
}

func (c *slogContext) Ints(key string, values []int) chainedlog.Context {
	c.attrs = append(c.attrs, slog.Any(key, values))
	return c
}

func (c *slogContext) Dict(key string, dict map[string]any) chainedlog.Context {
	attrs := make([]any, 0, len(dict))
	for k, v := range dict {
		attrs = append(attrs, slog.Any(k, v))
	}
	c.attrs = append(c.attrs, slog.Group(key, attrs...))
	return c
}

func (c *slogContext) Err(err error) chainedlog.Context {
	if err != nil {
		c.attrs = append(c.attrs, slog.String("error", err.Error()))
	}
	return c
}

func (c *slogContext) Logger() chainedlog.Logger {
	return &chainedSlogLogger{sl: c.sl.With(c.attrs...)}
}

func toSlogLevel(level chainedlog.Level) slog.Level {
	switch level {
	case chainedlog.TraceLevel:
		return slog.LevelDebug - 4
	case chainedlog.DebugLevel:
		return slog.LevelDebug
	case chainedlog.InfoLevel:
		return slog.LevelInfo
	case chainedlog.WarnLevel:
		return slog.LevelWarn
	case chainedlog.ErrorLevel:
		return slog.LevelError
	case chainedlog.PanicLevel:
		return slog.LevelError + 4
	case chainedlog.FatalLevel:
		return slog.LevelError + 8
	default:
		return slog.LevelInfo
	}
}

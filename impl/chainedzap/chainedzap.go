package chainedzap

import (
	"fmt"
	"io"
	"time"

	"github.com/FDK0901/go-chainedlog"
	"github.com/mattn/go-colorable"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Color int

const (
	Black Color = iota + 30
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White

	Bold     = 1
	DarkGray = 90
)

var zapLevelToColor = map[zapcore.Level]Color{
	zapcore.Level(-2):   Blue,
	zapcore.DebugLevel:  White,
	zapcore.InfoLevel:   Green,
	zapcore.WarnLevel:   Yellow,
	zapcore.ErrorLevel:  Red,
	zapcore.DPanicLevel: Red,
	zapcore.PanicLevel:  Red,
	zapcore.FatalLevel:  Red,
}

// CapitalColorLevelEncoder serializes a Level to an all-caps string and adds color.
// For example, InfoLevel is serialized to "INF" and colored green.
func CapitalShortenedColorLevelEncoder(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	s, ok := zapLevelToColor[l]
	if !ok {
		s = Red
	}
	str := "TRC"
	switch l {
	case zapcore.Level(-2):
		str = "TRC"
	case zapcore.DebugLevel:
		str = "DBG"
	case zapcore.InfoLevel:
		str = "INF"
	case zapcore.WarnLevel:
		str = "WRN"
	case zapcore.ErrorLevel:
		str = "ERR"
	case zapcore.FatalLevel:
		str = "FTL"
	case zapcore.PanicLevel:
		str = "PAN"
	default:
		str = "???"
	}
	enc.AppendString(fmt.Sprintf("\x1b[%dm%s\x1b[0m", s, str))
}

type chainedZapLogger struct {
	zl *zap.Logger
}

func NewZapBase() *zap.Logger {
	aa := zap.NewDevelopmentEncoderConfig()
	aa.EncodeLevel = CapitalShortenedColorLevelEncoder
	cc := zap.New(zapcore.NewCore(
		zapcore.NewConsoleEncoder(aa),
		zapcore.AddSync(colorable.NewColorableStdout()),
		zapcore.Level(-2),
	))
	return cc
}

func NewZap(zl *zap.Logger) chainedlog.Logger {
	return &chainedZapLogger{zl: zl}
}

func (l *chainedZapLogger) Trace() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.DebugLevel-1, false, false)
} // zap에는 Trace가 없음
func (l *chainedZapLogger) Debug() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.DebugLevel, false, false)
}
func (l *chainedZapLogger) Info() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.InfoLevel, false, false)
}
func (l *chainedZapLogger) Warn() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.WarnLevel, false, false)
}
func (l *chainedZapLogger) Error() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.ErrorLevel, false, false)
}
func (l *chainedZapLogger) Panic() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.PanicLevel, true, false)
}
func (l *chainedZapLogger) Fatal() chainedlog.Event {
	return newZapEvent(l.zl, zapcore.FatalLevel, false, true)
}

func (l *chainedZapLogger) With() chainedlog.Context {
	return &zapContext{zl: l.zl, fields: nil}
}

func (l *chainedZapLogger) WithLevel(level chainedlog.Level) chainedlog.Event {
	return newZapEvent(l.zl, toZapLevel(level), false, false)
}

func (l *chainedZapLogger) SetWriters(ws ...io.Writer) {
	cfg := zap.NewDevelopmentEncoderConfig()
	cfg.EncodeLevel = CapitalShortenedColorLevelEncoder

	consoleSyncer := zapcore.AddSync(colorable.NewColorableStdout())
	syncers := make([]zapcore.WriteSyncer, 0, len(ws)+1)
	for _, w := range ws {
		if w != nil {
			syncers = append(syncers, zapcore.AddSync(w))
		}
	}
	syncers = append(syncers, consoleSyncer)

	var out zapcore.WriteSyncer
	if len(syncers) == 1 {
		out = syncers[0]
	} else {
		out = zapcore.NewMultiWriteSyncer(syncers...)
	}

	l.zl = zap.New(zapcore.NewCore(
		zapcore.NewConsoleEncoder(cfg),
		out,
		zapcore.Level(-2),
	))
}

type zapEvent struct {
	zl      *zap.Logger
	level   zapcore.Level
	fields  []zap.Field
	doPanic bool
	doFatal bool
}

func newZapEvent(zl *zap.Logger, level zapcore.Level, doPanic, doFatal bool) *zapEvent {
	return &zapEvent{
		zl:      zl,
		level:   level,
		fields:  make([]zap.Field, 0, 8),
		doPanic: doPanic,
		doFatal: doFatal,
	}
}

func (e *zapEvent) Any(key string, value any) chainedlog.Event {
	e.fields = append(e.fields, zap.Any(key, value))
	return e
}

func (e *zapEvent) String(key, value string) chainedlog.Event {
	e.fields = append(e.fields, zap.String(key, value))
	return e
}

func (e *zapEvent) Stringer(key string, value fmt.Stringer) chainedlog.Event {
	e.fields = append(e.fields, zap.Stringer(key, value))
	return e
}

func (e *zapEvent) Int(key string, value int) chainedlog.Event {
	e.fields = append(e.fields, zap.Int(key, value))
	return e
}

func (e *zapEvent) Int64(key string, value int64) chainedlog.Event {
	e.fields = append(e.fields, zap.Int64(key, value))
	return e
}

func (e *zapEvent) Uint64(key string, value uint64) chainedlog.Event {
	e.fields = append(e.fields, zap.Uint64(key, value))
	return e
}

func (e *zapEvent) Float64(key string, value float64) chainedlog.Event {
	e.fields = append(e.fields, zap.Float64(key, value))
	return e
}

func (e *zapEvent) Bool(key string, value bool) chainedlog.Event {
	e.fields = append(e.fields, zap.Bool(key, value))
	return e
}

func (e *zapEvent) Time(key string, value time.Time) chainedlog.Event {
	e.fields = append(e.fields, zap.Time(key, value))
	return e
}

func (e *zapEvent) Duration(key string, value time.Duration) chainedlog.Event {
	e.fields = append(e.fields, zap.Duration(key, value))
	return e
}

func (e *zapEvent) Err(err error) chainedlog.Event {
	if err != nil {
		e.fields = append(e.fields, zap.Error(err))
	}
	return e
}

func (e *zapEvent) Strs(key string, values []string) chainedlog.Event {
	e.fields = append(e.fields, zap.Strings(key, values))
	return e
}

func (e *zapEvent) Ints(key string, values []int) chainedlog.Event {
	e.fields = append(e.fields, zap.Ints(key, values))
	return e
}

func (e *zapEvent) Dict(key string, dict map[string]any) chainedlog.Event {
	fields := make([]zap.Field, 0, len(dict))
	for k, v := range dict {
		fields = append(fields, zap.Any(k, v))
	}
	e.fields = append(e.fields, zap.Namespace(key))
	e.fields = append(e.fields, fields...)
	return e
}

func (e *zapEvent) Msg(msg string) {
	e.log(msg)
}

func (e *zapEvent) Msgf(format string, args ...any) {
	e.log(fmt.Sprintf(format, args...))
}

func (e *zapEvent) Send() {
	e.log("")
}

func (e *zapEvent) log(msg string) {
	if ce := e.zl.Check(e.level, msg); ce != nil {
		ce.Write(e.fields...)
	} else {
		// Check가 nil을 반환해도 레벨이 활성화되어 있으면 로그
		e.zl.Log(e.level, msg, e.fields...)
	}

	if e.doPanic {
		panic(msg)
	}
	if e.doFatal {
		// zap.Fatal은 자동으로 os.Exit을 호출하므로 여기서는 별도 처리 불필요
		// 하지만 위에서 Log를 사용했으므로 명시적으로 처리
	}
}

type zapContext struct {
	zl     *zap.Logger
	fields []zap.Field
}

func (c *zapContext) Any(key string, value any) chainedlog.Context {
	c.fields = append(c.fields, zap.Any(key, value))
	return c
}

func (c *zapContext) String(key, value string) chainedlog.Context {
	c.fields = append(c.fields, zap.String(key, value))
	return c
}

func (c *zapContext) Int(key string, value int) chainedlog.Context {
	c.fields = append(c.fields, zap.Int(key, value))
	return c
}

func (c *zapContext) Int64(key string, value int64) chainedlog.Context {
	c.fields = append(c.fields, zap.Int64(key, value))
	return c
}

func (c *zapContext) Uint64(key string, value uint64) chainedlog.Context {
	c.fields = append(c.fields, zap.Uint64(key, value))
	return c
}

func (c *zapContext) Float64(key string, value float64) chainedlog.Context {
	c.fields = append(c.fields, zap.Float64(key, value))
	return c
}

func (c *zapContext) Bool(key string, value bool) chainedlog.Context {
	c.fields = append(c.fields, zap.Bool(key, value))
	return c
}

func (c *zapContext) Time(key string, value time.Time) chainedlog.Context {
	c.fields = append(c.fields, zap.Time(key, value))
	return c
}

func (c *zapContext) Duration(key string, value time.Duration) chainedlog.Context {
	c.fields = append(c.fields, zap.Duration(key, value))
	return c
}

func (c *zapContext) Stringer(key string, value fmt.Stringer) chainedlog.Context {
	c.fields = append(c.fields, zap.Stringer(key, value))
	return c
}

func (c *zapContext) Strs(key string, values []string) chainedlog.Context {
	c.fields = append(c.fields, zap.Strings(key, values))
	return c
}

func (c *zapContext) Ints(key string, values []int) chainedlog.Context {
	c.fields = append(c.fields, zap.Ints(key, values))
	return c
}

func (c *zapContext) Dict(key string, dict map[string]any) chainedlog.Context {
	fields := make([]zap.Field, 0, len(dict))
	for k, v := range dict {
		fields = append(fields, zap.Any(k, v))
	}
	c.fields = append(c.fields, zap.Namespace(key))
	c.fields = append(c.fields, fields...)
	return c
}

func (c *zapContext) Err(err error) chainedlog.Context {
	if err != nil {
		c.fields = append(c.fields, zap.Error(err))
	}
	return c
}

func (c *zapContext) Logger() chainedlog.Logger {
	return &chainedZapLogger{zl: c.zl.With(c.fields...)}
}

// --- 헬퍼 ---

func toZapLevel(level chainedlog.Level) zapcore.Level {
	switch level {
	case chainedlog.TraceLevel:
		return zapcore.DebugLevel - 1
	case chainedlog.DebugLevel:
		return zapcore.DebugLevel
	case chainedlog.InfoLevel:
		return zapcore.InfoLevel
	case chainedlog.WarnLevel:
		return zapcore.WarnLevel
	case chainedlog.ErrorLevel:
		return zapcore.ErrorLevel
	case chainedlog.PanicLevel:
		return zapcore.PanicLevel
	case chainedlog.FatalLevel:
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

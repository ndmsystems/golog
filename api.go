// Package log — структурированный логгер поверх zap.
//
// Запись лога состоит из постоянного сообщения и набора именованных полей:
//
//	log.Error(ctx, "AddDevice error router already exists",
//		"router", cid, "owner", email, "network", networkUID)
//
// В сообщение не подставляют значения переменных — их передают парами
// "ключ, значение" после сообщения. Тогда одинаковые события имеют одинаковый
// msg, по нему их можно считать и искать, а значения доступны как отдельные
// поля JSON.
package log

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// timeFormat — формат отметки времени в записи лога: RFC3339 с долями секунды.
// Время пишется в UTC, чтобы приёмник логов мог восстановить момент события
// без знания таймзоны источника.
const timeFormat = time.RFC3339Nano

// Logger пишет записи лога с заранее привязанным набором полей.
//
// Привязанные поля не отдаются zap сразу: они копятся в bound и сливаются с
// полями вызова в момент записи. Так свободные поля из With()/Ctx() и из самого
// вызова попадают в один вложенный объект ctxKey, а не в два одноимённых ключа.
type Logger struct {
	level Level
	zap   *zap.SugaredLogger
	bound []interface{} // пары "ключ, значение", уже нормализованные named()
}

// Level — уровень логирования.
type Level zapcore.Level

// Init настраивает логгер по умолчанию. При debug = true уровень опускается до
// debug, иначе пишутся записи от info и выше.
func Init(debug bool) {
	lvl := ParseLevel("info")
	if debug {
		lvl = ParseLevel("debug")
	}

	config := &zap.Config{
		Level:             zap.NewAtomicLevelAt(zapcore.Level(lvl)),
		Development:       debug,
		DisableCaller:     false,
		DisableStacktrace: true,
		Sampling: &zap.SamplingConfig{
			Initial:    100,
			Thereafter: 100,
		},
		Encoding:         "json",
		EncoderConfig:    encoderConfig(),
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stdout"},
	}

	lg, err := config.Build(zap.AddCallerSkip(1))
	if err != nil {
		fmt.Println("Logger init error: ", err)
		return
	}

	l = &Logger{level: lvl, zap: lg.Sugar()}
}

// encoderConfig — боевые настройки JSON-энкодера. Вынесены отдельно, чтобы
// тесты собирали такой же энкодер поверх буфера в памяти.
func encoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     stampTimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   callerEncoder,
	}
}

// ParseLevel переводит имя уровня в Level. Неизвестное имя даёт debug.
func ParseLevel(lvl string) Level {
	switch lvl {
	case "info":
		return Level(zap.InfoLevel)
	case "warning":
		return Level(zap.WarnLevel)
	case "error":
		return Level(zap.ErrorLevel)
	case "panic":
		return Level(zap.PanicLevel)
	case "fatal":
		return Level(zap.FatalLevel)
	default:
		return Level(zap.DebugLevel)
	}
}

// Debug пишет запись уровня DEBUG: сообщение msg и поля kv парами "ключ, значение".
func Debug(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Debugw(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Info пишет запись уровня INFO: сообщение msg и поля kv парами "ключ, значение".
func Info(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Infow(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Warning пишет запись уровня WARN: сообщение msg и поля kv парами "ключ, значение".
func Warning(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Warnw(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Error пишет запись уровня ERROR: сообщение msg и поля kv парами "ключ, значение".
func Error(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Errorw(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Panic пишет запись уровня PANIC и вызывает panic().
func Panic(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Panicw(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Fatal пишет запись уровня FATAL и завершает процесс вызовом os.Exit(1).
func Fatal(ctx context.Context, msg string, kv ...interface{}) {
	l.sugar().Fatalw(msg, l.logArgs(fieldsWithCtx(ctx, kv))...)
}

// Debug пишет запись уровня DEBUG в поля этого логгера.
func (lg *Logger) Debug(msg string, kv ...interface{}) { lg.sugar().Debugw(msg, lg.logArgs(kv)...) }

// Info пишет запись уровня INFO в поля этого логгера.
func (lg *Logger) Info(msg string, kv ...interface{}) { lg.sugar().Infow(msg, lg.logArgs(kv)...) }

// Warning пишет запись уровня WARN в поля этого логгера.
func (lg *Logger) Warning(msg string, kv ...interface{}) { lg.sugar().Warnw(msg, lg.logArgs(kv)...) }

// Error пишет запись уровня ERROR в поля этого логгера.
func (lg *Logger) Error(msg string, kv ...interface{}) { lg.sugar().Errorw(msg, lg.logArgs(kv)...) }

// Panic пишет запись уровня PANIC в поля этого логгера и вызывает panic().
func (lg *Logger) Panic(msg string, kv ...interface{}) { lg.sugar().Panicw(msg, lg.logArgs(kv)...) }

// Fatal пишет запись уровня FATAL в поля этого логгера и завершает процесс.
func (lg *Logger) Fatal(msg string, kv ...interface{}) { lg.sugar().Fatalw(msg, lg.logArgs(kv)...) }

// logArgs готовит аргументы записи: связанные With()/Ctx() поля сливаются с
// полями вызова, нормализуются и раскладываются на корневые поля и вложенный
// объект ctxKey. Слияние до раскладки гарантирует единственный ctx в записи.
func (lg *Logger) logArgs(kv []interface{}) []interface{} {
	if lg != nil && len(lg.bound) > 0 {
		merged := make([]interface{}, 0, len(lg.bound)+len(kv))
		merged = append(merged, lg.bound...)
		merged = append(merged, kv...)
		kv = merged
	}
	return splitArgs(fields(kv))
}

// callerEncoder пишет место вызова как "path/file.go:line.FuncName()".
func callerEncoder(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	arr := strings.Split(caller.Function, ".")
	funName := arr[len(arr)-1]
	enc.AppendString(caller.TrimmedPath() + "." + funName + "()")
}

// stampTimeEncoder пишет время в формате timeFormat, приведя его к UTC.
func stampTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	t = t.UTC()

	type appendTimeEncoder interface {
		AppendTimeLayout(time.Time, string)
	}

	if enc, ok := enc.(appendTimeEncoder); ok {
		enc.AppendTimeLayout(t, timeFormat)
		return
	}

	enc.AppendString(t.Format(timeFormat))
}

// ContextExtractor достаёт из контекста поля, которые нужно добавить в лог.
// Возвращает плоский список пар "ключ, значение". Если в контексте нечего
// логировать, возвращает nil.
type ContextExtractor func(ctx context.Context) []interface{}

// ContextField связывает ключ в context.Context с именем поля в логе.
type ContextField struct {
	Key   interface{} // ключ, по которому значение лежит в context.Context
	Field string      // имя поля в записи лога
	Index bool        // если true, значение дополнительно попадёт в индекс (поле "uid")
}

// UID помечает значение как идентификатор, который должен попасть в индекс лога:
//
//	log.Info(ctx, "device linked", "device_id", log.UID(id))
//
// Значение остаётся в логе под своим ключом ("device_id"), а его копия
// дополнительно складывается в поле indexKey ("ids") — единственное, по которому
// строится индекс.
type UID string

// SetContextExtractors задаёт полный набор функций, извлекающих поля из контекста,
// заменяя ранее зарегистрированные. Вызывать до начала логирования, рядом с Init.
func SetContextExtractors(fns ...ContextExtractor) {
	extractorsMu.Lock()
	defer extractorsMu.Unlock()

	extractors = make([]ContextExtractor, 0, len(fns))
	for _, fn := range fns {
		if fn != nil {
			extractors = append(extractors, fn)
		}
	}
}

// AddContextExtractor добавляет ещё одну функцию извлечения полей из контекста
// к уже зарегистрированным.
func AddContextExtractor(fn ContextExtractor) {
	if fn == nil {
		return
	}

	extractorsMu.Lock()
	defer extractorsMu.Unlock()

	extractors = append(extractors, fn)
}

// ContextFields возвращает extractor, который берёт значения из контекста по
// указанным ключам и кладёт их в лог под заданными именами. Отсутствующие ключи
// пропускаются.
//
//	log.SetContextExtractors(log.ContextFields(
//		log.ContextField{Key: ctxKeyRequestID, Field: "request_id"},
//		log.ContextField{Key: ctxKeyUserID, Field: "user_id", Index: true},
//	))
func ContextFields(fields ...ContextField) ContextExtractor {
	fs := append([]ContextField(nil), fields...)

	return func(ctx context.Context) []interface{} {
		kv := make([]interface{}, 0, len(fs)*2)
		for _, f := range fs {
			v := ctx.Value(f.Key)
			if v == nil {
				continue
			}
			if f.Index {
				kv = append(kv, f.Field, UID(fmt.Sprint(v)))
			} else {
				kv = append(kv, f.Field, v)
			}
		}
		return kv
	}
}

// SetUIDAutoDetect включает автоматическое распознавание UUID в значениях полей:
// любое строковое значение вида xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx попадёт в
// индекс без явной обёртки UID. По умолчанию выключено. Вызывать до начала
// логирования, рядом с Init.
func SetUIDAutoDetect(on bool) {
	var v int32
	if on {
		v = 1
	}
	atomic.StoreInt32(&autoUID, v)
}

// L возвращает логгер по умолчанию.
func L() *Logger { return l }

// Ctx возвращает логгер с полями, извлечёнными из контекста. Удобно, когда из
// одного контекста пишется несколько записей: поля вычисляются один раз.
//
//	lg := log.Ctx(ctx)
//	lg.Info("sync start", "cid", cid)
//	lg.Error("sync failed", "cid", cid, "err", err)
func Ctx(ctx context.Context) *Logger { return l.Ctx(ctx) }

// With возвращает логгер по умолчанию с дополнительными полями "ключ, значение".
func With(kv ...interface{}) *Logger { return l.With(kv...) }

// Ctx возвращает копию логгера с полями из контекста.
func (lg *Logger) Ctx(ctx context.Context) *Logger { return lg.With(FieldsFromContext(ctx)...) }

// With возвращает копию логгера с дополнительными полями "ключ, значение".
// Значения, помеченные UID, дополнительно попадают в индексное поле "ids".
// Поля не отдаются zap сразу, а копятся в логгере и в момент записи сливаются
// с полями вызова — см. logArgs.
func (lg *Logger) With(kv ...interface{}) *Logger {
	if len(kv) == 0 {
		return lg
	}
	bound := make([]interface{}, 0, len(lg.bound)+len(kv))
	bound = append(bound, lg.bound...)
	bound = append(bound, named(kv)...)
	return &Logger{level: lg.level, zap: lg.zap, bound: bound}
}

// FieldsFromContext прогоняет контекст через все зарегистрированные экстракторы
// и возвращает собранные пары "ключ, значение".
func FieldsFromContext(ctx context.Context) []interface{} {
	if ctx == nil {
		return nil
	}

	extractorsMu.RLock()
	fns := extractors
	extractorsMu.RUnlock()

	if len(fns) == 0 {
		return nil
	}

	var kv []interface{}
	for _, fn := range fns {
		if f := fn(ctx); len(f) > 0 {
			kv = append(kv, f...)
		}
	}
	return kv
}

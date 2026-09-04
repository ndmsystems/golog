package log

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// newBufLogger собирает логгер с боевым JSON-энкодером (encoderConfig) поверх
// буфера в памяти, чтобы проверять итоговые строки лога.
func newBufLogger(buf *bytes.Buffer) *Logger {
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig()),
		zapcore.AddSync(buf),
		zapcore.DebugLevel,
	)
	return &Logger{zap: zap.New(core).Sugar()}
}

// decodeLine разбирает единственную записанную строку лога.
func decodeLine(t *testing.T, buf *bytes.Buffer) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("bad JSON %q: %v", buf.String(), err)
	}
	return m
}

func TestJSONFreeFieldsGoToCtx(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).Info("device set failed", "router", "r1", "owner", "a@b.c")

	m := decodeLine(t, &buf)
	for _, key := range []string{"router", "owner"} {
		if _, ok := m[key]; ok {
			t.Fatalf("field %q at root, want inside ctx: %s", key, buf.String())
		}
	}
	ctx, ok := m["ctx"].(map[string]interface{})
	if !ok {
		t.Fatalf("no ctx object: %s", buf.String())
	}
	if ctx["router"] != "r1" || ctx["owner"] != "a@b.c" {
		t.Fatalf("ctx = %v, want router/owner inside", ctx)
	}
}

func TestJSONSingleCtxKeyWithBoundFields(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).
		With("bound1", "b1").
		With("bound2", "b2").
		Info("msg", "call", "c1")

	if n := bytes.Count(buf.Bytes(), []byte(`"ctx":`)); n != 1 {
		t.Fatalf("key ctx occurs %d times, want 1: %s", n, buf.String())
	}
	ctx, _ := decodeLine(t, &buf)["ctx"].(map[string]interface{})
	if ctx["bound1"] != "b1" || ctx["bound2"] != "b2" || ctx["call"] != "c1" {
		t.Fatalf("ctx = %v, want bound and call fields merged", ctx)
	}
}

func TestJSONErrStaysAtRoot(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).Error("device set failed", errors.New("http_500"), "router", "r1")

	m := decodeLine(t, &buf)
	if m["err"] != "http_500" {
		t.Fatalf("err = %v at root, want \"http_500\": %s", m["err"], buf.String())
	}
	ctx, _ := m["ctx"].(map[string]interface{})
	if _, ok := ctx["err"]; ok {
		t.Fatalf("err duplicated inside ctx: %s", buf.String())
	}
	if ctx["router"] != "r1" {
		t.Fatalf("ctx = %v, want router inside", ctx)
	}
}

func TestJSONNoEmptyCtx(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).Info("plain message")

	if _, ok := decodeLine(t, &buf)["ctx"]; ok {
		t.Fatalf("empty ctx emitted: %s", buf.String())
	}
}

func TestJSONRootKeysStayAtRoot(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).Info("m",
		"source", "s1", "host", "h1", "app", "a1", "version", "v1",
		"build", "b1", "platform", "p1", "os", "o1", "region", "r1",
	)

	m := decodeLine(t, &buf)
	for key, want := range map[string]string{
		"source": "s1", "host": "h1", "app": "a1", "version": "v1",
		"build": "b1", "platform": "p1", "os": "o1", "region": "r1",
	} {
		if m[key] != want {
			t.Fatalf("root[%q] = %v, want %q: %s", key, m[key], want, buf.String())
		}
	}
	if _, ok := m["ctx"]; ok {
		t.Fatalf("ctx emitted for root-only fields: %s", buf.String())
	}
}

func TestJSONIdsInsideCtx(t *testing.T) {
	const uuid = "1e4f3d80-cb8a-41dc-9c78-b468f704d144"

	var buf bytes.Buffer
	newBufLogger(&buf).With("network", UID(uuid)).Info("m")

	ctx, _ := decodeLine(t, &buf)["ctx"].(map[string]interface{})
	if ctx["network"] != uuid {
		t.Fatalf("ctx.network = %v, want %q", ctx["network"], uuid)
	}
	ids, _ := ctx["ids"].([]interface{})
	if len(ids) != 1 || ids[0] != uuid {
		t.Fatalf("ctx.ids = %v, want [%q]: %s", ctx["ids"], uuid, buf.String())
	}
}

func TestJSONTimestampRFC3339NanoUTC(t *testing.T) {
	var buf bytes.Buffer
	newBufLogger(&buf).Info("m")

	ts, _ := decodeLine(t, &buf)["ts"].(string)
	if _, err := time.Parse(time.RFC3339Nano, ts); err != nil {
		t.Fatalf("ts %q is not RFC3339Nano: %v", ts, err)
	}
	if !strings.HasSuffix(ts, "Z") {
		t.Fatalf("ts %q is not in UTC", ts)
	}
}

func TestJSONPackageFuncMergesContextFields(t *testing.T) {
	old := l
	defer func() { l = old }()

	var buf bytes.Buffer
	l = newBufLogger(&buf)

	type ctxKeyT string
	const userKey ctxKeyT = "user"
	SetContextExtractors(ContextFields(ContextField{Key: userKey, Field: "user"}))
	defer SetContextExtractors()

	ctx := context.WithValue(context.Background(), userKey, "a@b.c")
	Info(ctx, "m", "cid", "c1")

	if n := bytes.Count(buf.Bytes(), []byte(`"ctx":`)); n != 1 {
		t.Fatalf("key ctx occurs %d times, want 1: %s", n, buf.String())
	}
	fields, _ := decodeLine(t, &buf)["ctx"].(map[string]interface{})
	if fields["user"] != "a@b.c" || fields["cid"] != "c1" {
		t.Fatalf("ctx = %v, want context and call fields merged", fields)
	}
}

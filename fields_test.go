package log

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"go.uber.org/zap"
)

func TestNamedKeepsPairs(t *testing.T) {
	in := []interface{}{"router", "router.EA.1", "owner", "a@b.c"}
	got := named(in)
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("named(%v) = %v, want unchanged", in, got)
	}
}

func TestNamedNamesBareValues(t *testing.T) {
	err := errors.New("boom")
	got := named([]interface{}{err, "cid", "router.EA.1", 42})
	want := []interface{}{"err", err, "cid", "router.EA.1", "arg3", 42}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("named() = %v, want %v", got, want)
	}
}

func TestNamedFillsMissingValue(t *testing.T) {
	got := named([]interface{}{"cid", "router.EA.1", "network"})
	want := []interface{}{"cid", "router.EA.1", "arg2", "network"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("named() = %v, want %v", got, want)
	}
}

func TestFieldsCollectUID(t *testing.T) {
	got := fields([]interface{}{"network", UID("1e4f3d80-cb8a-41dc-9c78-b468f704d144")})
	want := []interface{}{
		"network", "1e4f3d80-cb8a-41dc-9c78-b468f704d144",
		indexKey, []string{"1e4f3d80-cb8a-41dc-9c78-b468f704d144"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fields() = %v, want %v", got, want)
	}
}

func TestSplitArgsNestsFreeFields(t *testing.T) {
	got := splitArgs([]interface{}{"host", "h1", "router", "r1", "owner", "a@b.c"})
	want := []interface{}{
		"host", "h1",
		zap.Object(ctxKey, ctxObject{"router", "r1", "owner", "a@b.c"}),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitArgs() = %v, want %v", got, want)
	}
}

func TestSplitArgsKeepsRootKeysAtRoot(t *testing.T) {
	err := errors.New("boom")
	got := splitArgs([]interface{}{
		"err", err, "source", "s1", "host", "h1", "app", "a1",
		"version", "v1", "build", "b1", "platform", "p1", "os", "o1", "region", "r1",
	})
	want := []interface{}{
		"err", err, "source", "s1", "host", "h1", "app", "a1",
		"version", "v1", "build", "b1", "platform", "p1", "os", "o1", "region", "r1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitArgs() = %v, want %v", got, want)
	}
}

func TestSplitArgsOmitsEmptyCtx(t *testing.T) {
	got := splitArgs([]interface{}{"err", errors.New("boom")})
	if len(got) != 2 {
		t.Fatalf("splitArgs() = %v, want root pair only, no ctx object", got)
	}
}

func TestSplitArgsDedupesCtxKeys(t *testing.T) {
	got := splitArgs([]interface{}{"cid", "old", "cid", "new"})
	want := []interface{}{zap.Object(ctxKey, ctxObject{"cid", "new"})}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitArgs() = %v, want %v", got, want)
	}
}

func TestFieldsWithCtxPrependsContextFields(t *testing.T) {
	type ctxKey string
	const userKey ctxKey = "user"

	SetContextExtractors(ContextFields(ContextField{Key: userKey, Field: "user"}))
	defer SetContextExtractors()

	ctx := context.WithValue(context.Background(), userKey, "a@b.c")
	got := fieldsWithCtx(ctx, []interface{}{"cid", "router.EA.1"})
	want := []interface{}{"user", "a@b.c", "cid", "router.EA.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fieldsWithCtx() = %v, want %v", got, want)
	}
}

package log

import (
	"context"
	"errors"
	"reflect"
	"testing"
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

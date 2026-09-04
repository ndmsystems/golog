package log

import (
	"context"
	"sync"
)

var (
	extractorsMu sync.RWMutex
	extractors   []ContextExtractor
)

// fieldsWithCtx приписывает поля, извлечённые из контекста, перед полями
// вызова. Нормализация и раскладка по корню и ctx происходят позже, в logArgs.
func fieldsWithCtx(ctx context.Context, kv []interface{}) []interface{} {
	f := FieldsFromContext(ctx)
	if len(f) == 0 {
		return kv
	}
	return append(f, kv...)
}

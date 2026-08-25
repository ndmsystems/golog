package log

import (
	"context"
	"sync"
)

var (
	extractorsMu sync.RWMutex
	extractors   []ContextExtractor
)

// fieldsWithCtx склеивает поля, извлечённые из контекста, с полями вызова и
// приводит результат к парам "ключ, значение".
func fieldsWithCtx(ctx context.Context, kv []interface{}) []interface{} {
	f := FieldsFromContext(ctx)
	if len(f) == 0 {
		return fields(kv)
	}
	return fields(append(f, kv...))
}

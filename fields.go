package log

import (
	"strconv"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// errKey — имя поля, под которым пишется значение-ошибка, переданное без ключа.
const errKey = "err"

// ctxKey — имя вложенного объекта, в который собираются свободные поля записи.
const ctxKey = "ctx"

// rootKeys — прикладные ключи, которым разрешено оставаться в корне записи.
// Все остальные поля приёмник логов ожидает внутри объекта ctxKey.
var rootKeys = map[string]struct{}{
	errKey:     {},
	"source":   {},
	"host":     {},
	"app":      {},
	"version":  {},
	"build":    {},
	"platform": {},
	"os":       {},
	"region":   {},
}

// fields приводит аргументы вызова к парам "ключ, значение" и добавляет поле
// индекса. Пары, у которых ключ не строка, получают сгенерированное имя: так
// значение остаётся отдельным полем записи и не склеивается с сообщением.
func fields(kv []interface{}) []interface{} {
	return withIndex(named(kv))
}

// named проверяет, что на чётных позициях стоят строковые ключи, и подставляет
// имя там, где ключа нет. Корректный вход возвращается без копирования.
func named(kv []interface{}) []interface{} {
	if isNamed(kv) {
		return kv
	}

	out := make([]interface{}, 0, len(kv)+2)
	for i := 0; i < len(kv); i++ {
		if key, ok := kv[i].(string); ok && i+1 < len(kv) {
			out = append(out, key, kv[i+1])
			i++
			continue
		}
		out = append(out, generatedKey(kv[i], len(out)/2+1), kv[i])
	}
	return out
}

// isNamed сообщает, что аргументы уже разложены на пары "строковый ключ, значение".
func isNamed(kv []interface{}) bool {
	if len(kv)%2 != 0 {
		return false
	}
	for i := 0; i < len(kv); i += 2 {
		if _, ok := kv[i].(string); !ok {
			return false
		}
	}
	return true
}

// generatedKey придумывает имя полю для значения, переданного без ключа.
func generatedKey(v interface{}, n int) string {
	if _, ok := v.(error); ok {
		return errKey
	}
	return "arg" + strconv.Itoa(n)
}

// withIndex разворачивает значения-UID обратно в строки и собирает все
// идентификаторы (явные UID и, если включено, автоопределённые UUID) в
// дополнительное поле indexKey. Исходный срез не меняется.
func withIndex(kv []interface{}) []interface{} {
	if len(kv) == 0 {
		return kv
	}

	out := make([]interface{}, len(kv), len(kv)+2)
	copy(out, kv)

	var uids []string
	for i := 1; i < len(out); i += 2 { // значения стоят на нечётных позициях пар
		switch v := out[i].(type) {
		case UID:
			s := string(v)
			out[i] = s // разворачиваем, чтобы поле писалось обычной строкой
			uids = appendUnique(uids, s)
		case string:
			if autoUIDEnabled() && uuidRe.MatchString(v) {
				uids = appendUnique(uids, v)
			}
		}
	}

	if len(uids) == 0 {
		return out
	}
	return append(out, indexKey, uids)
}

// splitArgs раскладывает нормализованные пары "ключ, значение" по формату
// приёмника: ключи из rootKeys остаются в корне записи, все остальные поля
// собираются в единственный вложенный объект ctxKey. Повторный свободный ключ
// перезаписывает значение, а не дублирует его внутри объекта. Если свободных
// полей нет, объект ctxKey не пишется вовсе.
func splitArgs(kv []interface{}) []interface{} {
	out := make([]interface{}, 0, len(kv)+1)
	var free ctxObject
	var seen map[string]int

	for i := 0; i+1 < len(kv); i += 2 {
		key, _ := kv[i].(string)
		if _, ok := rootKeys[key]; ok {
			out = append(out, key, kv[i+1])
			continue
		}
		if j, ok := seen[key]; ok {
			free[j+1] = kv[i+1]
			continue
		}
		if seen == nil {
			seen = make(map[string]int, len(kv)/2)
		}
		seen[key] = len(free)
		free = append(free, key, kv[i+1])
	}

	if len(free) > 0 {
		out = append(out, zap.Object(ctxKey, free))
	}
	return out
}

// ctxObject кодирует пары "ключ, значение" вложенным JSON-объектом, сохраняя
// порядок полей и обычное для zap представление значений (ошибка — строкой
// из Error(), а не пустым объектом, как у encoding/json).
type ctxObject []interface{}

func (o ctxObject) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	for i := 0; i+1 < len(o); i += 2 {
		key, _ := o[i].(string)
		zap.Any(key, o[i+1]).AddTo(enc)
	}
	return nil
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

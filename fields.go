package log

import (
	"strconv"
)

// errKey — имя поля, под которым пишется значение-ошибка, переданное без ключа.
const errKey = "err"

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

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

package log

import (
	"regexp"
	"sync/atomic"
)

// indexKey — имя поля, в которое собираются все значения для индекса.
const indexKey = "uid"

var uuidRe = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

var autoUID int32 // 0/1, читается атомарно на горячем пути

func autoUIDEnabled() bool { return atomic.LoadInt32(&autoUID) == 1 }

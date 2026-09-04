package log

import "go.uber.org/zap"

// l — логгер по умолчанию, за которым стоят пакетные функции.
var l = &Logger{}

// nop используется, пока Init не вызван, чтобы логирование не паниковало на nil.
var nop = zap.NewNop().Sugar()

// sugar возвращает zap-логгер, подставляя no-op, если логгер не инициализирован.
func (lg *Logger) sugar() *zap.SugaredLogger {
	if lg == nil || lg.zap == nil {
		return nop
	}
	return lg.zap
}

package logger

import (
	"io"
	"log"
	"log/slog"
)

const (
	local = "local"
	prod  = "prod"
	dev   = "dev"
)

// логер который будет использоваться для определённого объекта, при изменении основного логера
// log/slog с помощью slog.SetDefault(...), текущий меняться не будет и будет иметь тип log.Logger.
func UseLoggerOnly_logLogger(w io.Writer, lvl slog.Level) *log.Logger {

	handler := slog.NewJSONHandler(w, nil)

	log := slog.NewLogLogger(handler, lvl)

	return log

}

// настройки логера будут применены для всех других логеров, созданых от стандартного
func UseGeneralLogger(w io.Writer, lvl slog.Level) *slog.Logger {

	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: lvl,
	})

	log := slog.New(handler)

	return log
}

// при добавлении элементов мы можем использовать эту функцию для логировании ошибки
func Error(err error) slog.Attr {
	return slog.Attr{
		Key:   "error:",
		Value: slog.StringValue(err.Error()),
	}
}

/* При добавлении атрибутов к выводу логера, можно исопльзовать
slog.Attrs{
	slog.String(key, value)
	slog.Group(
		"name group"
		slog.Int(key, value)
		slog.String(key, value)
	)
}
	К примеру так.

	Также можно использовать его при создании логера, при логировании данная группа "program_info" будет вкладываться
	logger := slog.New(handler).WithGroup("program_info")

*/

// PrettyLogger этот логер будет использовать различные цвета в соответвии с уровнем вывода лога

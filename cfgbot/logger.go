package cfgbot

// Logger Интерфейс журналирования событий жизненного цикла бота.
// Интерфейсу удовлетворяет kitTypes.Logger из github.com/webnice/kit/v5.
type Logger interface {
	// Infof Запись информационного сообщения по шаблону.
	Infof(pattern string, args ...any)

	// Noticef Запись штатного сообщения, требующего внимания, по шаблону.
	Noticef(pattern string, args ...any)

	// Warningf Запись предупреждения по шаблону.
	Warningf(pattern string, args ...any)

	// Errorf Запись не критической ошибки по шаблону.
	Errorf(pattern string, args ...any)

	// Criticalf Запись критической ошибки по шаблону.
	Criticalf(pattern string, args ...any)
}

// Пустой журнал событий по умолчанию.
type nopLogger struct{}

func (nopLogger) Infof(string, ...any)     {}
func (nopLogger) Noticef(string, ...any)   {}
func (nopLogger) Warningf(string, ...any)  {}
func (nopLogger) Errorf(string, ...any)    {}
func (nopLogger) Criticalf(string, ...any) {}

// Адаптер журнала жизненного цикла к интерфейсу bot.Logger.
//
//goland:noinspection GoUnusedType
type botLogger struct {
	log Logger
}

// Printf Реализация интерфейса bot.Logger.
func (l botLogger) Printf(format string, args ...any) { l.log.Warningf(format, args...) }

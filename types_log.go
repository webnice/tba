package tgbotapi

// BotLogger Интерфейс методов журнала регистрации.
type BotLogger interface {
	Println(v ...any)
	Printf(format string, v ...any)
}

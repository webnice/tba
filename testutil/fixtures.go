package testutil

// Фикстуры ответов Bot API для мока HTTP-клиента.
const (
	// FixtureUser Объект пользователя.
	FixtureUser = `{"id":1,"is_bot":false,"first_name":"Тестер"}`
	// FixtureMessage Объект текстового сообщения.
	FixtureMessage = `{"message_id":10,"date":1700000000,"chat":{"id":100,"type":"private"},"from":{"id":1,"is_bot":false,"first_name":"Тестер"},"text":"привет"}`
	// FixtureUpdate Обновление с текстовым сообщением.
	FixtureUpdate = `{"update_id":1,"message":{"message_id":10,"date":1700000000,"chat":{"id":100,"type":"private"},"from":{"id":1,"is_bot":false,"first_name":"Тестер"},"text":"привет"}}`
	// FixtureFile Объект файла.
	FixtureFile = `{"file_id":"BQADAgAD","file_unique_id":"AgAD","file_size":1024,"file_path":"doc/1.pdf"}`
)

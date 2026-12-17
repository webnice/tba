package types

// PassportData Описывает данные Telegram Passport, которыми пользователь поделился с ботом.
type PassportData struct {
	// Data Массив с информацией, переданной боту о документах и других элементах Telegram Passport.
	Data []EncryptedPassportElement `json:"data"`
	// Credentials Зашифрованные учётные данные, необходимые для расшифровки данных.
	Credentials EncryptedCredentials `json:"credentials"`
}

// PassportFile Этот объект представляет файл, загруженный в Telegram Passport.
type PassportFile struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size"`
	// FileDate Время Unix загрузки файла.
	FileDate int64 `json:"file_date"`
}

// EncryptedPassportElement Описывает документы или другие элементы Telegram Passport, которыми пользователь поделился с ботом.
type EncryptedPassportElement struct {
	// Type Тип элемента. Один из “personal_details”, “passport”, “driver_license”, “identity_card”, “internal_passport”.
	Type string `json:"type"`
	// Data Зашифрованные в кодировке Base64 данные элемента Telegram Passport, предоставленные пользователем.
	Data string `json:"data,omitempty"`
	// PhoneNumber Подтверждённый номер телефона пользователя; доступен только для типа “phone_number”.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email Подтверждённый адрес электронной почты пользователя; доступен только для типа “email”.
	Email string `json:"email,omitempty"`
	// Files Массив зашифрованных файлов с документами, предоставленными пользователем.
	Files []PassportFile `json:"files,omitempty"`
	// FrontSide Зашифрованный файл с лицевой стороной документа, предоставленный пользователем.
	FrontSide *PassportFile `json:"front_side,omitempty"`
	// ReverseSide Зашифрованный файл с обратной стороной документа, предоставленный пользователем.
	ReverseSide *PassportFile `json:"reverse_side,omitempty"`
	// Selfie Зашифрованный файл с селфи пользователя, держащего документ, предоставленный пользователем.
	Selfie *PassportFile `json:"selfie,omitempty"`
	// Translation Массив зашифрованных файлов с переведёнными версиями документов.
	Translation []PassportFile `json:"translation,omitempty"`
	// Hash Хеш элемента в кодировке Base64 для использования в PassportElementErrorUnspecified.
	Hash string `json:"hash"`
}

// EncryptedCredentials Описывает данные, необходимые для расшифровки и аутентификации EncryptedPassportElement.
type EncryptedCredentials struct {
	// Data Зашифрованные в кодировке Base64 сериализованные в JSON данные с уникальной полезной нагрузкой пользователя, хешами данных и секретами.
	Data string `json:"data"`
	// Hash Хеш данных в кодировке Base64 для аутентификации данных.
	Hash string `json:"hash"`
	// Secret Секрет в кодировке Base64, зашифрованный открытым ключом RSA бота, необходимый для расшифровки данных.
	Secret string `json:"secret"`
}

// PassportElementErrorDataField Представляет проблему в одном из полей данных, предоставленных пользователем.
type PassportElementErrorDataField struct {
	// Source Источник ошибки, должно быть data.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с ошибкой, одно из: “personal_details”, “passport”, “driver_license”.
	Type string `json:"type"`
	// FieldName Имя поля данных, в котором произошла ошибка.
	FieldName string `json:"field_name"`
	// DataHash Хеш данных в кодировке Base64.
	DataHash string `json:"data_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorFrontSide Представляет проблему с лицевой стороной документа.
type PassportElementErrorFrontSide struct {
	// Source Источник ошибки, должно быть front_side.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с проблемой, одно из: “passport”, “driver_license”.
	Type string `json:"type"`
	// FileHash Хеш файла с лицевой стороной документа в кодировке Base64.
	FileHash string `json:"file_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorReverseSide Представляет проблему с оборотной стороной документа.
type PassportElementErrorReverseSide struct {
	// Source Источник ошибки, должно быть reverse_side.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с проблемой, одно из: “driver_license”, “identity_card”.
	Type string `json:"type"`
	// FileHash Хеш файла с обратной стороной документа в кодировке Base64.
	FileHash string `json:"file_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorSelfie Представляет проблему с селфи с документом.
type PassportElementErrorSelfie struct {
	// Source Источник ошибки, должно быть selfie.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с проблемой, одно из: “passport”, “driver_license”.
	Type string `json:"type"`
	// FileHash Хеш файла с селфи в кодировке Base64.
	FileHash string `json:"file_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorFile Представляет проблему со сканированием документа.
type PassportElementErrorFile struct {
	// Source Источник ошибки, должно быть file.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с проблемой, одно из: “utility_bill”, “bank_statement”.
	Type string `json:"type"`
	// FileHash Хеш файла в кодировке Base64.
	FileHash string `json:"file_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorFiles Представляет проблему со списком сканирований.
type PassportElementErrorFiles struct {
	// Source Источник ошибки, должно быть files.
	Source string `json:"source"`
	// Type Раздел Telegram Passport пользователя с проблемой, одно из: “utility_bill”, “bank_statement”.
	Type string `json:"type"`
	// FileHashes Список хэшей файлов, закодированных в base64.
	FileHashes []string `json:"file_hashes"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorTranslationFile Представляет проблему с одним из файлов, составляющих перевод.
type PassportElementErrorTranslationFile struct {
	// Source Источник ошибки, должно быть translation_file.
	Source string `json:"source"`
	// Type Тип элемента Telegram Passport пользователя, в котором возникла проблема, один из “passport”.
	Type string `json:"type"`
	// FileHash Хеш файла в кодировке Base64.
	FileHash string `json:"file_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorTranslationFiles Представляет проблему с переведённой версией документа.
type PassportElementErrorTranslationFiles struct {
	// Source Источник ошибки, должно быть translation_files.
	Source string `json:"source"`
	// Type Тип элемента Telegram Passport пользователя, в котором возникла проблема, один из “passport”.
	Type string `json:"type"`
	// FileHashes Список хэшей файлов, закодированных в base64.
	FileHashes []string `json:"file_hashes"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

// PassportElementErrorUnspecified Представляет проблему в неуказанном месте.
type PassportElementErrorUnspecified struct {
	// Source Источник ошибки, должно быть unspecified.
	Source string `json:"source"`
	// Type Тип элемента Telegram Passport пользователя, в котором возникла проблема.
	Type string `json:"type"`
	// ElementHash Хеш элемента в кодировке Base64.
	ElementHash string `json:"element_hash"`
	// Message Сообщение об ошибке.
	Message string `json:"message"`
}

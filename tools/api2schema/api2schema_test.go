package main

import (
	"strings"
	"testing"
)

// fixture Фрагмент api.txt для проверки парсера и маппинга типов.
const fixture = `### Available types

#### User
This object represents a Telegram user or bot.

| Field | Type | Description |
| id | Integer | Unique identifier for this user or bot. This number may have more than 32 significant bits and some programming languages may have difficulty/silent truncation of it! Use Telegram Bot API's 64-bit integers after all. |
| is_bot | Boolean | True, if this user is a bot. Returns the result of getMe() |
| first_name | String | User's or bot's first name |
| username | String | Optional. Username, unique for each user or bot |
| photo | File or String | Optional. Avatar of the user |
| until_date | Integer | Optional. Restriction until date |
| offset | Integer | Optional. Offset for results |
| tags | Array of String | Optional. List of tags |
| matrix | Array of Array of Integer | Optional. Matrix of values |
| attachment | InputFile | Optional. File to attach |
| mysterious | Light colors | Optional. Unknown type for review |

#### ChatMember
This object contains information about one member of a chat. Can be one of ChatMemberOwner, ChatMemberAdministrator, ChatMemberBanned

#### File
This object represents a file ready to be downloaded.

| Field | Type | Description |
| file_id | String | Identifier for this file |

#### Message
This object represents a message.

| Field | Type | Description |
| message_id | Integer | Unique message identifier |

#### Update
This object represents an incoming update.

| Field | Type | Description |
| update_id | Integer | The update's unique identifier |

### Available methods

#### sendMessage
Use this method to send text messages. On success, the Message object is returned.

| Parameter | Type | Required | Description |
| chat_id | Integer or String | Yes | Unique identifier for the target chat or username of the target channel |
| text | String | Yes | Text of the message to be sent, 1-4096 characters after entities parsing |
| disable_notification | Boolean | Optional | Sends the message silently. Users will receive a notification with no sound. |

#### getUpdates
Use this method to receive incoming updates using long polling. Returns an Array of Update objects.

| Parameter | Type | Required | Description |
| offset | Integer | Optional | Identifier of the first update to be returned |
| limit | Integer | Optional | Limits the number of updates to be retrieved |

#### Some noise section
This subsection is not a type or a method and must be skipped.
`

// findType Ищет тип по имени в схеме.
func findType(sch *schema, name string) (typ *typeDef) {
	for i := range sch.Types {
		if sch.Types[i].Name == name {
			typ = &sch.Types[i]

			break
		}
	}

	return
}

// findMethod Ищет метод по имени в схеме.
func findMethod(sch *schema, name string) (m *method) {
	for i := range sch.Methods {
		if sch.Methods[i].Name == name {
			m = &sch.Methods[i]

			break
		}
	}

	return
}

// findField Ищет поле по имени в списке полей.
func findField(fields []fieldDef, name string) (f *fieldDef) {
	for i := range fields {
		if fields[i].Name == name {
			f = &fields[i]

			break
		}
	}

	return
}

// TestParseFixture Проверяет разбор фикстуры: типы, методы, маппинг, required, returns, review.
func TestParseFixture(t *testing.T) {
	const (
		tplTypeMissing   = "тип %s не найден в схеме"
		tplMethodMissing = "метод %s не найден в схеме"
		tplFieldMissing  = "поле %s не найдено в %s"
		tplGoType        = "%s.%s: goType = %q, ожидался %q"
		tplRequired      = "%s.%s: required = %v, ожидался %v"
		tplReturns       = "%s: returns = %q, ожидался %q"
		tplCount         = "ожидалось %d сущностей, получено %d"
		tplSkipped       = "подсекция %q должна быть в списке пропущенных: %v"
		tplReviewKind    = "ожидалась запись review вида %q для %s"
		tplTypesRef      = "%s.%s: typesRef = %v, ожидался %v"
		tplDesc          = "%s: description = %q, ожидался %q"
		tplTrTotal       = "trTotal = %d, ожидался %v"
		tplTrFound       = "trFound = %d, ожидался %d"
	)

	var (
		ents    []entity
		skipped []string
		sch     *schema
		usr     *typeDef
		chat    *typeDef
		send    *method
		upd     *method
		f       *fieldDef
		found   bool
		rev     review
		rep     *report
		cat     map[string]string
	)

	ents, skipped = parseEntities(fixture)
	sch = buildSchema(ents, "10.5", "2026-12-15", "fixture")
	// Подсчёт сущностей: User, ChatMember, File, Message, Update, sendMessage, getUpdates.
	if len(sch.Types)+len(sch.Methods) != 7 {
		t.Errorf(tplCount, 7, len(sch.Types)+len(sch.Methods))
	}
	// Шумовая подсекция должна попасть в пропущенные.
	found = false
	for _, name := range skipped {
		if name == "Some noise section" {
			found = true

			break
		}
	}
	if !found {
		t.Errorf(tplSkipped, "Some noise section", skipped)
	}
	// Тип User и его поля.
	usr = findType(sch, "User")
	if usr == nil {
		t.Fatalf(tplTypeMissing, "User")
	}
	if usr.Description != "This object represents a Telegram user or bot." {
		t.Errorf(tplDesc, "User", usr.Description, "This object represents a Telegram user or bot.")
	}
	if f = findField(usr.Fields, "id"); f == nil {
		t.Fatalf(tplFieldMissing, "id", "User")
	} else if f.GoType != "int64" || !f.Required {
		t.Errorf(tplGoType, "User", "id", f.GoType, "int64")
		t.Errorf(tplRequired, "User", "id", f.Required, true)
	}
	if f = findField(usr.Fields, "is_bot"); f == nil {
		t.Fatalf(tplFieldMissing, "is_bot", "User")
	} else if f.GoType != "bool" {
		t.Errorf(tplGoType, "User", "is_bot", f.GoType, "bool")
	}
	if f = findField(usr.Fields, "username"); f == nil {
		t.Fatalf(tplFieldMissing, "username", "User")
	} else if f.Required {
		t.Errorf(tplRequired, "User", "username", f.Required, false)
	}
	if f = findField(usr.Fields, "photo"); f == nil {
		t.Fatalf(tplFieldMissing, "photo", "User")
	} else if f.GoType != "File or string" || len(f.TypesRef) != 1 || f.TypesRef[0] != "File" {
		t.Errorf(tplGoType, "User", "photo", f.GoType, "File or string")
		t.Errorf(tplTypesRef, "User", "photo", f.TypesRef, "[File]")
	}
	if f = findField(usr.Fields, "until_date"); f == nil {
		t.Fatalf(tplFieldMissing, "until_date", "User")
	} else if f.GoType != "time.Time" {
		t.Errorf(tplGoType, "User", "until_date", f.GoType, "time.Time")
	}
	if f = findField(usr.Fields, "offset"); f == nil {
		t.Fatalf(tplFieldMissing, "offset", "User")
	} else if f.GoType != "int32" {
		t.Errorf(tplGoType, "User", "offset", f.GoType, "int32")
	}
	if f = findField(usr.Fields, "tags"); f == nil {
		t.Fatalf(tplFieldMissing, "tags", "User")
	} else if f.GoType != "[]string" {
		t.Errorf(tplGoType, "User", "tags", f.GoType, "[]string")
	}
	if f = findField(usr.Fields, "matrix"); f == nil {
		t.Fatalf(tplFieldMissing, "matrix", "User")
	} else if f.GoType != "[][]int64" {
		t.Errorf(tplGoType, "User", "matrix", f.GoType, "[][]int64")
	}
	if f = findField(usr.Fields, "attachment"); f == nil {
		t.Fatalf(tplFieldMissing, "attachment", "User")
	} else if f.GoType != "File" {
		t.Errorf(tplGoType, "User", "attachment", f.GoType, "File")
	}
	if f = findField(usr.Fields, "mysterious"); f == nil {
		t.Fatalf(tplFieldMissing, "mysterious", "User")
	} else if f.GoType != "?" {
		t.Errorf(tplGoType, "User", "mysterious", f.GoType, "?")
	}
	// ChatMember — union-тип без полей: должен быть в review как type-no-fields.
	chat = findType(sch, "ChatMember")
	if chat == nil {
		t.Fatalf(tplTypeMissing, "ChatMember")
	}
	found = false
	for _, rev = range sch.Review {
		if rev.Kind == "type-no-fields" && rev.Context == "ChatMember" {
			found = true

			break
		}
	}
	if !found {
		t.Errorf(tplReviewKind, "type-no-fields", "ChatMember")
	}
	// Неизвестный тип поля mysterious — запись unknown-type в review.
	found = false
	for _, rev = range sch.Review {
		if rev.Kind == "unknown-type" && rev.Context == "User" && strings.Contains(rev.Detail, "mysterious") {
			found = true

			break
		}
	}
	if !found {
		t.Errorf(tplReviewKind, "unknown-type", "User (mysterious)")
	}
	// Метод sendMessage: returns Message, параметры с required.
	send = findMethod(sch, "sendMessage")
	if send == nil {
		t.Fatalf(tplMethodMissing, "sendMessage")
	}
	if send.Returns != "Message" {
		t.Errorf(tplReturns, "sendMessage", send.Returns, "Message")
	}
	if send.Description != "Use this method to send text messages. On success, the Message object is returned." {
		t.Errorf(tplDesc, "sendMessage", send.Description, "Use this method to send text messages. On success, the Message object is returned.")
	}
	if f = findField(send.Params, "chat_id"); f == nil {
		t.Fatalf(tplFieldMissing, "chat_id", "sendMessage")
	} else if f.GoType != "int64 or string" || !f.Required {
		t.Errorf(tplGoType, "sendMessage", "chat_id", f.GoType, "int64 or string")
		t.Errorf(tplRequired, "sendMessage", "chat_id", f.Required, true)
	}
	if f = findField(send.Params, "disable_notification"); f == nil {
		t.Fatalf(tplFieldMissing, "disable_notification", "sendMessage")
	} else if f.Required {
		t.Errorf(tplRequired, "sendMessage", "disable_notification", f.Required, false)
	}
	// Метод getUpdates: returns []Update, limit — int32.
	upd = findMethod(sch, "getUpdates")
	if upd == nil {
		t.Fatalf(tplMethodMissing, "getUpdates")
	}
	if upd.Returns != "[]Update" {
		t.Errorf(tplReturns, "getUpdates", upd.Returns, "[]Update")
	}
	if f = findField(upd.Params, "limit"); f == nil {
		t.Fatalf(tplFieldMissing, "limit", "getUpdates")
	} else if f.GoType != "int32" {
		t.Errorf(tplGoType, "getUpdates", "limit", f.GoType, "int32")
	}
	// Перевод описаний: одно совпадение в каталоге, остальные — фолбэк на EN.
	rep = &report{}
	cat = map[string]string{
		"This object represents a Telegram user or bot.": "Этот объект представляет пользователя или бота Telegram.",
	}
	applyTranslate(sch, cat, rep)
	if usr.Description != "Этот объект представляет пользователя или бота Telegram." {
		t.Errorf(tplDesc, "User (после перевода)", usr.Description, "Этот объект представляет пользователя или бота Telegram.")
	}
	if send.Description != "Use this method to send text messages. On success, the Message object is returned." {
		t.Errorf(tplDesc, "sendMessage (фолбэк)", send.Description, "Use this method to send text messages. On success, the Message object is returned.")
	}
	if rep.trFound != 1 {
		t.Errorf(tplTrFound, rep.trFound, 1)
	}
	if rep.trTotal == 0 {
		t.Errorf(tplTrTotal, rep.trTotal, "больше 0")
	}
}

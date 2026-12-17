package main

import (
	"reflect"
	"testing"
)

// TestParseEntitiesEdgeCases Проверяет многострочные строки таблиц, абзацы и классификацию сущностей.
func TestParseEntitiesEdgeCases(t *testing.T) {
	const (
		tplWrongEnts = "Сущностей: ожидалось %d, получено %d."
		tplWrongSkip = "Пропущено: ожидалось %d, получено %d."
	)

	var (
		text string
		ents []entity
		skip []string
	)

	text = "### Sec\n" +
		"текст вне сущности\n" +
		"#### User\n" +
		"Первая строка\n" +
		"вторая строка первого абзаца.\n\n" +
		"Второй абзац.\n" +
		"| Field | Type | Description |\n" +
		"| id | Integer\n" +
		"  | описание |\n" +
		"не таблица\n" +
		"#### lowerMethod\n" +
		"Returns the User object.\n" +
		"#### TypeNoFields\n" +
		"Union description.\n" +
		"#### Bad Name\n" +
		"Something skipped.\n"
	ents, skip = parseEntities(text)
	if len(ents) != 4 {
		t.Errorf(tplWrongEnts, 4, len(ents))
	}
	if len(skip) != 1 || skip[0] != "Bad Name" {
		t.Errorf(tplWrongSkip, 1, len(skip))
	}
	if ents[0].first != "Первая строка вторая строка первого абзаца." {
		t.Errorf("first: %q.", ents[0].first)
	}
	if len(ents[0].rows) != 1 || ents[0].rows[0][2] != "описание" {
		t.Errorf("Многострочная строка таблицы разобрана неверно: %v.", ents[0].rows)
	}
	if ents[1].kind != "method" || ents[2].kind != "type-no-fields" {
		t.Errorf("Классификация сущностей неверна: %q, %q.", ents[1].kind, ents[2].kind)
	}
}

// TestBuildAndMapEdgeCases Проверяет короткие строки, upload-поля, префиксы Optional и неизвестные типы.
func TestBuildAndMapEdgeCases(t *testing.T) {
	const tplWrong = "%s: ожидалось %q, получено %q."

	var (
		doc   *schema
		td    typeDef
		m     method
		fd    fieldDef
		names map[string]bool
	)

	doc = &schema{}
	names = map[string]bool{"InputFile": true, "User": true, "Chat": true}
	td = buildType(entity{name: "T", rows: [][]string{{"a"}, {"f", "String", "Optional . Описание"}}}, names, doc)
	if len(td.Fields) != 1 || td.Fields[0].Description != "Описание" {
		t.Errorf("buildType(): %+v.", td.Fields)
	}
	m = buildMethod(entity{name: "m", paragraph: "Does something unknown.", rows: [][]string{{"a"}, {"x", "String", "Yes"}}}, names, doc)
	if m.Returns != "?" || len(doc.Review) == 0 {
		t.Error("buildMethod() должен добавить returns-unparsed в review.")
	}
	fd = buildField("media", "String", "Optional. Файл", false, "InputMediaPhoto", names, doc)
	if fd.GoType != "File" {
		t.Errorf(tplWrong, "isUploadField InputMedia", "File", fd.GoType)
	}
	fd = buildField("sticker", "String", "", true, "InputSticker", names, doc)
	if fd.GoType != "File" {
		t.Errorf(tplWrong, "isUploadField InputSticker", "File", fd.GoType)
	}
	if !isUploadField("InputPaidMediaVideo", "thumbnail") || isUploadField("User", "media") {
		t.Error("isUploadField() вернул неверный результат.")
	}
	if truncate("abcdef", 3) != "abc" || truncate("ab", 5) != "ab" {
		t.Error("truncate() вернул неверный результат.")
	}
	// mapType: неизвестный элемент массива, составной тип с дубликатами и неизвестной частью.
	if g, _, un := mapType("x", "Array of Unknown", names); !un || g != "?" {
		t.Errorf("mapType(Array of Unknown) = %q, %v.", g, un)
	}
	if g, refs, un := mapType("x", "User or User or Unknown", names); !un || g != "?" || !reflect.DeepEqual(refs, []string{"User"}) {
		t.Errorf("mapType(union) = %q, %v, %v.", g, refs, un)
	}
	if g, refs, un := mapType("x", "InputFile", names); un || g != "File" || !reflect.DeepEqual(refs, []string{"InputFile"}) {
		t.Errorf("mapType(InputFile) = %q, %v, %v.", g, refs, un)
	}
	if g, _, _ := mapType("x", "InputFile", map[string]bool{}); g != "File" {
		t.Errorf("mapType(InputFile без схемы) = %q.", g)
	}
	if g, _, _ := mapType("photo_width", "Integer", names); g != "int32" {
		t.Errorf("mapType(_width) = %q.", g)
	}
	if g, _, _ := mapType("x", "Float number", names); g != "float64" {
		t.Errorf("mapType(Float number) = %q.", g)
	}
	if d := buildSchema(nil, "10.5", "2026-12-15", "/tmp/work/docs/bot-api/v10.5/api.txt"); d.Source != "docs/bot-api/v10.5/api.txt" {
		t.Errorf("buildSchema() Source = %q.", d.Source)
	}
	if !containsStr([]string{"a", "b"}, "b") || containsStr([]string{"a"}, "z") {
		t.Error("containsStr() вернул неверный результат.")
	}
}

// TestParseReturnsAndIndexHelpers Проверяет все варианты parseReturns и строковые помощники.
func TestParseReturnsAndIndexHelpers(t *testing.T) {
	const tplWrong = "%s: ожидалось %q, получено %q."

	var (
		names = map[string]bool{"User": true, "Message": true, "Chat": true}
		cases []struct {
			in   string
			want string
		}
	)

	cases = []struct {
		in   string
		want string
	}{
		{"On success, True is returned.", "bool"},
		{"Returns the username as string.", "string"},
		{"Returns Integer number", "int64"},
		{"Returns an Array of Message objects.", "[]Message"},
		{"On success, a User or Chat object is returned.", "User or Chat"},
		{"Returns a boolean value.", "bool"},
		{"On success returns Unknown", "?"},
		{"Nothing special.", "?"},
	}
	for _, tc := range cases {
		if got := parseReturns(tc.in, names); got != tc.want {
			t.Errorf(tplWrong, tc.in, tc.want, got)
		}
	}
	// indexWord: границы слов, повторный поиск и выход за длину строки.
	if indexWord("UserID and User", "User") != 11 {
		t.Errorf("indexWord: получено %d.", indexWord("UserID and User", "User"))
	}
	if indexWord("User", "User") != 0 || indexWord("UserID", "User") != -1 || indexWord("aUser", "User") != -1 {
		t.Error("indexWord() границы слов неверны.")
	}
	if !isWordByte('_') || !isWordByte('9') || isWordByte(' ') {
		t.Error("isWordByte() неверен.")
	}
	if indexOfStr([]string{"a", "b"}, "b") != 1 || indexOfStr([]string{"a"}, "z") != -1 {
		t.Error("indexOfStr() неверен.")
	}
	// sortByPos: перестановка элементов по позиции в тексте.
	namesList := []string{"Chat", "User", "Missing"}
	sortByPos("User then Chat", namesList)
	if !reflect.DeepEqual(namesList, []string{"User", "Chat", "Missing"}) {
		t.Errorf("sortByPos: %v.", namesList)
	}
}

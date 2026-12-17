package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEscCellAndBoolStr Проверяет экранирование Markdown-ячеек и строку обязательности.
func TestEscCellAndBoolStr(t *testing.T) {
	const (
		tplWrong = "%s: ожидалось %q, получено %q."
	)

	var (
		cases []struct {
			fn   string
			got  string
			want string
		}
	)

	cases = []struct {
		fn   string
		got  string
		want string
	}{
		{"escCell_pipe", escCell("a|b\nc"), `a\|b c`},
		{"escCell_plain", escCell("abc"), "abc"},
		{"boolStr_true", boolStr(true), "Yes"},
		{"boolStr_false", boolStr(false), "Optional"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf(tplWrong, tc.fn, tc.want, tc.got)
		}
	}
}

// TestBuildRegistry Проверяет формирование Markdown-реестра для всех видов сущностей.
func TestBuildRegistry(t *testing.T) {
	const (
		tplSub = "buildRegistry(): ожидалась подстрока %q."
	)

	var (
		doc *schema
		rep *report
		out string
	)

	doc = &schema{
		Version:   "10.5",
		Generated: "2026-12-15",
		Source:    "api.txt",
		Types: []typeDef{
			{Name: "EmptyUnion", Section: "Types", Description: "Union without fields"},
			{Name: "User", Section: "Types", Fields: []fieldDef{{Name: "id", APIType: "Integer", GoType: "int64", Required: true, Description: "ID | user"}}},
		},
		Methods: []method{
			{Name: "getMe", Section: "Methods", Description: "Returns bot", Returns: "User"},
			{Name: "sendMessage", Section: "Methods", Returns: "Message", Params: []fieldDef{{Name: "text", APIType: "String", GoType: "string", Description: "Text"}}},
		},
		Review: []review{{Kind: "unknown-type", Context: "User", Detail: "x: Y"}},
	}
	rep = &report{skipped: []string{"SkippedSection"}, trFound: 1, trTotal: 2}
	out = buildRegistry(doc, rep)
	for _, sub := range []string{
		"# Реестр структур Bot API 10.5",
		"Полей нет (union-описание).",
		`ID \| user`,
		"Возвращает: User",
		"- [unknown-type] User: x: Y",
		"- SkippedSection",
	} {
		if !strings.Contains(out, sub) {
			t.Errorf(tplSub, sub)
		}
	}
}

// TestWriteSchemaAndRegistry Проверяет запись файлов и ошибки создания каталогов и записи.
func TestWriteSchemaAndRegistry(t *testing.T) {
	const (
		tplFatal   = "Подготовка теста: %v."
		tplWantErr = "%s: ожидалась ошибка."
	)

	var (
		dir     string
		blocker string
		doc     *schema
		rep     *report
		err     error
	)

	dir = t.TempDir()
	blocker = filepath.Join(dir, "blocker")
	if err = os.WriteFile(blocker, []byte("file"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	doc = &schema{Version: "10.5", Types: []typeDef{}, Methods: []method{}, Review: []review{}}
	rep = &report{}
	// Запись во вложенный каталог и в текущий каталог (dir == ".").
	if err = writeSchema(filepath.Join(dir, "a", "schema.json"), doc); err != nil {
		t.Fatalf("writeSchema() вернул ошибку: %v.", err)
	}
	if err = writeRegistry(filepath.Join(dir, "b", "registry.md"), doc, rep); err != nil {
		t.Fatalf("writeRegistry() вернул ошибку: %v.", err)
	}
	t.Chdir(dir)
	if err = writeSchema("local.json", doc); err != nil {
		t.Fatalf("writeSchema(local) вернул ошибку: %v.", err)
	}
	if err = writeRegistry("local.md", doc, rep); err != nil {
		t.Fatalf("writeRegistry(local) вернул ошибку: %v.", err)
	}
	// Ошибки MkdirAll и WriteFile.
	for _, tc := range []struct {
		name string
		path string
	}{
		{"MkdirAll схемы", filepath.Join(blocker, "sub", "s.json")},
		{"Запись схемы в каталог", dir},
		{"MkdirAll реестра", filepath.Join(blocker, "sub", "r.md")},
		{"Запись реестра в каталог", dir},
	} {
		if strings.Contains(tc.name, "схемы") {
			err = writeSchema(tc.path, doc)
		} else {
			err = writeRegistry(tc.path, doc, rep)
		}
		if err == nil {
			t.Errorf(tplWantErr, tc.name)
		}
	}
}

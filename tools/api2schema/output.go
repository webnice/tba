package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Записывает JSON-схему в файл.
func writeSchema(path string, doc *schema) (err error) {
	const (
		tplMarshal = "маршалинг схемы: %w"
		tplWrite   = "запись файла схемы: %w"
		tplMkdir   = "создание каталога схемы: %w"
	)

	var (
		data []byte
		dir  string
	)

	data, err = json.MarshalIndent(doc, "", "  ")
	if err != nil {
		err = fmt.Errorf(tplMarshal, err)

		return
	}
	data = append(data, '\n')
	dir = filepath.Dir(path)
	if dir != "." && dir != "" {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			err = fmt.Errorf(tplMkdir, err)

			return
		}
	}
	if err = os.WriteFile(path, data, 0o644); err != nil {
		err = fmt.Errorf(tplWrite, err)

		return
	}

	return
}

// Записывает человекочитаемый реестр структур в файл.
func writeRegistry(path string, doc *schema, rep *report) (err error) {
	const (
		tplWrite = "запись файла реестра: %w"
		tplMkdir = "создание каталога реестра: %w"
	)

	var (
		text string
		dir  string
	)

	text = buildRegistry(doc, rep)
	dir = filepath.Dir(path)
	if dir != "." && dir != "" {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			err = fmt.Errorf(tplMkdir, err)

			return
		}
	}
	if err = os.WriteFile(path, []byte(text), 0o644); err != nil {
		err = fmt.Errorf(tplWrite, err)

		return
	}

	return
}

// Формирует текст реестра структур.
//
//goland:noinspection DuplicatedCode
func buildRegistry(doc *schema, rep *report) (text string) {
	const (
		tplTitle   = "# Реестр структур Bot API %s\n\n"
		tplStats   = "Сгенерировано: %s. Источник: %s.\n\n"
		tplCounts  = "Типов: %d, методов: %d, записей ручной проверки: %d, пропущено подсекций: %d.\n\n"
		tplTr      = "Переведено описаний: %d из %d уникальных.\n\n"
		tplTypes   = "## Типы\n\n"
		tplMethods = "## Методы\n\n"
		tplSection = "### %s\n\n"
		tplEntity  = "#### %s\n\n"
		tplDesc    = "Описание: %s\n\n"
		tplReturns = "Возвращает: %s\n\n"
		tplTableH  = "| Поле | Тип API | Тип Go | Обязательность | Описание |\n|---|---|---|---|---|\n"
		tplRow     = "| %s | %s | %s | %s | %s |\n"
		tplNoRows  = "Полей нет (union-описание).\n\n"
		tplReview  = "## Ручная проверка\n\n"
		tplRevIt   = "- [%s] %s: %s\n"
		tplSkip    = "## Пропущенные подсекции\n\n"
		tplSkipIt  = "- %s\n"
	)

	var (
		b       strings.Builder
		section string
		td      typeDef
		m       method
		fd      fieldDef
		rev     review
		sk      string
	)

	_, _ = fmt.Fprintf(&b, tplTitle, doc.Version)
	_, _ = fmt.Fprintf(&b, tplStats, doc.Generated, doc.Source)
	_, _ = fmt.Fprintf(&b, tplCounts, len(doc.Types), len(doc.Methods), len(doc.Review), len(rep.skipped))
	_, _ = fmt.Fprintf(&b, tplTr, rep.trFound, rep.trTotal)
	b.WriteString(tplTypes)
	section = ""
	for _, td = range doc.Types {
		if td.Section != section {
			section = td.Section
			_, _ = fmt.Fprintf(&b, tplSection, section)
		}
		_, _ = fmt.Fprintf(&b, tplEntity, td.Name)
		if td.Description != "" {
			_, _ = fmt.Fprintf(&b, tplDesc, td.Description)
		}
		if len(td.Fields) == 0 {
			b.WriteString(tplNoRows)

			continue
		}
		b.WriteString(tplTableH)
		for _, fd = range td.Fields {
			_, _ = fmt.Fprintf(&b, tplRow, fd.Name, escCell(fd.APIType), fd.GoType, boolStr(fd.Required), escCell(fd.Description))
		}
		b.WriteString("\n")
	}
	b.WriteString(tplMethods)
	section = ""
	for _, m = range doc.Methods {
		if m.Section != section {
			section = m.Section
			_, _ = fmt.Fprintf(&b, tplSection, section)
		}
		_, _ = fmt.Fprintf(&b, tplEntity, m.Name)
		if m.Description != "" {
			_, _ = fmt.Fprintf(&b, tplDesc, m.Description)
		}
		_, _ = fmt.Fprintf(&b, tplReturns, m.Returns)
		if len(m.Params) == 0 {
			b.WriteString(tplNoRows)

			continue
		}
		b.WriteString(tplTableH)
		for _, fd = range m.Params {
			_, _ = fmt.Fprintf(&b, tplRow, fd.Name, escCell(fd.APIType), fd.GoType, boolStr(fd.Required), escCell(fd.Description))
		}
		b.WriteString("\n")
	}
	b.WriteString(tplReview)
	for _, rev = range doc.Review {
		_, _ = fmt.Fprintf(&b, tplRevIt, rev.Kind, rev.Context, rev.Detail)
	}
	b.WriteString("\n")
	b.WriteString(tplSkip)
	for _, sk = range rep.skipped {
		_, _ = fmt.Fprintf(&b, tplSkipIt, sk)
	}

	text = b.String()

	return
}

// Экранирует ячейку Markdown-таблицы.
func escCell(s string) (out string) {
	out = strings.ReplaceAll(s, "|", "\\|")
	out = strings.ReplaceAll(out, "\n", " ")

	return
}

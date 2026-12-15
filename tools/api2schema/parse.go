package main

import (
	"strings"
)

// Разбирает документ на черновики сущностей и список пропущенных подсекций.
func parseEntities(text string) (ents []entity, skipped []string) {
	var (
		section   string
		cur       *entity
		inTable   bool
		seenTable bool
		firstDone bool
		buf       string
		lines     []string
		line      string
		trimmed   string
		cells     []string
	)

	lines = strings.Split(text, "\n")
	for _, line = range lines {
		trimmed = strings.TrimSpace(line)
		// Заголовок секции.
		if strings.HasPrefix(line, "### ") && !strings.HasPrefix(line, "#### ") {
			line, _ = strings.CutPrefix(line, "### ")
			section = strings.TrimSpace(line)
			cur = nil
			inTable = false
			seenTable = false
			firstDone = false
			buf = ""

			continue
		}
		// Заголовок сущности.
		if strings.HasPrefix(line, "#### ") {
			line, _ = strings.CutPrefix(line, "#### ")
			ents = append(ents, entity{
				name:    strings.TrimSpace(line),
				section: section,
			})
			cur = &ents[len(ents)-1]
			inTable = false
			seenTable = false
			firstDone = false
			buf = ""

			continue
		}
		if cur == nil {
			continue
		}
		// Заголовок таблицы полей или параметров.
		if strings.HasPrefix(trimmed, "| Field") {
			cur.kind = "field"
			inTable = true
			seenTable = true
			buf = ""

			continue
		}
		if strings.HasPrefix(trimmed, "| Parameter") {
			cur.kind = "param"
			inTable = true
			seenTable = true
			buf = ""

			continue
		}
		// Строки внутри таблицы: накапливаем до завершающего символа «|».
		if inTable {
			if buf == "" && !strings.HasPrefix(trimmed, "|") {
				inTable = false

				continue
			}
			if buf == "" {
				buf = trimmed
			} else if trimmed != "" {
				buf += " " + trimmed
			}
			if strings.HasSuffix(trimmed, "|") {
				cells = splitRow(buf)
				if len(cells) > 0 {
					cur.rows = append(cur.rows, cells)
				}
				buf = ""
			}

			continue
		}
		// Текст до таблицы: первый абзац и следующие абзацы перед таблицей.
		if !seenTable {
			if trimmed == "" && cur.paragraph != "" {
				firstDone = true
			}
			if trimmed != "" && trimmed != ">" {
				if cur.paragraph == "" {
					cur.paragraph = trimmed
				} else {
					cur.paragraph += " " + trimmed
				}
				if !firstDone {
					if cur.first == "" {
						cur.first = trimmed
					} else {
						cur.first += " " + trimmed
					}
				}
			}
		}
	}
	// Классификация сущностей.
	for i := range ents {
		switch {
		case ents[i].kind == "param" || strings.Contains(ents[i].paragraph, "Use this method") ||
			(ents[i].name != "" && ents[i].name[0] >= 'a' && ents[i].name[0] <= 'z' &&
				(strings.Contains(ents[i].paragraph, "Returns") || strings.Contains(ents[i].paragraph, "returns") || strings.Contains(ents[i].paragraph, "On success"))):
			ents[i].kind = "method"
		case ents[i].kind == "field":
			ents[i].kind = "type"
		case ents[i].name != "" && !strings.Contains(ents[i].name, " ") && ents[i].name[0] >= 'A' && ents[i].name[0] <= 'Z':
			ents[i].kind = "type-no-fields"
		default:
			skipped = append(skipped, ents[i].name)
		}
	}

	return
}

// Разбивает одну логическую строку таблицы на ячейки.
func splitRow(row string) (cells []string) {
	var (
		parts []string
		part  string
	)

	parts = strings.Split(strings.Trim(row, "|"), "|")
	for _, part = range parts {
		cells = append(cells, strings.TrimSpace(part))
	}

	return
}

// Собирает схему из черновиков сущностей.
func buildSchema(ents []entity, version string, generated string, srcPath string) (doc *schema) {
	var (
		typeNames map[string]bool
		src       string
		idx       int
	)

	// Словарь имён типов для двухпроходного разбора возвратов.
	typeNames = make(map[string]bool)
	for _, ent := range ents {
		if ent.kind == "type" || ent.kind == "type-no-fields" {
			typeNames[ent.name] = true
		}
	}
	// Нормализованный путь источника.
	src = srcPath
	if idx = strings.Index(srcPath, "docs/bot-api/"); idx >= 0 {
		src = srcPath[idx:]
	}

	doc = &schema{
		Version:   version,
		Generated: generated,
		Source:    src,
		Types:     []typeDef{},
		Methods:   []method{},
		Review:    []review{},
	}
	for _, ent := range ents {
		switch ent.kind {
		case "type":
			doc.Types = append(doc.Types, buildType(ent, typeNames, doc))
		case "type-no-fields":
			doc.Types = append(doc.Types, typeDef{
				Name:        ent.name,
				Section:     ent.section,
				Description: ent.first,
				Fields:      []fieldDef{},
			})
			doc.Review = append(doc.Review, review{
				Kind:    "type-no-fields",
				Context: ent.name,
				Detail:  "тип без таблицы полей (union-описание)",
			})
		case "method":
			doc.Methods = append(doc.Methods, buildMethod(ent, typeNames, doc))
		}
	}

	return
}

// Собирает описание типа из черновика сущности.
func buildType(ent entity, typeNames map[string]bool, doc *schema) (td typeDef) {
	var (
		fd  fieldDef
		row []string
	)

	td = typeDef{
		Name:        ent.name,
		Section:     ent.section,
		Description: ent.first,
		Fields:      []fieldDef{},
	}
	for _, row = range ent.rows {
		if len(row) < 3 {
			continue
		}
		fd = buildField(row[0], row[1], row[2], !isOptional(row[2]), ent.name, typeNames, doc)
		td.Fields = append(td.Fields, fd)
	}

	return
}

// Собирает описание метода из черновика сущности.
func buildMethod(ent entity, typeNames map[string]bool, doc *schema) (m method) {
	var (
		fd  fieldDef
		row []string
		ret string
	)

	m = method{
		Name:        ent.name,
		Section:     ent.section,
		Description: ent.first,
		Params:      []fieldDef{},
	}
	for _, row = range ent.rows {
		if len(row) < 4 {
			continue
		}
		fd = buildField(row[0], row[1], row[3], row[2] == "Yes", ent.name, typeNames, doc)
		m.Params = append(m.Params, fd)
	}
	// Разбор возвращаемого значения.
	ret = parseReturns(ent.paragraph, typeNames)
	if ret == "?" {
		doc.Review = append(doc.Review, review{
			Kind:    "returns-unparsed",
			Context: ent.name,
			Detail:  truncate(ent.paragraph, 200),
		})
	}
	m.Returns = ret

	return
}

// Собирает описание одного поля или параметра.
func buildField(name string, apiType string, description string, required bool, context string, typeNames map[string]bool, doc *schema) (fd fieldDef) {
	var (
		goType  string
		refs    []string
		unknown bool
		desc    string
	)

	desc = strings.TrimSpace(description)
	// Снятие префикса необязательности у полей типов.
	if rest, ok := strings.CutPrefix(desc, "Optional ."); ok {
		desc = strings.TrimSpace(rest)
	} else if rest, ok := strings.CutPrefix(desc, "Optional."); ok {
		desc = strings.TrimSpace(rest)
	}
	goType, refs, unknown = mapType(name, apiType, typeNames)
	// Файловые поля объектов отправки: документация описывает их как String
	// (file_id, URL или attach://имя), целевой тип Go — File.
	if isUploadField(context, name) {
		goType, refs, unknown = "File", []string{"File"}, false
	}
	if unknown {
		doc.Review = append(doc.Review, review{
			Kind:    "unknown-type",
			Context: context,
			Detail:  name + ": " + apiType,
		})
	}
	fd = fieldDef{
		Name:        name,
		ApiType:     strings.TrimSpace(apiType),
		GoType:      goType,
		Required:    required,
		Description: truncate(desc, 300),
		TypesRef:    refs,
	}

	return
}

// Проверяет префикс необязательности в описании поля типа.
func isOptional(description string) (opt bool) {
	opt = strings.HasPrefix(strings.TrimSpace(description), "Optional")

	return
}

// isUploadField Является ли поле файловым полем объекта отправки: объекты
// InputMedia*/InputPaidMedia* (поля media и thumbnail) и InputSticker
// (поле sticker) передают файлы как file_id, URL или multipart-часть.
func isUploadField(context string, name string) (ret bool) {
	var (
		mediaPrefixes = []string{"InputMedia", "InputPaidMedia"}
		n             int
	)

	for n = range mediaPrefixes {
		if strings.HasPrefix(context, mediaPrefixes[n]) && (name == "media" || name == "thumbnail") {
			ret = true
			return
		}
	}
	if context == "InputSticker" && name == "sticker" {
		ret = true
	}

	return
}

// Обрезает строку до заданной длины в рунах.
func truncate(s string, max int) (out string) {
	var (
		runes []rune
	)

	runes = []rune(s)
	if len(runes) > max {
		out = string(runes[:max])
	} else {
		out = s
	}

	return
}

// int32FieldNames Имена полей с 32-битным целочисленным типом.
var int32FieldNames = map[string]bool{
	"offset":   true,
	"limit":    true,
	"width":    true,
	"height":   true,
	"duration": true,
}

// dateFieldNames Имена полей-дат с типом time.Time.
var dateFieldNames = map[string]bool{
	"date":        true,
	"expire_date": true,
	"expires_at":  true,
	"until_date":  true,
	"next_date":   true,
}

// Преобразует тип API в тип Go и список ссылок на типы.
func mapType(fieldName string, apiType string, typeNames map[string]bool) (goType string, refs []string, unknown bool) {
	var (
		s       string
		parts   []string
		goParts []string
		part    string
		innerGo string
		innerRf []string
		innerUn bool
	)

	s = normalizeSpaces(apiType)
	// Массивы: «Array of X» и вложенные массивы.
	if strings.HasPrefix(s, "Array of ") {
		rest, _ := strings.CutPrefix(s, "Array of ")
		innerGo, innerRf, innerUn = mapType(fieldName, rest, typeNames)
		unknown = innerUn
		refs = innerRf
		if innerUn {
			goType = "?"
		} else {
			goType = "[]" + innerGo
		}

		return
	}
	// Объединения: разделители «or», запятая и «and».
	parts = splitUnion(s)
	if len(parts) > 1 {
		for _, part = range parts {
			innerGo, innerRf, innerUn = mapType(fieldName, part, typeNames)
			if innerUn {
				unknown = true
			}
			if !containsStr(goParts, innerGo) {
				goParts = append(goParts, innerGo)
			}
			refs = appendRefs(refs, innerRf)
		}
		if unknown {
			goType = "?"
		} else {
			goType = strings.Join(goParts, " or ")
		}

		return
	}
	// Одиночный тип.
	goType, refs, unknown = mapSingle(fieldName, s, typeNames)

	return
}

// Преобразует одиночный (не составной) тип API.
func mapSingle(fieldName string, apiType string, typeNames map[string]bool) (goType string, refs []string, unknown bool) {
	switch apiType {
	case "String":
		goType = "string"
	case "Boolean", "True":
		goType = "bool"
	case "Float", "Float number":
		goType = "float64"
	case "Integer":
		if dateFieldNames[fieldName] {
			goType = "time.Time"
		} else if int32FieldNames[fieldName] || strings.HasSuffix(fieldName, "_width") || strings.HasSuffix(fieldName, "_height") || strings.HasSuffix(fieldName, "_duration") {
			goType = "int32"
		} else {
			goType = "int64"
		}
	case "InputFile":
		goType = "File"
		if typeNames["InputFile"] {
			refs = []string{"InputFile"}
		}
	default:
		if typeNames[apiType] {
			goType = apiType
			refs = []string{apiType}
		} else {
			goType = "?"
			unknown = true
		}
	}

	return
}

// Разбивает составной тип на части объединения.
func splitUnion(s string) (parts []string) {
	var (
		rest  string
		part  string
		chunk string
	)

	rest = s
	// Нормализация запятых и «and» в разделитель « or ».
	rest = strings.ReplaceAll(rest, " , ", ",")
	rest = strings.ReplaceAll(rest, ",", ", ")
	for _, chunk = range strings.Split(rest, ",") {
		for _, part = range strings.Split(chunk, " or ") {
			for _, part = range strings.Split(part, " and ") {
				part = strings.TrimSpace(part)
				if part != "" {
					parts = append(parts, part)
				}
			}
		}
	}

	return
}

// Схлопывает пробелы в строке типа.
func normalizeSpaces(s string) (out string) {
	out = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")

	return
}

// Проверяет наличие строки в списке.
func containsStr(list []string, v string) (ok bool) {
	var item string

	for _, item = range list {
		if item == v {
			ok = true

			break
		}
	}

	return
}

// Добавляет ссылки без дубликатов с сохранением порядка.
func appendRefs(list []string, add []string) (out []string) {
	var item string

	out = list
	for _, item = range add {
		if !containsStr(out, item) {
			out = append(out, item)
		}
	}

	return
}

// Извлекает возвращаемое значение метода из первого абзаца.
func parseReturns(paragraph string, typeNames map[string]bool) (ret string) {
	var (
		candidates []int
		i          int
		end        int
		sentence   string
		lower      string
		arrIdx     int
		found      []string
	)

	ret = "?"
	// Позиции предложений с «On success» и «Returns».
	for i = 0; i < len(paragraph); i++ {
		if strings.HasPrefix(paragraph[i:], "On success") || strings.HasPrefix(paragraph[i:], "Returns") ||
			strings.HasPrefix(paragraph[i:], "returns") || strings.HasPrefix(paragraph[i:], "on success") {
			candidates = append(candidates, i)
		}
	}
	for _, i = range candidates {
		end = strings.Index(paragraph[i:], ".")
		if end < 0 {
			sentence = paragraph[i:]
		} else {
			sentence = paragraph[i : i+end]
		}
		lower = strings.ToLower(sentence)
		// Булевы возвраты.
		if strings.Contains(lower, "true on success") || strings.Contains(lower, "returns true") || strings.Contains(lower, "return true") || strings.Contains(lower, "true is returned") {
			ret = "bool"

			break
		}
		// Строковые возвраты.
		if strings.Contains(lower, "as string") {
			ret = "string"

			break
		}
		// Целочисленные возвраты.
		if strings.Contains(lower, "returns integer") || strings.Contains(lower, "as integer") {
			ret = "int64"

			break
		}
		// Массивы.
		if arrIdx = strings.Index(lower, "array of "); arrIdx >= 0 {
			found = findTypeNames(sentence[arrIdx:], typeNames)
			if len(found) > 0 {
				ret = "[]" + found[0]

				break
			}
		}
		// Имена типов в предложении.
		found = findTypeNames(sentence, typeNames)
		if len(found) > 0 {
			ret = strings.Join(found, " or ")

			break
		}
		if strings.Contains(lower, "boolean") {
			ret = "bool"

			break
		}
	}

	return
}

// Ищет имена известных типов в тексте в порядке появления.
func findTypeNames(text string, typeNames map[string]bool) (found []string) {
	var (
		name string
		idx  int
		pos  int
	)

	for name = range typeNames {
		if idx = indexWord(text, name); idx >= 0 {
			if pos = indexOfStr(found, name); pos < 0 {
				found = append(found, name)
			}
		}
	}
	// Сортировка по позиции в тексте.
	sortByPos(text, found)

	return
}

// Ищет слово в тексте с границами слов.
func indexWord(text string, word string) (idx int) {
	var (
		from int
		pos  int
	)

	idx = -1
	from = 0
	for {
		pos = strings.Index(text[from:], word)
		if pos < 0 {
			break
		}
		pos += from
		beforeOK := pos == 0 || !isWordByte(text[pos-1])
		afterOK := pos+len(word) >= len(text) || !isWordByte(text[pos+len(word)])
		if beforeOK && afterOK {
			idx = pos

			break
		}
		from = pos + len(word)
		if from >= len(text) {
			break
		}
	}

	return
}

// Проверяет, является ли байт частью слова.
func isWordByte(b byte) (ok bool) {
	ok = b == '_' || b >= '0' && b <= '9' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z'

	return
}

// Ищет строку в списке.
func indexOfStr(list []string, v string) (idx int) {
	var (
		i int
	)

	idx = -1
	for i = range list {
		if list[i] == v {
			idx = i

			break
		}
	}

	return
}

// Сортирует имена типов по позиции первого вхождения в текст.
func sortByPos(text string, names []string) {
	var (
		i   int
		j   int
		pi  int
		pj  int
		tmp string
	)

	for i = 0; i < len(names); i++ {
		for j = i + 1; j < len(names); j++ {
			pi = indexWord(text, names[i])
			pj = indexWord(text, names[j])
			if pj >= 0 && (pi < 0 || pj < pi) {
				tmp = names[i]
				names[i] = names[j]
				names[j] = tmp
			}
		}
	}
}

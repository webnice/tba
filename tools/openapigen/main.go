package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Документ машиночитаемой схемы Bot API.
type schema struct {
	Version string    `json:"version"`
	Types   []typeDef `json:"types"`
	Methods []method  `json:"methods"`
}

// Описание одного типа Bot API.
type typeDef struct {
	Name        string     `json:"name"`
	Section     string     `json:"section"`
	Description string     `json:"description"`
	Fields      []fieldDef `json:"fields"`
}

// Описание одного метода Bot API.
type method struct {
	Name        string     `json:"name"`
	Section     string     `json:"section"`
	Description string     `json:"description"`
	Returns     string     `json:"returns"`
	Params      []fieldDef `json:"params"`
}

// Описание одного поля типа или параметра метода.
type fieldDef struct {
	Name        string   `json:"name"`
	APIType     string   `json:"apiType"`
	GoType      string   `json:"goType"`
	Required    bool     `json:"required"`
	Description string   `json:"description"`
	TypesRef    []string `json:"typesRef,omitempty"`
}

// Точка входа генератора.
func main() {
	var (
		inPath   string
		typesDir string
		outPath  string
	)

	flag.StringVar(&inPath, "in", "schema/bot-api.json", "входной файл схемы Bot API")
	flag.StringVar(&typesDir, "types-dir", "types", "каталог исходников Go с union-интерфейсами")
	flag.StringVar(&outPath, "out", "openapi/bot-api.json", "выходной файл OpenAPI")
	flag.Parse()

	// Генерация и запись спецификации.
	if err := run(inPath, typesDir, outPath); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ошибка генерации: %v\n", err)
		os.Exit(1)
	}
}

// Читает схему, разбирает union-маркеры и записывает спецификацию OpenAPI.
func run(inPath, typesDir, outPath string) (err error) {
	const (
		tplRead   = "чтение схемы: %w"
		tplParse  = "разбор схемы: %w"
		tplMarker = "union-маркер %s не имеет вариантов."
		tplMkdir  = "создание каталога: %w"
		tplEncode = "кодирование спецификации: %w"
		tplWrite  = "запись спецификации: %w"
	)

	var (
		data  []byte
		doc   schema
		mk    map[string][]string
		spec  map[string]any
		bytes []byte
	)

	// Чтение и разбор схемы.
	if data, err = os.ReadFile(inPath); err != nil {
		err = fmt.Errorf(tplRead, err)

		return
	}
	if err = json.Unmarshal(data, &doc); err != nil {
		err = fmt.Errorf(tplParse, err)

		return
	}

	// Разбор union-маркеров из исходников Go.
	if mk, err = parseMarkers(typesDir); err != nil {
		return
	}

	// Проверка непустоты вариантов каждого маркера.
	for _, name := range slices.Sorted(maps.Keys(mk)) {
		if len(mk[name]) == 0 {
			err = fmt.Errorf(tplMarker, name)

			return
		}
	}

	// Сборка и запись спецификации.
	spec = buildSpec(doc, mk)
	if bytes, err = json.MarshalIndent(spec, "", "  "); err != nil {
		err = fmt.Errorf(tplEncode, err)

		return
	}
	if err = os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		err = fmt.Errorf(tplMkdir, err)

		return
	}
	if err = os.WriteFile(outPath, append(bytes, '\n'), 0o644); err != nil {
		err = fmt.Errorf(tplWrite, err)

		return
	}

	return
}

// Разбирает исходники Go и возвращает карту union-маркеров с вариантами.
func parseMarkers(typesDir string) (mk map[string][]string, err error) {
	const (
		tplParseDir = "разбор каталога %s: %w"
	)

	var (
		fset   *token.FileSet
		files  []*ast.File
		byKey  map[string]string
		key    string
		marker string
	)

	mk = make(map[string][]string)
	byKey = make(map[string]string)
	fset = token.NewFileSet()
	if files, err = parseSources(fset, typesDir); err != nil {
		err = fmt.Errorf(tplParseDir, typesDir, err)

		return
	}

	// Первый проход: объявления union-интерфейсов.
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			marker = markerName(spec)
			if marker == "" {
				return true
			}
			key = strings.TrimSuffix(interfaceMethod(spec), "Union")
			byKey[key] = marker
			if _, ok = mk[marker]; !ok {
				mk[marker] = []string{}
			}

			return true
		})
	}

	// Второй проход: функции-варианты с получателем.
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
				return true
			}
			if !strings.HasSuffix(fn.Name.Name, "Union") {
				return true
			}
			key = strings.TrimSuffix(fn.Name.Name, "Union")
			if marker, ok = byKey[key]; !ok {
				return true
			}
			if recv := recvName(fn.Recv.List[0].Type); recv != "" {
				mk[marker] = append(mk[marker], recv)
			}

			return true
		})
	}

	// Сортировка вариантов каждого маркера.
	for k := range mk {
		slices.Sort(mk[k])
	}

	return
}

// Рекурсивно разбирает исходники Go каталога, исключая тестовые файлы.
func parseSources(fset *token.FileSet, dir string) (files []*ast.File, err error) {
	const (
		tplParseFile = "разбор файла %s: %w"
	)

	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) (retErr error) {
		var f *ast.File

		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		if f, retErr = parser.ParseFile(fset, path, nil, 0); retErr != nil {
			retErr = fmt.Errorf(tplParseFile, path, retErr)

			return
		}
		files = append(files, f)

		return
	})

	return
}

// Возвращает имя union-маркера, если тип является маркерным интерфейсом.
func markerName(spec *ast.TypeSpec) (name string) {
	var (
		iface *ast.InterfaceType
		ok    bool
		m     *ast.Field
	)

	if iface, ok = spec.Type.(*ast.InterfaceType); !ok {
		return
	}
	if iface.Methods == nil || len(iface.Methods.List) != 1 {
		return
	}
	if m = iface.Methods.List[0]; len(m.Names) != 1 {
		return
	}
	if strings.HasSuffix(m.Names[0].Name, "Union") {
		name = spec.Name.Name
	}

	return
}

// Возвращает имя единственного метода маркерного интерфейса.
func interfaceMethod(spec *ast.TypeSpec) (name string) {
	if iface, ok := spec.Type.(*ast.InterfaceType); ok && len(iface.Methods.List) == 1 {
		if len(iface.Methods.List[0].Names) == 1 {
			name = iface.Methods.List[0].Names[0].Name
		}
	}

	return
}

// Возвращает имя типа-получателя метода.
func recvName(expr ast.Expr) (name string) {
	var (
		ident *ast.Ident
		star  *ast.StarExpr
		ok    bool
	)

	if star, ok = expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok = expr.(*ast.Ident); ok {
		name = ident.Name
	}

	return
}

// Собирает документ OpenAPI 3.1.0 из схемы и union-маркеров.
func buildSpec(doc schema, mk map[string][]string) (spec map[string]any) {
	var (
		paths   map[string]any
		schemas map[string]any
	)

	paths = make(map[string]any)
	schemas = make(map[string]any)

	// Пути методов.
	for _, m := range doc.Methods {
		paths["/bot{token}/"+m.Name] = buildPath(m)
	}
	// Компоненты типов.
	for _, td := range doc.Types {
		schemas[td.Name] = buildSchema(td, mk)
	}

	spec = map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":   "Telegram Bot API",
			"version": doc.Version,
		},
		"servers": []any{
			map[string]any{"url": "https://api.telegram.org"},
		},
		"paths": paths,
		"components": map[string]any{
			"schemas": schemas,
		},
	}

	return
}

// Собирает описание одного пути метода.
func buildPath(m method) (item map[string]any) {
	var (
		op     map[string]any
		params []any
		props  map[string]any
		req    []string
		multi  bool
		schema map[string]any
	)

	op = map[string]any{
		"summary":     m.Name,
		"description": m.Description,
		"responses": map[string]any{
			"200": map[string]any{"description": "OK"},
		},
	}
	if m.Returns != "" {
		op["x-returns"] = m.Returns
	}

	// Обнаружение файловых параметров для multipart.
	for _, p := range m.Params {
		if strings.Contains(p.APIType, "File") {
			multi = true
		}
	}

	// Формирование параметров или тела запроса.
	if multi {
		props = make(map[string]any)
		for _, p := range m.Params {
			if isFileParam(p) {
				props[p.Name] = map[string]any{"type": "string", "format": "binary"}
			} else {
				props[p.Name] = fieldSchema(p, true)
			}
			if p.Required {
				req = append(req, p.Name)
			}
		}
		schema = map[string]any{"type": "object", "properties": props}
		if len(req) > 0 {
			schema["required"] = req
		}
		op["requestBody"] = map[string]any{
			"content": map[string]any{
				"multipart/form-data": map[string]any{"schema": schema},
			},
		}
	} else {
		for _, p := range m.Params {
			params = append(params, map[string]any{
				"name":        p.Name,
				"in":          "query",
				"required":    p.Required,
				"description": p.Description,
				"schema":      fieldSchema(p, false),
			})
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
	}

	item = map[string]any{"post": op}

	return
}

// Собирает схему поля или параметра.
func fieldSchema(f fieldDef, binary bool) (s any) {
	return typeSchema(f.APIType, f.GoType, f.TypesRef, binary)
}

// isFileParam Признак файлового параметра: загрузка файла через multipart.
func isFileParam(f fieldDef) (ret bool) {
	if strings.Contains(f.APIType, "InputFile") || strings.Contains(f.GoType, "File") {
		ret = true

		return
	}
	for _, refName := range f.TypesRef {
		if refName == "File" || refName == "InputFile" {
			ret = true

			return
		}
	}

	return
}

// Собирает схему компонента типа.
func buildSchema(td typeDef, mk map[string][]string) (s map[string]any) {
	var (
		variants []string
		oneOf    []any
		props    map[string]any
		req      []string
		ok       bool
	)

	// Маркерный union-тип.
	if variants, ok = mk[td.Name]; ok && len(variants) > 0 {
		oneOf = make([]any, 0, len(variants))
		for _, v := range variants {
			oneOf = append(oneOf, refSchema(v))
		}
		s = map[string]any{
			"description": td.Description,
			"oneOf":       oneOf,
		}

		return
	}

	// Обычный объект.
	props = make(map[string]any)
	for _, f := range td.Fields {
		props[f.Name] = typeSchema(f.APIType, f.GoType, f.TypesRef, false)
		if f.Required {
			req = append(req, f.Name)
		}
	}
	s = map[string]any{
		"type":        "object",
		"description": td.Description,
	}
	if len(props) > 0 {
		s["properties"] = props
	}
	if len(req) > 0 {
		s["required"] = req
	}

	return
}

// Возвращает схему-ссылку на компонент.
func refSchema(name string) (s map[string]any) {
	s = map[string]any{"$ref": "#/components/schemas/" + name}

	return
}

// Собирает схему по типу apiType.
func typeSchema(apiType, goType string, typesRef []string, binary bool) (s any) {
	const (
		pfxArray = "Array of "
		pfxSlice = "[]"
	)

	var (
		names []string
		anyOf []any
	)

	// Массивы.
	if strings.HasPrefix(apiType, pfxArray) {
		return map[string]any{"type": "array", "items": typeSchema(apiType[len(pfxArray):], goType, typesRef, binary)}
	}
	if strings.HasPrefix(apiType, pfxSlice) {
		return map[string]any{"type": "array", "items": typeSchema(apiType[len(pfxSlice):], goType, typesRef, binary)}
	}

	// Объединения типов через " or " или перечисление имён.
	if names = unionNames(apiType, typesRef); len(names) > 0 {
		anyOf = make([]any, 0, len(names))
		for _, n := range names {
			anyOf = append(anyOf, refSchema(n))
		}

		return map[string]any{"anyOf": anyOf}
	}

	// Примитивные типы.
	switch apiType {
	case "Integer":
		if goType == "int32" {
			return map[string]any{"type": "integer", "format": "int32"}
		}

		return map[string]any{"type": "integer", "format": "int64"}
	case "Float":
		return map[string]any{"type": "number", "format": "double"}
	case "String":
		return map[string]any{"type": "string"}
	case "Boolean":
		return map[string]any{"type": "boolean"}
	case "True":
		return map[string]any{"type": "boolean", "const": true}
	case "File", "InputFile":
		if binary {
			return map[string]any{"type": "string", "format": "binary"}
		}

		return map[string]any{"type": "string"}
	}

	// Ссылка на компонент.
	return refSchema(apiType)
}

// Возвращает имена типов для объединения apiType или пустой слайс.
func unionNames(apiType string, typesRef []string) (names []string) {
	const (
		sepOr  = " or "
		sepCmt = ","
	)

	// Готовый список ссылок из схемы.
	if len(typesRef) > 0 && (strings.Contains(apiType, sepOr) || strings.Contains(apiType, sepCmt)) {
		names = append(names, typesRef...)

		return
	}
	// Разбор по разделителю " or ".
	if strings.Contains(apiType, sepOr) {
		names = strings.Split(apiType, sepOr)

		return
	}

	return
}

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// schema Документ машиночитаемой схемы Bot API.
type schema struct {
	Version   string    `json:"version"`
	Generated string    `json:"generated"`
	Source    string    `json:"source"`
	Types     []typeDef `json:"types"`
	Methods   []method  `json:"methods"`
	Review    []review  `json:"review"`
}

// typeDef Описание одного типа Bot API.
type typeDef struct {
	Name        string     `json:"name"`
	Section     string     `json:"section"`
	Description string     `json:"description"`
	Fields      []fieldDef `json:"fields"`
}

// method Описание одного метода Bot API.
type method struct {
	Name        string     `json:"name"`
	Section     string     `json:"section"`
	Description string     `json:"description"`
	Returns     string     `json:"returns"`
	Params      []fieldDef `json:"params"`
}

// fieldDef Описание одного поля типа или параметра метода.
type fieldDef struct {
	Name        string   `json:"name"`
	ApiType     string   `json:"apiType"`
	GoType      string   `json:"goType"`
	Required    bool     `json:"required"`
	Description string   `json:"description"`
	TypesRef    []string `json:"typesRef,omitempty"`
}

// review Запись ручной проверки.
type review struct {
	Kind    string `json:"kind"`
	Context string `json:"context"`
	Detail  string `json:"detail"`
}

// entity Черновик одной сущности из документа.
type entity struct {
	name      string
	section   string
	paragraph string
	first     string
	rows      [][]string
	kind      string
}

// main Точка входа генератора.
func main() {
	const (
		tplUsage = "Использование: api2schema -src <api.txt> -schema-out <файл> -registry-out <файл> [-raw-out <файл>] [-translate <файл>] [-report-out <файл>] [-version 10.5] [-generated 2026-12-15]\n"
	)

	var (
		srcPath       string
		schemaPath    string
		rawPath       string
		registryPath  string
		reportPath    string
		translatePath string
		version       string
		generated     string
	)

	flag.StringVar(&srcPath, "src", "", "исходный файл документации api.txt")
	flag.StringVar(&schemaPath, "schema-out", "", "выходной файл JSON-схемы")
	flag.StringVar(&rawPath, "raw-out", "", "выходной файл английской дословной JSON-схемы")
	flag.StringVar(&translatePath, "translate", "", "входной каталог переводов описаний (JSON)")
	flag.StringVar(&registryPath, "registry-out", "", "выходной файл реестра структур (.md)")
	flag.StringVar(&reportPath, "report-out", "", "выходной файл отчёта (по умолчанию — только stdout)")
	flag.StringVar(&version, "version", "10.5", "версия Bot API")
	flag.StringVar(&generated, "generated", "2026-12-15", "дата генерации")
	flag.Parse()

	// Проверка обязательных флагов.
	if srcPath == "" || schemaPath == "" || registryPath == "" {
		fmt.Fprintf(os.Stderr, tplUsage)
		os.Exit(2)
	}

	// Генерация схемы.
	doc, rep, err := generate(srcPath, version, generated)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка генерации: %v\n", err)
		os.Exit(1)
	}

	// Запись английской дословной схемы до перевода.
	if rawPath != "" {
		if err = writeSchema(rawPath, doc); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка записи английской схемы: %v\n", err)
			os.Exit(1)
		}
	}

	// Загрузка каталога переводов и подстановка русских описаний.
	cat, err := loadTranslate(translatePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка загрузки каталога переводов: %v\n", err)
		os.Exit(1)
	}
	applyTranslate(doc, cat, rep)

	// Запись JSON-схемы.
	if err = writeSchema(schemaPath, doc); err != nil {
		fmt.Fprintf(os.Stderr, "ошибка записи схемы: %v\n", err)
		os.Exit(1)
	}

	// Запись реестра.
	if err = writeRegistry(registryPath, doc, rep); err != nil {
		fmt.Fprintf(os.Stderr, "ошибка записи реестра: %v\n", err)
		os.Exit(1)
	}

	// Отчёт в stdout и при необходимости в файл.
	fmt.Print(buildReport(doc, rep, 30))
	if reportPath != "" {
		if err = os.WriteFile(reportPath, []byte(buildReport(doc, rep, 0)), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка записи отчёта: %v\n", err)
			os.Exit(1)
		}
	}
}

// generate Читает документ и строит схему с отчётом.
func generate(srcPath string, version string, generated string) (doc *schema, rep *report, err error) {
	const (
		tplRead = "чтение исходного файла: %w"
	)

	// Чтение исходного файла.
	data, err := os.ReadFile(srcPath)
	if err != nil {
		err = fmt.Errorf(tplRead, err)

		return
	}

	// Разбор документа.
	ents, skipped := parseEntities(string(data))
	doc = buildSchema(ents, version, generated, srcPath)
	rep = buildReportData(doc, skipped)

	return
}

// loadTranslate Читает каталог переводов; отсутствующий файл — пустой каталог.
func loadTranslate(path string) (cat map[string]string, err error) {
	const (
		tplRead  = "чтение каталога переводов: %w"
		tplParse = "разбор каталога переводов: %w"
	)

	cat = make(map[string]string)
	if path == "" {
		return
	}

	// Чтение файла каталога.
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = nil

			return
		}
		err = fmt.Errorf(tplRead, err)

		return
	}

	// Разбор каталога.
	var raw map[string]string
	if err = json.Unmarshal(data, &raw); err != nil {
		err = fmt.Errorf(tplParse, err)

		return
	}
	for k, v := range raw {
		cat[normalizeSpaces(k)] = v
	}

	return
}

// applyTranslate Подставляет переводы описаний и собирает статистику каталога.
func applyTranslate(doc *schema, cat map[string]string, rep *report) {
	var (
		seen map[string]bool
		td   typeDef
		m    method
	)

	seen = make(map[string]bool)

	// Обход описаний типов и их полей.
	for i := range doc.Types {
		td = doc.Types[i]
		doc.Types[i].Description = joinDesc(td.Description, cat, seen, rep)
		for j := range td.Fields {
			doc.Types[i].Fields[j].Description = joinDesc(td.Fields[j].Description, cat, seen, rep)
		}
	}

	// Обход описаний методов и их параметров.
	for i := range doc.Methods {
		m = doc.Methods[i]
		doc.Methods[i].Description = joinDesc(m.Description, cat, seen, rep)
		for j := range m.Params {
			doc.Methods[i].Params[j].Description = joinDesc(m.Params[j].Description, cat, seen, rep)
		}
	}
}

// joinDesc Возвращает перевод описания или исходный текст и обновляет статистику.
func joinDesc(desc string, cat map[string]string, seen map[string]bool, rep *report) (out string) {
	out = desc
	key := normalizeSpaces(desc)
	if key == "" {
		return
	}
	if ru, ok := cat[key]; ok {
		out = ru
	}
	if seen[key] {
		return
	}
	seen[key] = true
	rep.trTotal++
	if _, ok := cat[key]; !ok {
		rep.trMissing = append(rep.trMissing, key)
	} else {
		rep.trFound++
	}

	return
}

// report Данные отчёта генерации.
type report struct {
	skipped      []string
	noTable      []string
	topFields    []topField
	reviewByKind map[string]int
	trTotal      int
	trFound      int
	trMissing    []string
}

// topField Повторяющийся блок полей метода.
type topField struct {
	key   string
	count int
}

// buildReportData Собирает данные отчёта из готовой схемы.
func buildReportData(doc *schema, skipped []string) (rep *report) {
	var (
		counts map[string]int
		blocks map[string]int
		key    string
		f      fieldDef
	)

	// Подсчёт review по видам.
	counts = make(map[string]int)
	for _, rev := range doc.Review {
		counts[rev.Kind]++
	}

	// Подсчёт повторяющихся блоков полей методов.
	blocks = make(map[string]int)
	for _, m := range doc.Methods {
		if len(m.Params) == 0 {
			continue
		}
		key = ""
		for _, f = range m.Params {
			key += f.Name + "|" + f.ApiType + "|" + boolStr(f.Required) + ";"
		}
		blocks[key]++
	}

	rep = &report{
		skipped:      skipped,
		reviewByKind: counts,
	}
	// Методы без таблицы параметров.
	for _, m := range doc.Methods {
		if len(m.Params) == 0 {
			rep.noTable = append(rep.noTable, m.Name)
		}
	}
	// ТОП повторяющихся блоков полей (не менее 3 раз).
	for key, n := range blocks {
		if n >= 3 {
			rep.topFields = append(rep.topFields, topField{key: key, count: n})
		}
	}
	sort.Slice(rep.topFields, func(i int, j int) bool {
		if rep.topFields[i].count != rep.topFields[j].count {
			return rep.topFields[i].count > rep.topFields[j].count
		}

		return rep.topFields[i].key < rep.topFields[j].key
	})

	return
}

// buildReport Формирует текстовый отчёт; limit > 0 ограничивает список недостающих переводов.
func buildReport(doc *schema, rep *report, limit int) (text string) {
	const (
		tplHead   = "api2schema: версия %s, сгенерировано %s\n"
		tplCounts = "типов: %d, методов: %d, review: %d, пропущено подсекций: %d\n"
		tplRev    = "  review %s: %d\n"
		tplNoTab  = "методы без таблицы параметров (%d): %s\n"
		tplSkip   = "пропущенные подсекции (%d): %s\n"
		tplTop    = "ТОП повторяющихся блоков полей методов (не менее 3 раз):\n"
		tplTopIt  = "  x%d %s\n"
		tplRevIt  = "  [%s] %s: %s\n"
		tplRevHd  = "review-список:\n"
		tplTrHead = "перевод описаний:\n"
		tplTrCnt  = "  уникальных строк: %d, найдено в каталоге: %d, недостающих: %d\n"
		tplTrIt   = "  - %s\n"
	)

	var (
		b strings.Builder
	)

	// Шапка и счётчики.
	fmt.Fprintf(&b, tplHead, doc.Version, doc.Generated)
	fmt.Fprintf(&b, tplCounts, len(doc.Types), len(doc.Methods), len(doc.Review), len(rep.skipped))
	// Сводка review по видам.
	kinds := make([]string, 0, len(rep.reviewByKind))
	for k := range rep.reviewByKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		fmt.Fprintf(&b, tplRev, k, rep.reviewByKind[k])
	}
	// Методы без таблицы и пропущенные подсекции.
	fmt.Fprintf(&b, tplNoTab, len(rep.noTable), strings.Join(rep.noTable, ", "))
	fmt.Fprintf(&b, tplSkip, len(rep.skipped), strings.Join(rep.skipped, ", "))
	// ТОП блоков полей.
	b.WriteString(tplTop)
	for _, tf := range rep.topFields {
		fmt.Fprintf(&b, tplTopIt, tf.count, tf.key)
	}
	// Полный review-список.
	b.WriteString(tplRevHd)
	for _, rev := range doc.Review {
		fmt.Fprintf(&b, tplRevIt, rev.Kind, rev.Context, rev.Detail)
	}
	// Блок перевода описаний.
	b.WriteString(tplTrHead)
	fmt.Fprintf(&b, tplTrCnt, rep.trTotal, rep.trFound, len(rep.trMissing))
	for i, s := range rep.trMissing {
		if limit > 0 && i >= limit {
			break
		}
		fmt.Fprintf(&b, tplTrIt, s)
	}

	text = b.String()

	return
}

// boolStr Преобразует обязательность в строку для ключей блоков.
func boolStr(v bool) (s string) {
	if v {
		s = "Yes"
	} else {
		s = "Optional"
	}

	return
}

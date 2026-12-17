package main

import (
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateAndTranslate Проверяет generate, loadTranslate, applyTranslate, joinDesc и отчёты.
func TestGenerateAndTranslate(t *testing.T) {
	const (
		tplFatal   = "Подготовка теста: %v."
		tplSub     = "Ожидалась подстрока %q в отчёте."
		tplWantErr = "%s: ожидалась ошибка."
	)

	var (
		dir    string
		src    string
		doc    *schema
		rep    *report
		cat    map[string]string
		seen   map[string]bool
		report string
		err    error
	)

	dir = t.TempDir()
	src = filepath.Join(dir, "api.txt")
	if err = os.WriteFile(src, []byte(fixture), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if _, _, err = generate(filepath.Join(dir, "missing.txt"), "10.5", "2026-12-15"); err == nil {
		t.Errorf(tplWantErr, "missing source")
	}
	if doc, rep, err = generate(src, "10.5", "2026-12-15"); err != nil {
		t.Fatalf("generate() вернул ошибку: %v.", err)
	}
	// Каталог переводов: пустой путь, несуществующий файл, битый JSON, каталог вместо файла, валидный JSON.
	if cat, err = loadTranslate(""); err != nil || len(cat) != 0 {
		t.Fatalf("loadTranslate(пусто): %v.", err)
	}
	if cat, err = loadTranslate(filepath.Join(dir, "missing.json")); err != nil || len(cat) != 0 {
		t.Fatalf("loadTranslate(missing): %v.", err)
	}
	badTr := filepath.Join(dir, "bad.json")
	if err = os.WriteFile(badTr, []byte("{bad"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if _, err = loadTranslate(badTr); err == nil {
		t.Errorf(tplWantErr, "bad translate json")
	}
	if _, err = loadTranslate(dir); err == nil {
		t.Errorf(tplWantErr, "translate is dir")
	}
	goodTr := filepath.Join(dir, "tr.json")
	if err = os.WriteFile(goodTr, []byte(`{"This object represents a Telegram user or bot.":"Пользователь","first_name":"Имя"}`), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if cat, err = loadTranslate(goodTr); err != nil || cat["This object represents a Telegram user or bot."] != "Пользователь" {
		t.Fatalf("loadTranslate(valid): %v.", err)
	}
	// Повторное описание не увеличивает счётчики; пустое описание пропускается.
	seen = make(map[string]bool)
	if got := joinDesc("", cat, seen, rep); got != "" {
		t.Errorf("joinDesc(пусто) = %q.", got)
	}
	_ = joinDesc("This object represents a Telegram user or bot.", cat, seen, rep)
	_ = joinDesc("This object represents a Telegram user or bot.", cat, seen, rep)
	applyTranslate(doc, cat, rep)
	if doc.Types[0].Description != "Пользователь" {
		t.Errorf("Перевод описания не применён: %q.", doc.Types[0].Description)
	}
	// Отчёт: повторяющиеся блоки полей (>= 3) и ограничение списка недостающих переводов.
	rep.trMissing = []string{"a", "b", "c"}
	rep.topFields = []topField{{key: "k2", count: 3}, {key: "k1", count: 3}, {key: "k0", count: 5}}
	rep.reviewByKind = map[string]int{"unknown-type": 1}
	report = buildReport(doc, rep, 2)
	if !strings.Contains(report, "  - a\n  - b\n") || strings.Contains(report, "  - c\n") {
		t.Errorf(tplSub, "limit=2")
	}
	report = buildReport(doc, rep, 0)
	if !strings.Contains(report, "  - c\n") {
		t.Errorf(tplSub, "limit=0")
	}
	// buildReportData с повторяющимися блоками и сортировкой по убыванию count и по ключу.
	doc.Methods = []method{{Name: "getMe"}}
	for range 4 {
		doc.Methods = append(doc.Methods, method{Name: "big", Params: []fieldDef{{Name: "b", APIType: "String", Required: true}}})
	}
	for range 3 {
		doc.Methods = append(doc.Methods,
			method{Name: "a", Params: []fieldDef{{Name: "a", APIType: "String"}}},
			method{Name: "z", Params: []fieldDef{{Name: "z", APIType: "String"}}},
		)
	}
	rep = buildReportData(doc, []string{"skip"})
	if len(rep.topFields) != 3 || rep.topFields[0].count != 4 || rep.topFields[1].key > rep.topFields[2].key || len(rep.noTable) != 1 {
		t.Errorf("buildReportData() неверная сортировка: %+v.", rep.topFields)
	}
}

// TestMainAPI2Schema Проверяет main() во всех режимах и кодах завершения через дочерний процесс.
func TestMainAPI2Schema(t *testing.T) {
	const (
		tplFatal   = "Подготовка теста: %v."
		tplWantErr = "%s: дочерний процесс не вернул ошибку."
	)

	var (
		dir string
		src string
		err error
	)

	if os.Getenv("GO_WANT_HELPER_PROCESS") == "1" {
		args := os.Args
		for n, a := range args {
			if a == "--" {
				os.Args = append([]string{"api2schema"}, args[n+1:]...)
				break
			}
		}
		flag.CommandLine = flag.NewFlagSet("api2schema", flag.ExitOnError)
		main()
		os.Exit(0)
	}
	dir = t.TempDir()
	src = filepath.Join(dir, "api.txt")
	if err = os.WriteFile(src, []byte(fixture), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	// Успешный запуск со всеми выходными файлами.
	trPath := filepath.Join(dir, "tr.json")
	if err = os.WriteFile(trPath, []byte(`{"User":"Пользователь"}`), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{"Без флагов", nil, true},
		{"Успех", []string{
			"-src", src,
			"-schema-out", filepath.Join(dir, "out", "schema.json"),
			"-raw-out", filepath.Join(dir, "out", "raw.json"),
			"-registry-out", filepath.Join(dir, "out", "registry.md"),
			"-report-out", filepath.Join(dir, "out", "report.txt"),
			"-translate", trPath,
		}, false},
		{"Ошибка чтения src", []string{"-src", filepath.Join(dir, "no.txt"), "-schema-out", filepath.Join(dir, "s.json"), "-registry-out", filepath.Join(dir, "r.md")}, true},
		{"Ошибка raw-out", []string{"-src", src, "-raw-out", dir, "-schema-out", filepath.Join(dir, "s.json"), "-registry-out", filepath.Join(dir, "r.md")}, true},
		{"Ошибка translate", []string{"-src", src, "-schema-out", filepath.Join(dir, "s.json"), "-registry-out", filepath.Join(dir, "r.md"), "-translate", dir}, true},
		{"Ошибка schema-out", []string{"-src", src, "-schema-out", dir, "-registry-out", filepath.Join(dir, "r.md")}, true},
		{"Ошибка registry-out", []string{"-src", src, "-schema-out", filepath.Join(dir, "s.json"), "-registry-out", dir}, true},
		{"Ошибка report-out", []string{"-src", src, "-schema-out", filepath.Join(dir, "s.json"), "-registry-out", filepath.Join(dir, "r.md"), "-report-out", dir}, true},
	} {
		if err = runAPI2SchemaHelper(tc.args...); (err != nil) != tc.want {
			if tc.want {
				t.Errorf(tplWantErr, tc.name)
			} else {
				t.Errorf("%s: %v.", tc.name, err)
			}
		}
	}
}

// runAPI2SchemaHelper Запускает main() api2schema в дочернем процессе теста.
func runAPI2SchemaHelper(args ...string) (err error) {
	var cmd *exec.Cmd

	all := append([]string{"-test.run=TestMainAPI2Schema", "--"}, args...)
	cmd = exec.Command(os.Args[0], all...)
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
	// Вывод дочернего процесса глушится: негативные сценарии печатают
	// штатные сообщения об ошибках, которые сбивают с толку при прогоне.
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	return cmd.Run()
}

package bot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// methodNamePattern Поиск констант имён методов API в исходниках пакета.
var methodNamePattern = regexp.MustCompile(`const methodName = "([a-zA-Z]+)"`)

// schemaMethodNames Имена методов из машиночитаемой схемы Bot API.
func schemaMethodNames(t *testing.T) (ret map[string]bool) {
	var (
		buf []byte
		doc struct {
			Methods []struct {
				Name string `json:"name"`
			} `json:"methods"`
		}
		err error
	)

	ret = make(map[string]bool)
	if buf, err = os.ReadFile("../schema/bot-api.json"); err != nil {
		t.Fatalf("чтение схемы: %v.", err)
	}
	if err = json.Unmarshal(buf, &doc); err != nil {
		t.Fatalf("разбор схемы: %v.", err)
	}
	for _, m := range doc.Methods {
		ret[m.Name] = true
	}

	return
}

// packageMethodNames Имена методов API, реализованных в пакете.
func packageMethodNames(t *testing.T) (ret map[string]bool) {
	var (
		entries []os.DirEntry
		buf     []byte
		match   []string
		name    string
		err     error
	)

	ret = make(map[string]bool)
	if entries, err = os.ReadDir("."); err != nil {
		t.Fatalf("чтение пакета: %v.", err)
	}
	for _, entry := range entries {
		name = entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if buf, err = os.ReadFile(filepath.Clean(name)); err != nil {
			t.Fatalf("чтение файла %s: %v.", name, err)
		}
		for _, match = range methodNamePattern.FindAllStringSubmatch(string(buf), -1) {
			ret[match[1]] = true
		}
	}

	return
}

// TestMethodsCompleteness Полнота покрытия методов Bot API: каждый метод
// схемы реализован константой methodName в пакете.
func TestMethodsCompleteness(t *testing.T) {
	const (
		tplMissing = "метод схемы %q не реализован в пакете bot."
		tplExtra   = "константа methodName %q отсутствует в схеме Bot API."
	)

	var (
		schemaNames  = schemaMethodNames(t)
		packageNames = packageMethodNames(t)
		name         string
	)

	for name = range schemaNames {
		if !packageNames[name] {
			t.Errorf(tplMissing, name)
		}
	}
	for name = range packageNames {
		if !schemaNames[name] {
			t.Errorf(tplExtra, name)
		}
	}
}

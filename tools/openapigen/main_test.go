package main

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRunRealSchema Генерация OpenAPI из реальной схемы репозитория.
func TestRunRealSchema(t *testing.T) {
	const (
		tplFatalRun  = "run() вернул ошибку: %v."
		tplFatalRead = "Чтение результата: %v."
		tplFatalJSON = "Разбор результата: %v."
		tplWrongVer  = "openapi: ожидалось 3.1.0, получено %v."
	)

	var (
		out  string
		data []byte
		spec map[string]any
		err  error
	)

	out = filepath.Join(t.TempDir(), "sub", "bot-api.json")
	if err = run("../../schema/bot-api.json", "../../types", out); err != nil {
		t.Fatalf(tplFatalRun, err)
	}
	if data, err = os.ReadFile(out); err != nil {
		t.Fatalf(tplFatalRead, err)
	}
	if err = json.Unmarshal(data, &spec); err != nil {
		t.Fatalf(tplFatalJSON, err)
	}
	if spec["openapi"] != "3.1.0" {
		t.Errorf(tplWrongVer, spec["openapi"])
	}
	if _, ok := spec["paths"].(map[string]any)["/bot{token}/getMe"]; !ok {
		t.Error("В спецификации отсутствует путь /bot{token}/getMe.")
	}
}

// TestRunErrors Проверяет ошибки чтения, разбора, маркеров и записи.
func TestRunErrors(t *testing.T) {
	const (
		tplWantErr = "%s: run() не вернул ошибку."
		tplFatal   = "Подготовка теста: %v."
	)

	var (
		dir     string
		badJSON string
		badGo   string
		noVar   string
		blocker string
		err     error
	)

	dir = t.TempDir()
	badJSON = filepath.Join(dir, "bad.json")
	badGo = filepath.Join(dir, "badgo")
	noVar = filepath.Join(dir, "novar")
	blocker = filepath.Join(dir, "blocker")
	if err = os.WriteFile(badJSON, []byte("{bad"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.MkdirAll(badGo, 0o755); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join(badGo, "x.go"), []byte("package broken\nfunc {"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.MkdirAll(noVar, 0o755); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join(noVar, "x.go"), []byte("package novar\ntype Empty interface{ emptyUnion() }\n"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(blocker, []byte("file"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	for _, tc := range []struct {
		name string
		in   string
		td   string
		out  string
	}{
		{"Нет входного файла", filepath.Join(dir, "missing.json"), "../../types", filepath.Join(dir, "o.json")},
		{"Битый JSON", badJSON, "../../types", filepath.Join(dir, "o.json")},
		{"Нет каталога типов", "../../schema/bot-api.json", filepath.Join(dir, "missing-types"), filepath.Join(dir, "o.json")},
		{"Синтаксическая ошибка Go", "../../schema/bot-api.json", badGo, filepath.Join(dir, "o.json")},
		{"Маркер без вариантов", "../../schema/bot-api.json", noVar, filepath.Join(dir, "o.json")},
		{"MkdirAll по файлу", "../../schema/bot-api.json", "../../types", filepath.Join(blocker, "o.json")},
		{"Запись в каталог", "../../schema/bot-api.json", "../../types", dir},
	} {
		if err = run(tc.in, tc.td, tc.out); err == nil {
			t.Errorf(tplWantErr, tc.name)
		}
	}
}

// TestParseMarkersAndSources Проверяет разбор union-маркеров во вложенных каталогах и вспомогательные функции AST.
func TestParseMarkersAndSources(t *testing.T) {
	const (
		tplFatal   = "Подготовка теста: %v."
		tplMarkers = "parseMarkers() вернул ошибку: %v."
		tplWrong   = "Маркер ChatMember: ожидалось 3 варианта, получено %v."
	)

	var (
		dir string
		mk  map[string][]string
		err error
	)

	dir = t.TempDir()
	src := `package sub

type ChatMember interface{ chatMemberUnion() }
type Other interface{ Method() }
type Multi interface{ aUnion(); bUnion() }
type Embedded interface{ io.Reader }
type NotIface struct{}

func (ChatMemberOwner) chatMemberUnion() {}
func (*ChatMemberAdmin) chatMemberUnion() {}
func (Other) other() {}
func (Unknown) chatMemberUnion() {}
func (Unknown) unknownUnion() {}
`
	if err = os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sub", "u.go"), []byte(src), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sub", "u_test.go"), []byte("broken"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sub", "readme.txt"), []byte("text"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if mk, err = parseMarkers(dir); err != nil {
		t.Fatalf(tplMarkers, err)
	}
	if len(mk["ChatMember"]) != 3 {
		t.Errorf(tplWrong, mk["ChatMember"])
	}
}

// TestSchemaBuilders Проверяет buildPath, typeSchema, unionNames, markerName, interfaceMethod и recvName.
func TestSchemaBuilders(t *testing.T) {
	const tplWrong = "%s: неожиданная схема %v."

	var (
		p     map[string]any
		s     any
		fset  = token.NewFileSet()
		file  *ast.File
		specs []*ast.TypeSpec
		err   error
	)

	// Multipart с обязательным и необязательным параметрами и метод без параметров.
	p = buildPath(method{
		Name: "sendPhoto", Returns: "Message",
		Params: []fieldDef{
			{Name: "chat_id", APIType: "Integer or String", GoType: "ChatID", Required: true, TypesRef: []string{"ChatID"}},
			{Name: "photo", APIType: "InputFile or String", GoType: "File", Required: true, TypesRef: []string{"InputFile", "String"}},
			{Name: "caption", APIType: "String", GoType: "string"},
		},
	})
	if _, ok := p["post"].(map[string]any)["requestBody"]; !ok {
		t.Errorf(tplWrong, "multipart", p)
	}
	p = buildPath(method{Name: "getMe"})
	if _, ok := p["post"].(map[string]any)["parameters"]; ok {
		t.Errorf(tplWrong, "empty params", p)
	}
	// Все ветви typeSchema.
	for _, tc := range []struct {
		api, goT string
		refs     []string
		bin      bool
	}{
		{"Array of Integer", "[]int64", nil, false},
		{"[]String", "[]string", nil, false},
		{"A or B", "", []string{"A", "B"}, false},
		{"A,B", "", []string{"A", "B"}, false},
		{"A or B", "", nil, false},
		{"Integer", "int32", nil, false},
		{"Integer", "int64", nil, false},
		{"Float", "float64", nil, false},
		{"String", "string", nil, false},
		{"Boolean", "bool", nil, false},
		{"True", "bool", nil, false},
		{"File", "File", nil, true},
		{"InputFile", "File", nil, false},
		{"CustomType", "CustomType", nil, false},
	} {
		s = typeSchema(tc.api, tc.goT, tc.refs, tc.bin)
		if s == nil {
			t.Errorf(tplWrong, tc.api, s)
		}
	}
	if len(unionNames("String", nil)) != 0 {
		t.Error("unionNames для одиночного типа должен быть пустым.")
	}
	if !isFileParam(fieldDef{APIType: "String", GoType: "string", TypesRef: []string{"File"}}) ||
		!isFileParam(fieldDef{APIType: "String", GoType: "string", TypesRef: []string{"InputFile"}}) ||
		isFileParam(fieldDef{APIType: "String", GoType: "string", TypesRef: []string{"User"}}) {
		t.Error("isFileParam() по TypesRef вернул неверный результат.")
	}
	// AST-хелперы.
	file, err = parser.ParseFile(fset, "x.go", `package x
import "io"
type A interface{ aUnion() }
type B interface{}
type C interface{ aUnion(); bUnion() }
type D interface{ io.Reader }
type E struct{}
func (v *A) aUnion() {}
`, 0)
	if err != nil {
		t.Fatalf("ParseFile() вернул ошибку: %v.", err)
	}
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
			for _, sp := range gd.Specs {
				specs = append(specs, sp.(*ast.TypeSpec))
			}
		}
	}
	if markerName(specs[0]) != "A" || markerName(specs[1]) != "" || markerName(specs[2]) != "" || markerName(specs[3]) != "" || markerName(specs[4]) != "" {
		t.Error("markerName() вернул неверный результат.")
	}
	if interfaceMethod(specs[0]) != "aUnion" || interfaceMethod(specs[4]) != "" {
		t.Error("interfaceMethod() вернул неверный результат.")
	}
	if recvName(specs[4].Type) != "" {
		t.Error("recvName() для не-идентификатора должен быть пустым.")
	}
}

// TestMainOpenAPIGen Проверяет точку входа main() через дочерний процесс.
func TestMainOpenAPIGen(t *testing.T) {
	const (
		tplFatal = "Подготовка теста: %v."
		tplRun   = "Дочерний процесс: %v, stderr: %s."
	)

	var (
		dir string
		err error
	)

	if os.Getenv("GO_WANT_HELPER_PROCESS") == "1" {
		args := os.Args
		for n, a := range args {
			if a == "--" {
				os.Args = append([]string{"openapigen"}, args[n+1:]...)
				break
			}
		}
		flag.CommandLine = flag.NewFlagSet("openapigen", flag.ExitOnError)
		main()
		os.Exit(0)
	}
	dir = t.TempDir()
	out := filepath.Join(dir, "spec.json")
	// Успешный запуск main().
	if err = runOpenAPIHelper(out, "../../schema/bot-api.json"); err != nil {
		t.Fatalf(tplRun, err, "")
	}
	// Ошибка чтения входной схемы -> exit 1.
	if err = runOpenAPIHelper(out, filepath.Join(dir, "missing.json")); err == nil {
		t.Error("Дочерний процесс с отсутствующей схемой не вернул ошибку.")
	}
}

// runOpenAPIHelper Запускает main() openapigen в дочернем процессе теста.
func runOpenAPIHelper(out, in string) (err error) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMainOpenAPIGen", "--",
		"-in", in, "-types-dir", "../../types", "-out", out)
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
	// Вывод дочернего процесса глушится: негативные сценарии печатают
	// штатные сообщения об ошибках, которые сбивают с толку при прогоне.
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	return cmd.Run()
}

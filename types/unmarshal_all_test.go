package types_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestUnmarshalAllErrorBranches Проверяет ветки ошибок синтаксиса JSON и ошибок
// разбора каждого union-поля (одиночного и списка) для всех структур пакета.
func TestUnmarshalAllErrorBranches(t *testing.T) {
	const (
		tplWantSyntaxErr = "%s: UnmarshalJSON не вернул ошибку на некорректном JSON."
		tplWantUnionErr  = "%s.%s: UnmarshalJSON не вернул ошибку на некорректном union-значении."
		tplFatalMarshal  = "%s: ошибка маршализации тестового значения: %v."
		badSyntax        = "{bad"
		badUnion         = `{"unknown":"value"}`
		badUnionSlice    = `[{"unknown":"value"}]`
	)

	var (
		ifaceType = reflect.TypeFor[json.Unmarshaler]()
		rt        reflect.Type
		ptr       reflect.Value
		u         json.Unmarshaler
		field     reflect.StructField
		raw       map[string]json.RawMessage
		badData   []byte
		jsonName  string
		ok        bool
		n         int
	)

	for _, sample := range allTypes {
		rt = reflect.TypeOf(sample)
		if !reflect.PointerTo(rt).Implements(ifaceType) {
			continue
		}
		ptr = reflect.New(rt)
		fillValue(ptr.Elem(), 0, 4, 0)
		// Ошибка синтаксического разбора тела объекта.
		u = reflect.New(rt).Interface().(json.Unmarshaler)
		if err := u.UnmarshalJSON([]byte(badSyntax)); err == nil {
			t.Errorf(tplWantSyntaxErr, rt.Name())
		}
		// Ошибка разбора каждого union-поля структуры.
		for n = range rt.NumField() {
			field = rt.Field(n)
			isSlice := field.Type.Kind() == reflect.Slice && field.Type.Elem().Kind() == reflect.Interface
			if field.Type.Kind() != reflect.Interface && !isSlice {
				continue
			}
			if field.Tag.Get("json") == "-" {
				continue
			}
			rawData, err := json.Marshal(ptr.Interface())
			if err != nil {
				t.Fatalf(tplFatalMarshal, rt.Name(), err)
			}
			if err = json.Unmarshal(rawData, &raw); err != nil {
				t.Fatalf(tplFatalMarshal, rt.Name(), err)
			}
			jsonName = strings.Split(field.Tag.Get("json"), ",")[0]
			if _, ok = raw[jsonName]; !ok {
				continue
			}
			switch {
			case isSlice:
				raw[jsonName] = json.RawMessage(badUnionSlice)
			case field.Type == reflect.TypeFor[types.MaybeInaccessibleMessage]():
				// Для MaybeInaccessibleMessage неизвестные поля игнорируются; ошибку даёт неверный тип date.
				raw[jsonName] = json.RawMessage(`{"date":"invalid"}`)
			default:
				raw[jsonName] = json.RawMessage(badUnion)
			}
			if badData, err = json.Marshal(raw); err != nil {
				t.Fatalf(tplFatalMarshal, rt.Name(), err)
			}
			u = reflect.New(rt).Interface().(json.Unmarshaler)
			if err = u.UnmarshalJSON(badData); err == nil {
				t.Errorf(tplWantUnionErr, rt.Name(), jsonName)
			}
		}
	}
	// Проверка RichTextArray как самостоятельного варианта RichText.
	var arr types.RichTextArray
	if err := json.Unmarshal([]byte(`[{"unknown":"x"}]`), &arr); err == nil {
		t.Error("RichTextArray не вернул ошибку на неизвестном варианте элемента.")
	}
}

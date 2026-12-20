package types_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	tbaTypes "github.com/webnice/tba/v11/types"
)

func TestRichTextTextJSON(t *testing.T) {
	const (
		tplFatalMarshal   = "Ошибка сериализации RichTextText: %v."
		tplFatalUnmarshal = "Ошибка десериализации RichTextText (%s): %v."
		tplFatalMismatch  = "RichTextText не совпадает после разбора %s: %+v."
		tplFatalWantErr   = "Ожидалась ошибка разбора RichTextText из %q."
	)
	var (
		raw     []byte
		got     tbaTypes.RichTextText
		want    = tbaTypes.RichTextText{Type: "text", Text: "🔄"}
		sources = []string{`"🔄"`, `{"type":"text","text":"🔄"}`}
		src     string
		err     error
	)

	if raw, err = json.Marshal(want); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	if string(raw) != `"🔄"` {
		t.Fatalf(tplFatalMismatch, "Marshal", string(raw))
	}
	for _, src = range sources {
		got = tbaTypes.RichTextText{}
		if err = json.Unmarshal([]byte(src), &got); err != nil {
			t.Fatalf(tplFatalUnmarshal, src, err)
		}
		if got != want {
			t.Fatalf(tplFatalMismatch, src, got)
		}
	}
	if err = json.Unmarshal([]byte(`""`), &got); err != nil {
		t.Fatalf(tplFatalUnmarshal, `""`, err)
	}
	if err = got.UnmarshalJSON(nil); err == nil {
		t.Fatalf(tplFatalWantErr, "пустой ввод")
	}
	if err = got.UnmarshalJSON([]byte(`123`)); err == nil {
		t.Fatalf(tplFatalWantErr, "123")
	}
}

func TestRichMessageButtonJSON(t *testing.T) {
	const (
		tplFatalMarshal   = "Ошибка сериализации RichMessageButton: %v."
		tplFatalUnmarshal = "Ошибка десериализации RichMessageButton: %v."
		tplFatalJSON      = "RichMessageButton JSON = %s, ожидалось %s."
		tplFatalState     = "Неожиданное состояние RichMessageButton: %+v."
	)
	var (
		active   = tbaTypes.RichMessageButton{Text: tbaTypes.RichTextText{Type: "text", Text: "🔄"}, Style: "link", CallbackData: "cb"}
		disabled = tbaTypes.RichMessageButton{Text: tbaTypes.RichTextText{Text: "🔄"}, Disabled: &tbaTypes.DisabledButton{}}
		wantJSON = `{"text":"🔄","style":"link","callback_data":"cb"}`
		raw      []byte
		restored tbaTypes.RichMessageButton
		text     *tbaTypes.RichTextText
		ok       bool
		err      error
	)

	if raw, err = json.Marshal(active); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	if string(raw) != wantJSON {
		t.Fatalf(tplFatalJSON, string(raw), wantJSON)
	}
	if raw, err = json.Marshal(disabled); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	if !strings.Contains(string(raw), `"disabled":{}`) {
		t.Fatalf(tplFatalJSON, string(raw), "с полем disabled")
	}
	if err = json.Unmarshal([]byte(wantJSON), &restored); err != nil {
		t.Fatalf(tplFatalUnmarshal, err)
	}
	if text, ok = restored.Text.(*tbaTypes.RichTextText); !ok || text.Text != "🔄" || restored.Disabled != nil {
		t.Fatalf(tplFatalState, restored)
	}
	if raw, err = json.Marshal(restored); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	if !bytes.Equal(raw, []byte(wantJSON)) {
		t.Fatalf(tplFatalJSON, string(raw), wantJSON)
	}
}

func TestRichTextButtonBlocksJSON(t *testing.T) {
	const (
		tplFatalMarshal   = "Ошибка сериализации rich-блоков с кнопками: %v."
		tplFatalUnmarshal = "Ошибка десериализации rich-блоков с кнопками: %v."
		tplFatalJSON      = "Недопустимый JSON rich-блоков: %s."
	)
	var (
		msg = tbaTypes.InputRichMessage{
			Blocks: []tbaTypes.InputRichBlock{
				tbaTypes.InputRichBlockTable{
					Type: "table",
					Cells: [][]tbaTypes.RichBlockTableCell{
						{
							{
								Text: tbaTypes.RichTextButton{
									Type: "button",
									Button: tbaTypes.RichMessageButton{
										Text:         tbaTypes.RichTextText{Type: "text", Text: "🔄"},
										Style:        "link",
										CallbackData: "1:b:-:0:0:0:1:r",
									},
								},
								Align:  "center",
								Valign: "middle",
							},
						},
					},
					IsBordered: true,
					IsStriped:  true,
					IsCompact:  true,
				},
				tbaTypes.InputRichBlockButtons{
					Type:    "buttons",
					Align:   "right",
					Buttons: []tbaTypes.RichMessageButton{{Text: tbaTypes.RichTextText{Text: "OK"}, CallbackData: "ok"}},
				},
			},
		}
		first    []byte
		second   []byte
		restored tbaTypes.InputRichMessage
		err      error
	)

	if first, err = json.Marshal(msg); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	for _, bad := range []string{`"type":"text"`, `"disabled"`} {
		if strings.Contains(string(first), bad) {
			t.Fatalf(tplFatalJSON, string(first))
		}
	}
	if !strings.Contains(string(first), `"button":{"text":"🔄","style":"link","callback_data":"1:b:-:0:0:0:1:r"}`) {
		t.Fatalf(tplFatalJSON, string(first))
	}
	if err = json.Unmarshal(first, &restored); err != nil {
		t.Fatalf(tplFatalUnmarshal, err)
	}
	if second, err = json.Marshal(restored); err != nil {
		t.Fatalf(tplFatalMarshal, err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf(tplFatalJSON, string(second))
	}
}

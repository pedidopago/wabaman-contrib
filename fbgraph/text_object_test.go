package fbgraph

import (
	"encoding/json"
	"testing"
)

func TestTextObjectPreviewURL(t *testing.T) {
	for in, want := range map[string]bool{
		`{"body":"oi"}`:                       false,
		`{"body":"oi","preview_url":null}`:    false,
		`{"body":"oi","preview_url":false}`:   false,
		`{"body":"oi","preview_url":true}`:    true,
		`{"body":"oi","preview_url":"false"}`: false,
		`{"body":"oi","preview_url":"true"}`:  true,
	} {
		var got TextObject
		if err := json.Unmarshal([]byte(in), &got); err != nil || got.Body != "oi" || got.PreviewURL != want {
			t.Errorf("%s: got %+v, %v", in, got, err)
		}
	}
	if out, _ := json.Marshal(TextObject{Body: "oi", PreviewURL: true}); string(out) != `{"body":"oi","preview_url":true}` {
		t.Errorf("marshal: %s", out)
	}
}

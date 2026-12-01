//go:build go1.27

package botkb

import (
	"bytes"
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"
)

func TestURLButtonJSONV2Compatibility(t *testing.T) {
	for _, style := range []ButtonStyle{"", ButtonStylePrimary} {
		button := NewUrlButton("Open", "https://example.com")
		button.Style = style
		legacy, err := jsonv1.Marshal(button)
		if err != nil {
			t.Fatal(err)
		}
		data, err := jsonv2.Marshal(button)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, legacy) {
			t.Fatalf("Marshal(%q) = %s, v1 = %s", style, data, legacy)
		}
		var decoded UrlButton
		if err := jsonv2.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != *button {
			t.Fatalf("round trip = %+v, want %+v", decoded, *button)
		}
	}
}

package util

import (
	"encoding/json"
	"testing"
)

func TestUniversalBaseInput(t *testing.T) {
	var input struct {
		UniversalBaseInput
	}
	if err := json.Unmarshal([]byte(`{"session_id":"session-1"}`), &input); err != nil {
		t.Fatal(err)
	}
	if input.Session() != "session-1" {
		t.Fatalf("session=%q", input.Session())
	}
	body, err := json.Marshal(struct{ UniversalBaseInput }{})
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{}` {
		t.Fatalf("empty base input=%s", body)
	}
}

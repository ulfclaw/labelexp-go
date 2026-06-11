package labelio

import (
	"strings"
	"testing"
)

func TestDecodeJSONL(t *testing.T) {
	input := "\n" +
		`{"id":"r1","text":"first","labels":["b","a"],"schema":"v1","score":0.5}` + "\n" +
		`{"id":"r2","text":"second","labels":[],"schema":"v1","score":1}` + "\n"
	records, err := DecodeJSONL(strings.NewReader(input))
	if err != nil {
		t.Fatalf("DecodeJSONL returned error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}
	if records[0].ID != "r1" {
		t.Fatalf("first id = %q", records[0].ID)
	}
	if records[1].Labels == nil {
		t.Fatal("empty labels should not be nil")
	}
}

func TestDecodeJSONLReportsLine(t *testing.T) {
	input := `{"id":"r1"}` + "\n" + `{"id":` + "\n"
	_, err := DecodeJSONL(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error does not mention line 2: %v", err)
	}
}

func TestDecodeJSONLRequiresID(t *testing.T) {
	_, err := DecodeJSONL(strings.NewReader(`{"text":"missing"}` + "\n"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "missing id") {
		t.Fatalf("unexpected error: %v", err)
	}
}

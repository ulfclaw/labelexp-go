package labelio

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func TestWriteCSV(t *testing.T) {
	records := []Record{{
		ID:     "r1",
		Text:   "good, fast",
		Labels: []string{"tone", "tone", "format"},
		Schema: "review-v1",
		Score:  0.91,
	}}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, records); err != nil {
		t.Fatalf("WriteCSV returned error: %v", err)
	}
	rows, err := csv.NewReader(strings.NewReader(buf.String())).ReadAll()
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0][0] != "id" {
		t.Fatalf("header = %v", rows[0])
	}
	if rows[1][1] != "good, fast" {
		t.Fatalf("text = %q", rows[1][1])
	}
	if rows[1][2] != "format|tone" {
		t.Fatalf("labels = %q", rows[1][2])
	}
}

func TestWriteCSVHeaderOnly(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, nil); err != nil {
		t.Fatalf("WriteCSV returned error: %v", err)
	}
	rows, err := csv.NewReader(strings.NewReader(buf.String())).ReadAll()
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want header only", len(rows))
	}
}

func TestNormalizeLabels(t *testing.T) {
	got := NormalizeLabels([]string{" Tone ", "tone", "", "format"})
	want := []string{"format", "Tone"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestNormalizeLabelsEmpty(t *testing.T) {
	got := NormalizeLabels([]string{"", "  "})
	if len(got) != 0 {
		t.Fatalf("got %v, want no labels", got)
	}
}

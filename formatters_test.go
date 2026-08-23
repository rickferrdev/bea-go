package bea

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSimpleAndVerboseSortContextKeys(t *testing.T) {
	data := Data{
		Level:     Info,
		Message:   "message",
		Timestamp: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC),
		Context:   map[string]any{"z": 2, "a": 1},
	}

	simple, err := FormatSimple(data)
	if err != nil {
		t.Fatal(err)
	}
	if simple != "info: message a=1 z=2" {
		t.Fatalf("simple output = %q", simple)
	}

	verbose, err := FormatVerbose(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(verbose, "[info]: message a=1 z=2") {
		t.Fatalf("verbose output = %q", verbose)
	}
}

func TestJSONFormatterProducesStructuredData(t *testing.T) {
	data := Data{Level: Warn, Message: "slow", Timestamp: time.Now().UTC()}
	output, err := FormatJson(data)
	if err != nil {
		t.Fatal(err)
	}

	var decoded Data
	if err := json.Unmarshal([]byte(output), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Level != Warn || decoded.Message != "slow" {
		t.Fatalf("decoded data = %+v", decoded)
	}
}

func TestPrettyRejectsUnknownPalette(t *testing.T) {
	_, err := Pretty(PaletteName("missing"))(Data{Level: Info})
	if err == nil || !strings.Contains(err.Error(), "unknown palette") {
		t.Fatalf("error = %v, want unknown palette", err)
	}
}

func TestFieldToContextIgnoresEmptyAndUsesLastValue(t *testing.T) {
	context := FieldToContext([]Field{
		String("", "ignored"),
		String("key", "first"),
		String("key", "last"),
	})
	if len(context) != 1 || context["key"] != "last" {
		t.Fatalf("context = %#v", context)
	}
}

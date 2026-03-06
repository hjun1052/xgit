package model

import (
	"reflect"
	"testing"
)

func TestExtractJSONStringFieldLoose(t *testing.T) {
	body := []byte(`prefix {"response":"line1\nline2"`)
	got := extractJSONStringFieldLoose(body, "response")
	if got != "line1\nline2" {
		t.Fatalf("unexpected value: %q", got)
	}
}

func TestExtractJSONStringFieldsLoose(t *testing.T) {
	body := []byte(`{"text":"a"} blah {"text":"b"}`)
	got := extractJSONStringFieldsLoose(body, "text")
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

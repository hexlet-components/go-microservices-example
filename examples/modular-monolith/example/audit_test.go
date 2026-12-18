package audit

import (
	"hexlet.local/modular-monolith/checks"
	"hexlet.local/modular-monolith/reports"
	"net/http"
	"testing"
)

func TestComplete(t *testing.T) {
	store := reports.Store{}
	service := Service{Check: checks.Check, Reports: store}
	service.Complete("a1", http.Header{})
	if r := store["a1"]; !r.Ready || len(r.Missing) != 2 {
		t.Fatal(r)
	}
	service.Check = func(http.Header) []string { return nil }
	service.Complete("a2", http.Header{})
	if r := store["a2"]; !r.Ready || len(r.Missing) != 0 {
		t.Fatal(r)
	}
}

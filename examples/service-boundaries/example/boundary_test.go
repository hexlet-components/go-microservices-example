package audit

import (
	"net/http"
	"testing"
)

func TestChangeRulesWithoutChangingAccess(t *testing.T) {
	owners := Requests{"a1": 1}
	reports := Reports{}
	checks := Checks{[]Rule{Missing("Content-Security-Policy")}}
	for i := 1; i <= 2; i++ {
		reports["a1"] = checks.Run("a1", http.Header{})
		if _, ok := owners.Read(reports, 2, "a1"); ok {
			t.Fatal("foreign report")
		}
		if r, ok := owners.Read(reports, 1, "a1"); !ok || len(r.Findings) != i {
			t.Fatal(r)
		}
		checks.Rules = append(checks.Rules, Missing("Referrer-Policy"))
	}
}

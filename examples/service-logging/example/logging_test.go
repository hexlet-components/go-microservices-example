package audit

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestCorrelate(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	checks := httptest.NewServer(Checks(log.With("service", "checks")))
	defer checks.Close()
	api := API(log.With("service", "api"), &http.Client{Timeout: time.Second}, checks.URL)
	var wg sync.WaitGroup
	for _, id := range []string{"one", "two"} {
		wg.Go(func() {
			req := httptest.NewRequest("POST", "/audits", nil)
			req.Header.Set(RequestID, id)
			w := httptest.NewRecorder()
			api.ServeHTTP(w, req)
			if w.Code != 204 {
				t.Error(w.Code)
			}
		})
	}
	wg.Wait()
	t.Log(buf.String())
	dec := json.NewDecoder(&buf)
	seen := map[string]int{}
	for dec.More() {
		var entry map[string]string
		if err := dec.Decode(&entry); err != nil {
			t.Fatal(err)
		}
		seen[entry["request_id"]+"/"+entry["service"]]++
	}
	for _, k := range []string{"one/api", "one/checks", "two/api", "two/checks"} {
		if seen[k] != 1 {
			t.Fatal(seen)
		}
	}
}

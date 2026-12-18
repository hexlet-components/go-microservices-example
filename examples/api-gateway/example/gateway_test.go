package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGateway(t *testing.T) {
	requests := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /audits":
			w.WriteHeader(202)
		case "GET /audits/a2":
			io.WriteString(w, `{"audit_id":"a2","url":"http://localhost:8090/"}`)
		case "GET /audits/a1":
			io.WriteString(w, `{"audit_id":"a1","url":"http://localhost:8090/"}`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer requests.Close()
	reports := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/reports/a2" {
			io.WriteString(w, `{"ready":true,"findings":[{"page_url":"http://localhost:8090/","code":"missing-content-security-policy"}]}`)
			return
		}
		if r.URL.Path != "/reports/a1" {
			w.WriteHeader(404)
			return
		}
		io.WriteString(w, `{"ready":false,"findings":[]}`)
	}))
	defer reports.Close()
	a, _ := url.Parse(requests.URL)
	b, _ := url.Parse(reports.URL)
	g := Gateway(a, b)
	call := func(method, path string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		g.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d, want %d", path, w.Code, want)
		}
		return w
	}
	call("POST", "/audits", 202)
	call("GET", "/audits/unknown/report", 404)
	w := call("GET", "/audits/a1/report", 200)
	var reply Response
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || reply.ID != "a1" || reply.Ready || reply.Findings == nil {
		t.Fatal(reply, err)
	}
	w = call("GET", "/audits/a2/report", 200)
	var ready Response
	if err := json.Unmarshal(w.Body.Bytes(), &ready); err != nil {
		t.Fatal(err)
	}
	want := Finding{PageURL: "http://localhost:8090/", Code: "missing-content-security-policy"}
	if ready.ID != "a2" || !ready.Ready || len(ready.Findings) != 1 || ready.Findings[0] != want {
		t.Fatal(ready)
	}
	reports.Close()
	call("GET", "/audits/a1/report", 503)
}

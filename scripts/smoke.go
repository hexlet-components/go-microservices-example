// Run from the lesson directory after mise run start.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

func command(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(name, args, err)
	}
	return strings.TrimSpace(string(out))
}

func request(url, token, body string, status int, result any) {
	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Idempotency-Key", fmt.Sprintf("smoke-%d", time.Now().UnixNano()))
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		log.Fatalf("%s %s: %s, want %d", method, url, resp.Status, status)
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		log.Fatal(url, err)
	}
}

func await(description string, ready func() bool) {
	deadline := time.Now().Add(30 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			log.Fatal("Timed out waiting for ", description)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func audit(events bool) {
	const api = "http://127.0.0.1:8080/audits"
	page, status := "http://127.0.0.1:8090/", 201
	if events {
		command("mise", "daemons", "stop", "checks")
		page, status = "http://localhost:8090/", 202
	}
	token := command("mise", "run", "--quiet", "token")
	var created struct {
		ID string `json:"audit_id"`
	}
	request(api, token, fmt.Sprintf(`{"url":%q}`, page), status, &created)
	if created.ID == "" {
		log.Fatal("missing audit_id")
	}
	url := api + "/" + created.ID + "/report"
	type Report struct {
		ID       string `json:"audit_id"`
		Ready    bool
		Findings []struct{ Code string }
	}
	read := func() Report {
		var report Report
		request(url, token, "", 200, &report)
		if report.ID != created.ID {
			log.Fatalf("unexpected report: %+v", report)
		}
		return report
	}
	if events {
		if read().Ready {
			log.Fatal("report ready while checks stopped")
		}
		command("mise", "daemons", "start", "checks")
	}
	await("completed report", func() bool {
		r := read()
		if !r.Ready {
			return false
		}
		var codes []string
		for _, finding := range r.Findings {
			codes = append(codes, finding.Code)
		}
		slices.Sort(codes)
		if !slices.Equal(codes, []string{"missing-content-security-policy", "missing-content-type-options"}) {
			log.Fatalf("unexpected findings: %v", codes)
		}
		return true
	})
}

// Jaeger can return 404 while the collector is still ingesting spans.
func hasSpans(id string, want []string) bool {
	resp, err := http.Get("http://127.0.0.1:16686/api/traces/" + id)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return false
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatal("Jaeger: ", resp.Status)
	}
	var result struct {
		Data []struct {
			Spans []struct{ OperationName string }
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}
	var names []string
	for _, t := range result.Data {
		for _, span := range t.Spans {
			names = append(names, span.OperationName)
		}
	}
	for _, name := range want {
		if !slices.Contains(names, name) {
			return false
		}
	}
	return true
}

func trace(distributed bool) {
	output := command("mise", "run", "--quiet", "trace")
	id := strings.TrimPrefix(output, "http://127.0.0.1:16686/trace/")
	want := []string{"audit", "load page", "check headers"}
	if distributed {
		var result struct {
			ID string `json:"trace_id"`
		}
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			log.Fatal(err)
		}
		id = result.ID
		want = []string{"audit.accept", "checks.complete", "outbox.publish", "reports.apply"}
	}
	await("Jaeger spans for "+id, func() bool { return hasSpans(id, want) })
}

func main() {
	http.DefaultClient.Timeout = 15 * time.Second
	if len(os.Args) != 2 {
		log.Fatal("expected a smoke scenario")
	}
	switch os.Args[1] {
	case "events", "http":
		audit(os.Args[1] == "events")
	case "trace", "distributed":
		trace(os.Args[1] == "distributed")
	case "metrics":
		await("Prometheus samples", func() bool {
			var result struct {
				Data struct{ Result []json.RawMessage }
			}
			request("http://127.0.0.1:19128/api/v1/query?query=audit_dependency_calls_total", "", "", 200, &result)
			return len(result.Data.Result) > 0
		})
	default:
		log.Fatal("unknown scenario")
	}
}

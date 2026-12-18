package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type Audit struct {
	ID  string `json:"audit_id"`
	URL string `json:"url"`
}
type Finding struct {
	PageURL string `json:"page_url"`
	Code    string `json:"code"`
}
type Report struct {
	Ready    bool      `json:"ready"`
	Findings []Finding `json:"findings"`
}
type Response struct {
	Audit
	Report
}

func get(ctx context.Context, client *http.Client, addr string, dest any) int {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return http.StatusBadGateway
	}
	res, err := client.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return http.StatusNotFound
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(dest) != nil {
		return http.StatusBadGateway
	}
	return http.StatusOK
}
func Gateway(requests, reports *url.URL) http.Handler {
	mux := http.NewServeMux()
	proxy := httputil.NewSingleHostReverseProxy(requests)
	mux.HandleFunc("POST /audits", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		proxy.ServeHTTP(w, r.WithContext(ctx))
	})
	client := &http.Client{Timeout: time.Second}
	mux.HandleFunc("GET /audits/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		id := r.PathValue("id")
		if id == "." || id == ".." || !urlPathID(id) {
			w.WriteHeader(400)
			return
		}
		var response Response
		if status := get(ctx, client, requests.String()+"/audits/"+id, &response.Audit); status != 200 {
			w.WriteHeader(status)
			return
		}
		if status := get(ctx, client, reports.String()+"/reports/"+id, &response.Report); status != 200 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	return mux
}
func urlPathID(id string) bool { return id != "" && url.PathEscape(id) == id }

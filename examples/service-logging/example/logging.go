package audit

import (
	"log/slog"
	"net/http"
)

const RequestID = "X-Request-ID"

func Checks(log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info("check", "request_id", r.Header.Get(RequestID))
		w.WriteHeader(http.StatusNoContent)
	})
}
func API(log *slog.Logger, client *http.Client, checksURL string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestID)
		if id == "" {
			http.Error(w, "missing request id", 400)
			return
		}
		log.Info("start", "request_id", id)
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, checksURL, nil)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		req.Header.Set(RequestID, id)
		res, err := client.Do(req)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer res.Body.Close()
		w.WriteHeader(res.StatusCode)
	})
}

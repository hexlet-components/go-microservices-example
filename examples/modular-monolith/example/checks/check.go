package checks

import "net/http"

// Check evaluates headers already loaded by the application.
func Check(headers http.Header) []string {
	var findings []string
	for _, key := range []string{"Content-Security-Policy", "X-Content-Type-Options"} {
		if headers.Get(key) == "" {
			findings = append(findings, key)
		}
	}
	return findings
}

package audit

import "net/http"

// The checks module can add rules without changing the report reader.
type Rule func(http.Header) string
type Checks struct{ Rules []Rule }
type Result struct {
	AuditID  string
	Findings []string
}

func (c Checks) Run(id string, page http.Header) Result {
	result := Result{AuditID: id}
	for _, rule := range c.Rules {
		if code := rule(page); code != "" {
			result.Findings = append(result.Findings, code)
		}
	}
	return result
}
func Missing(key string) Rule {
	return func(h http.Header) string {
		if h.Get(key) == "" {
			return key
		}
		return ""
	}
}

type Requests map[string]int
type Reports map[string]Result

func (owners Requests) Read(reports Reports, user int, id string) (Result, bool) {
	owner, exists := owners[id]
	if !exists || owner != user {
		return Result{}, false
	}
	r, ok := reports[id]
	return r, ok
}

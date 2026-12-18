package audit

import "net/http"

type Check func(http.Header) []string
type Reports interface{ Save(string, []string) }
type Service struct {
	Check   Check
	Reports Reports
}

func (s Service) Complete(id string, page http.Header) {
	s.Reports.Save(id, s.Check(page))
}

package reports

type Report struct {
	AuditID string
	Ready   bool
	Missing []string
}
type Store map[string]Report

func (s Store) Save(id string, findings []string) {
	s[id] = Report{id, true, append([]string(nil), findings...)}
}

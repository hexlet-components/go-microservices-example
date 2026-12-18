package audit

import "testing"

func TestRecipients(t *testing.T) {
	jobs := make(chan CheckPage, 1)
	checks, stats := make(chan AuditCreated, 1), make(chan AuditCreated, 1)
	event := AuditCreated{"a1", "http://localhost:8090/"}
	Publish(event, checks, stats)
	e := <-checks
	Dispatch(jobs, CheckPage(e))
	if job := <-jobs; job.AuditID != event.AuditID {
		t.Fatal(job)
	}
	if len(stats) != 1 {
		t.Fatal("missing independent copy")
	}
	// Simulate replacing the in-memory queue after shutdown.
	stats = make(chan AuditCreated, 1)
	if len(stats) != 0 {
		t.Fatal("unexpected persisted message")
	}
}

package audit

type CheckPage struct{ AuditID, URL string }
type AuditCreated struct{ AuditID, URL string }

// Send one command to the worker responsible for the check.
func Dispatch(worker chan<- CheckPage, cmd CheckPage) { worker <- cmd }

// Each subscriber receives a copy. Buffers belong to this process.
func Publish(event AuditCreated, subscribers ...chan<- AuditCreated) {
	for _, subscriber := range subscribers {
		subscriber <- event
	}
}

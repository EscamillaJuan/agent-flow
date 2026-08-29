package workflow

type Phase string

const (
	PhaseRequest      Phase = "request"
	PhaseGherkin      Phase = "gherkin"
	PhaseArchitecture Phase = "architecture"
	PhaseDevelopment  Phase = "development"
)

type Status string

const (
	StatusPending       Status = "pending"
	StatusRunning       Status = "running"
	StatusAwaitingHuman Status = "awaiting_human"
	StatusAccepted      Status = "accepted"
	StatusCompleted     Status = "completed"
)

type WorkflowState struct {
	Phase  Phase
	Status Status
}

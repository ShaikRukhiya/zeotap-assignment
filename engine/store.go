package engine

type StepRecord struct {
	WorkflowID string
	StepKey    string
	Status     string
	Output     string
}

type StepStore interface {
	Init() error
	GetStep(workflowID string, stepKey string) (*StepRecord, error)
	SaveRunning(workflowID string, stepKey string) error
	SaveCompleted(workflowID string, stepKey string, output string) error
}

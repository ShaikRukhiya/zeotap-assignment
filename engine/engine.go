package engine

type WorkflowFunc func(ctx *Context) error

func RunWorkflow(workflowID string, store StepStore, wf WorkflowFunc) error {

	// Initialize DB table
	if err := store.Init(); err != nil {
		return err
	}

	// Create durable context
	ctx := NewContext(workflowID, store)

	// Run workflow
	return wf(ctx)
}

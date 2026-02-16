package engine

import (
	"encoding/json"
	"fmt"
)

func Step[T any](ctx *Context, id string, fn func() (T, error)) (T, error) {
	var zero T

	seq := ctx.NextSequence()
	stepKey := fmt.Sprintf("%s:%d", id, seq)

	// Check DB for existing step result
	rec, err := ctx.Store.GetStep(ctx.WorkflowID, stepKey)
	if err != nil {
		return zero, err
	}

	// If already completed, return cached output
	if rec != nil && rec.Status == "COMPLETED" {
		fmt.Println("✅ CACHE HIT:", stepKey)

		var cached T
		if err := json.Unmarshal([]byte(rec.Output), &cached); err != nil {
			return zero, err
		}

		return cached, nil
	}

	// Otherwise execute step
	fmt.Println("🚀 EXECUTING:", stepKey)

	// Mark as RUNNING (Zombie-step protection)
	if err := ctx.Store.SaveRunning(ctx.WorkflowID, stepKey); err != nil {
		return zero, err
	}

	// Execute actual step function
	result, err := fn()
	if err != nil {
		return zero, err
	}

	// Serialize output
	data, err := json.Marshal(result)
	if err != nil {
		return zero, err
	}

	// Save as completed
	if err := ctx.Store.SaveCompleted(ctx.WorkflowID, stepKey, string(data)); err != nil {
		return zero, err
	}

	return result, nil
}

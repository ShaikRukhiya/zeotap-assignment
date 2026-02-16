package main

import (
	"flag"
	"fmt"
	"os"

	"assignment1/engine"
	"assignment1/examples/onboarding"
)

func main() {

	workflowID := flag.String("workflow", "wf-001", "workflow id")
	crashAfter := flag.String("crashAfter", "", "simulate crash after: create-record / parallel / send-email")
	flag.Parse()

	store, err := engine.NewSQLiteStore("workflow.db")
	if err != nil {
		fmt.Println("Error creating store:", err)
		os.Exit(1)
	}

	err = engine.RunWorkflow(*workflowID, store, func(ctx *engine.Context) error {
		return onboarding.EmployeeOnboardingWorkflow(ctx, *crashAfter)
	})

	if err != nil {
		fmt.Println("❌ Workflow stopped:", err)
		os.Exit(1)
	}

	fmt.Println("🎉 Workflow finished successfully.")
}

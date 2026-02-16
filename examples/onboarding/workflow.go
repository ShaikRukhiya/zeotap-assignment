package onboarding

import (
	"fmt"

	"assignment1/engine"
	"golang.org/x/sync/errgroup"
)

func EmployeeOnboardingWorkflow(ctx *engine.Context, crashAfter string) error {

	// Step 1: Create record (Sequential)
	empID, err := engine.Step(ctx, "create-record", func() (string, error) {
		return CreateEmployeeRecord()
	})
	if err != nil {
		return err
	}

	// Crash simulation
	if crashAfter == "create-record" {
		return fmt.Errorf("simulated crash after create-record")
	}

	// Step 2 & 3: Parallel execution
	var g errgroup.Group

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision-laptop", func() (string, error) {
			return ProvisionLaptop(empID)
		})
		return err
	})

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision-access", func() (string, error) {
			return ProvisionAccess(empID)
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return err
	}

	// Crash simulation
	if crashAfter == "parallel" {
		return fmt.Errorf("simulated crash after parallel steps")
	}

	// Step 4: Send welcome email (Sequential)
	_, err = engine.Step(ctx, "send-email", func() (string, error) {
		return SendWelcomeEmail(empID)
	})
	if err != nil {
		return err
	}

	// Crash simulation
	if crashAfter == "send-email" {
		return fmt.Errorf("simulated crash after send-email")
	}

	fmt.Println("✅ Employee onboarding workflow completed successfully.")
	return nil
}

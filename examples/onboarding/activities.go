package onboarding

import (
	"fmt"
	"time"
)

func CreateEmployeeRecord() (string, error) {
	fmt.Println("Step: Creating employee record...")
	time.Sleep(2 * time.Second)
	return "EMP-1001", nil
}

func ProvisionLaptop(empID string) (string, error) {
	fmt.Println("Step: Provisioning laptop for", empID)
	time.Sleep(3 * time.Second)
	return "LAPTOP-PROVISIONED", nil
}

func ProvisionAccess(empID string) (string, error) {
	fmt.Println("Step: Provisioning access for", empID)
	time.Sleep(3 * time.Second)
	return "ACCESS-GRANTED", nil
}

func SendWelcomeEmail(empID string) (string, error) {
	fmt.Println("Step: Sending welcome email to", empID)
	time.Sleep(1 * time.Second)
	return "EMAIL-SENT", nil
}

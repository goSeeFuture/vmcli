// cmd/vmcli/recover.go
package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var recoverCmd = &cobra.Command{
	Use:   "recover",
	Short: "Recover from interrupted disk resize operations",
	Long: `Recover from interrupted disk resize operations.

This command detects operations that may have been interrupted due to system crashes,
power failures, or other unexpected events. It provides recovery recommendations and
allows you to resume, rollback, or inspect interrupted operations.

Examples:
  vmcli recover                    # List interrupted operations
  vmcli recover --auto             # Automatically recover operations with low risk
  vmcli recover --operation-id op-123 --action resume  # Resume specific operation`,
	Run: runRecover,
}

var (
	autoRecover bool
	operationID string
	action      string
)

func init() {
	recoverCmd.Flags().BoolVar(&autoRecover, "auto", false, "Automatically recover operations with low risk")
	recoverCmd.Flags().StringVar(&operationID, "operation-id", "", "Specific operation ID to recover")
	recoverCmd.Flags().StringVar(&action, "action", "", "Action to take: resume, rollback, inspect, cancel")
	recoverCmd.RegisterFlagCompletionFunc("action", completeRecoveryActions)

	rootCmd.AddCommand(recoverCmd)
}

func completeRecoveryActions(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	actions := []string{"resume", "rollback", "inspect", "cancel"}
	var result []string
	for _, a := range actions {
		if len(toComplete) == 0 || a[:1] == toComplete[:1] {
			result = append(result, a)
		}
	}
	return result, cobra.ShellCompDirectiveNoFileComp
}

func runRecover(cmd *cobra.Command, args []string) {
	if operationID != "" && action != "" {
		if err := handleSpecificRecovery(operationID, action); err != nil {
			log.Fatal(err)
		}
		return
	}

	interrupted, err := vm.DetectInterruptedOperations()
	if err != nil {
		log.Fatal(err)
	}

	if len(interrupted) == 0 {
		fmt.Println("No interrupted operations found.")
		return
	}

	if autoRecover {
		handleAutoRecovery(interrupted)
		return
	}

	displayInterruptedOperations(interrupted)
	handleInteractiveRecovery(interrupted)
}

func handleSpecificRecovery(opID, action string) error {
	switch action {
	case "resume":
		fmt.Printf("Resuming operation %s...\n", opID)
		if err := vm.ResumeOperation(opID); err != nil {
			return fmt.Errorf("failed to resume operation: %w", err)
		}
		fmt.Println("Operation resumed successfully.")
	case "rollback":
		fmt.Printf("Rolling back operation %s...\n", opID)
		op, err := vm.GetOperation(opID)
		if err != nil {
			return fmt.Errorf("failed to get operation: %w", err)
		}
		rec, err := vm.GetRecoveryRecommendation(op)
		if err != nil {
			return fmt.Errorf("failed to get recommendation: %w", err)
		}
		if rec.Action == vm.ActionRollback {
			if err := vm.ResumeOperation(opID); err != nil {
				return fmt.Errorf("failed to rollback operation: %w", err)
			}
			fmt.Println("Operation rolled back successfully.")
		} else {
			return fmt.Errorf("rollback not recommended for this operation")
		}
	case "cancel":
		fmt.Printf("Cancelling operation %s...\n", opID)
		if err := vm.DeleteOperation(opID); err != nil {
			return fmt.Errorf("failed to cancel operation: %w", err)
		}
		fmt.Println("Operation cancelled.")
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
	return nil
}

func handleAutoRecovery(interrupted []*vm.ResizeOperation) {
	recovered := 0
	failed := 0

	for _, op := range interrupted {
		rec, err := vm.GetRecoveryRecommendation(op)
		if err != nil {
			fmt.Printf("Error assessing operation %s: %v\n", op.OperationID, err)
			failed++
			continue
		}

		if rec.RiskLevel == "low" {
			fmt.Printf("Auto-recovering operation %s (%s)...\n", op.OperationID, rec.Action.String())

			var err error
			switch rec.Action {
			case vm.ActionResume:
				err = vm.ResumeOperation(op.OperationID)
			case vm.ActionCancel:
				err = vm.DeleteOperation(op.OperationID)
			default:
				fmt.Printf("Skipping operation %s - requires manual intervention\n", op.OperationID)
				continue
			}

			if err != nil {
				fmt.Printf("Failed to recover operation %s: %v\n", op.OperationID, err)
				failed++
			} else {
				fmt.Printf("Successfully recovered operation %s\n", op.OperationID)
				recovered++
			}
		} else {
			fmt.Printf("Skipping operation %s - risk level: %s\n", op.OperationID, rec.RiskLevel)
		}
	}

	fmt.Printf("\nAuto-recovery complete: %d recovered, %d failed\n", recovered, failed)
}

func displayInterruptedOperations(interrupted []*vm.ResizeOperation) {
	fmt.Printf("Found %d interrupted operations:\n\n", len(interrupted))

	for i, op := range interrupted {
		rec, err := vm.GetRecoveryRecommendation(op)
		if err != nil {
			fmt.Printf("Error assessing operation %s: %v\n", op.OperationID, err)
			continue
		}

		fmt.Printf("%d. Operation ID: %s\n", i+1, op.OperationID)
		fmt.Printf("   Instance: %s\n", op.InstanceName)
		fmt.Printf("   Phase: %s\n", op.Phase)
		fmt.Printf("   Size: %s → %s\n", op.OldSize, op.NewSize)
		fmt.Printf("   Status: %s\n", op.Status)
		fmt.Printf("   Started: %s\n", op.StartTime.Format("2006-01-02 15:04:05"))
		if op.EndTime != nil {
			fmt.Printf("   Ended: %s\n", op.EndTime.Format("2006-01-02 15:04:05"))
		}
		if op.ErrorMessage != "" {
			fmt.Printf("   Error: %s\n", op.ErrorMessage)
		}
		fmt.Printf("   Recommended: %s (%s risk)\n", rec.Action.String(), rec.RiskLevel)
		fmt.Printf("   Reason: %s\n", rec.Reason)
		fmt.Printf("   Description: %s\n", rec.Description)
		fmt.Println()
	}
}

func handleInteractiveRecovery(interrupted []*vm.ResizeOperation) {
	fmt.Println("Choose an operation to recover (enter number), or 'q' to quit:")

	for {
		var input string
		fmt.Print("> ")
		fmt.Scanln(&input)

		if input == "q" || input == "quit" {
			return
		}

		index, err := strconv.Atoi(input)
		if err != nil || index < 1 || index > len(interrupted) {
			fmt.Printf("Invalid choice. Enter a number between 1 and %d, or 'q' to quit.\n", len(interrupted))
			continue
		}

		op := interrupted[index-1]
		handleOperationRecovery(op)
		break
	}
}

func handleOperationRecovery(op *vm.ResizeOperation) {
	rec, err := vm.GetRecoveryRecommendation(op)
	if err != nil {
		fmt.Printf("Error getting recommendation: %v\n", err)
		return
	}

	fmt.Printf("\nSelected operation: %s\n", op.OperationID)
	fmt.Printf("Recommended action: %s (%s risk)\n", rec.Action.String(), rec.RiskLevel)
	fmt.Printf("Reason: %s\n", rec.Reason)
	fmt.Printf("Description: %s\n", rec.Description)

	if len(rec.Alternatives) > 1 {
		fmt.Println("\nAlternative actions:")
		for i, alt := range rec.Alternatives {
			fmt.Printf("  %d. %s\n", i+1, alt.String())
		}

		fmt.Println("\nChoose action (number), or 'c' to cancel:")
		var input string
		fmt.Print("> ")
		fmt.Scanln(&input)

		if input == "c" || input == "cancel" {
			return
		}

		actionIndex, err := strconv.Atoi(input)
		if err != nil || actionIndex < 1 || actionIndex > len(rec.Alternatives) {
			fmt.Println("Invalid choice.")
			return
		}

		chosenAction := rec.Alternatives[actionIndex-1]
		rec.Action = chosenAction
	}

	switch rec.Action {
	case vm.ActionResume:
		fmt.Printf("Resuming operation %s...\n", op.OperationID)
		if err := vm.ResumeOperation(op.OperationID); err != nil {
			fmt.Printf("Failed to resume: %v\n", err)
		} else {
			fmt.Println("Operation resumed successfully.")
		}
	case vm.ActionRollback:
		fmt.Printf("Rolling back operation %s...\n", op.OperationID)
		if err := vm.ResumeOperation(op.OperationID); err != nil {
			fmt.Printf("Failed to rollback: %v\n", err)
		} else {
			fmt.Println("Operation rolled back and retried successfully.")
		}
	case vm.ActionInspect:
		fmt.Printf("Inspection details for operation %s:\n", op.OperationID)
		fmt.Printf("  Instance: %s\n", op.InstanceName)
		fmt.Printf("  Disk path: %s\n", op.DiskPath)
		fmt.Printf("  Backup path: %s\n", op.BackupPath)
		fmt.Println("  Manual intervention required.")
	case vm.ActionCancel:
		fmt.Printf("Cancelling operation %s...\n", op.OperationID)
		if err := vm.DeleteOperation(op.OperationID); err != nil {
			fmt.Printf("Failed to cancel: %v\n", err)
		} else {
			fmt.Println("Operation cancelled.")
		}
	}
}

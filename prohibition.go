package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/aerth/mostly/mllm"
)

// Approval is a request to approve a tool for confirmation
type Approval struct {
	uuid.UUID
	Approved bool
	From     string
}

// ApprovalRequest is a request to approve a tool for confirmations
type ApprovalRequest struct {
	uuid.UUID
	Reason string
}

// createApprovalRequest creates a new approval request
func createApprovalRequest(reason string) ApprovalRequest {
	x := ApprovalRequest{UUID: uuid.New(), Reason: reason}
	approvals.mu.Lock()
	defer approvals.mu.Unlock()
	approvals.pending[x.UUID] = reason
	return x
}

// isResolved checks if an approval is resolved
func isResolved(id uuid.UUID) bool {
	approvals.mu.Lock()
	defer approvals.mu.Unlock()
	_, ok := approvals.approved[id]
	return ok
}

// getResolved returns an approval if it is resolved
func getResolved(id uuid.UUID) Approval {
	approvals.mu.Lock()
	defer approvals.mu.Unlock()
	approval, _ := approvals.approved[id]
	return approval
}

// doApproval sets an existing approval Approved to true.
func doApproval(from string, id uuid.UUID, approve bool) bool {
	approvals.mu.Lock()
	defer approvals.mu.Unlock()
	_, ok := approvals.pending[id]
	if ok {
		approvals.approved[id] = Approval{From: from, UUID: id, Approved: approve}
	}
	return ok
}

// for now lets just let it grow
var approvals = struct {
	mu               sync.Mutex
	pending          map[uuid.UUID]string   // reason
	approved         map[uuid.UUID]Approval // from, yes/no
	allowedToolNames []string               // in [Flags]. empty = all
	needsApprovals   []string               // tool names, in [startGen]. empty = none
}{
	pending:  map[uuid.UUID]string{},
	approved: map[uuid.UUID]Approval{},
}

// FilterTools filters out tools that are not allowed based on the current approval state.
func FilterTools(v []mllm.Tool) mllm.Tools {
	return slices.DeleteFunc(slices.Clone(v), IsNotAllowedTool)
}

func IsNotAllowedToolSpec(v json.RawMessage) bool {
	t := mllm.Tool{Spec: v}
	return IsNotAllowedTool(t)
}

// IsNotAllowedTool checks if a tool name is allowed based on the current approval state.
func IsNotAllowedTool(t mllm.Tool) bool {
	a := approvals.allowedToolNames
	if len(a) == 0 {
		return false // no restrictions
	}
	if slices.Contains(a, "none") {
		return true // full restrictions
	}
	name := t.GetName()
	if name == "" {
		return true
	}
	return !slices.Contains(a, name)
}

func requireBashApprovalIfNewb() {
	if len(approvals.allowedToolNames) == 0 || (!slices.Contains(approvals.allowedToolNames, "run_bash")) {
		println("\nTo install tools, clone https://github.com/aerth/orchard-tools\nThen, use ORCHARD_TOOLS=/path/to/otools")
		println("Because no ORCHARD_TOOLS directory is configured, shell confirmation will be required for this session.")
		println("To change this, add explicit flag: ( --tool run_bash ) to proceed without confirmations.")
		for i := range 5 {
			time.Sleep(time.Second * 2)
			fmt.Printf("Starting a \"Hello World\" greeting in %d..\n", 10-(i*2))
		}
		// no script tools. assume first-time user and enable confirmation for run_bash
		// test with -e none
		approvals.needsApprovals = append(approvals.needsApprovals, "run_bash")
		fmt.Println()
	}
}

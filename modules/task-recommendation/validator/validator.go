package validator

import (
	"fmt"
	"strings"
)

// DepKind classifies how a dependency relates to a capability.
type DepKind string

const (
	DepRequired    DepKind = "required"
	DepOptional    DepKind = "optional"
	DepConditional DepKind = "conditional"
)

// DependencyEdge models a directed dependency between two canonical capabilities.
type DependencyEdge struct {
	Capability string  `json:"capability"`
	DependsOn  string  `json:"depends_on"`
	Kind       DepKind `json:"kind"`
	Condition  string  `json:"condition,omitempty"`
	Reason     string  `json:"reason"`
}

// DependencyGraph holds configurable capability dependency edges.
type DependencyGraph struct {
	Edges []DependencyEdge `json:"edges"`
}

// Contract describes a capability's I/O contract and side effects.
type Contract struct {
	Capability      string   `json:"capability"`
	AccessMode      string   `json:"access_mode"` // READ or WRITE
	RequiredInputs  []string `json:"required_inputs"`
	ProvidedOutputs []string `json:"provided_outputs"`
	SideEffects     []string `json:"side_effects,omitempty"`
}

// ValidationStatus represents the overall readiness of a selected capability set.
type ValidationStatus string

const (
	StatusComplete             ValidationStatus = "complete"
	StatusIncomplete           ValidationStatus = "incomplete"
	StatusRequiresConfirmation ValidationStatus = "requires_confirmation"
	StatusUnknown              ValidationStatus = "unknown"
)

// ValidationResult is the deterministic output of ValidateTask.
type ValidationResult struct {
	Status              ValidationStatus `json:"status"`
	MissingCapabilities []string         `json:"missing_capabilities,omitempty"`
	MissingDependencies []string         `json:"missing_dependencies,omitempty"`
	ContractIssues      []string         `json:"contract_issues,omitempty"`
	ExecutionRisks      []string         `json:"execution_risks,omitempty"`
	Explanation         string           `json:"explanation"`
}

// DefaultDependencyGraph returns the default configurable dependency graph.
func DefaultDependencyGraph() DependencyGraph {
	return DependencyGraph{
		Edges: []DependencyEdge{
			{
				Capability: "shopee.get_order_detail",
				DependsOn:  "shopee.get_order_list",
				Kind:       DepRequired,
				Reason:     "get_order_detail requires order_sn values from get_order_list",
			},
			{
				Capability: "shopee.get_escrow_detail",
				DependsOn:  "shopee.get_order_list",
				Kind:       DepRequired,
				Reason:     "get_escrow_detail requires order_sn from get_order_list",
			},
			{
				Capability: "shopee.get_item_base_info",
				DependsOn:  "shopee.get_item_list",
				Kind:       DepRequired,
				Reason:     "get_item_base_info requires item_id values from get_item_list",
			},
			{
				Capability: "shopee.update_stock",
				DependsOn:  "shopee.get_item_list",
				Kind:       DepOptional,
				Reason:     "item_id may be looked up via get_item_list if not provided",
			},
			{
				Capability: "shopee.update_price",
				DependsOn:  "shopee.get_item_list",
				Kind:       DepOptional,
				Reason:     "item_id may be looked up via get_item_list if not provided",
			},
		},
	}
}

// DefaultContracts returns typed I/O contracts for known capabilities.
func DefaultContracts() map[string]Contract {
	return map[string]Contract{
		"shopee.get_order_list": {
			Capability:      "shopee.get_order_list",
			AccessMode:      "READ",
			RequiredInputs:  []string{"time_range_field", "time_from", "time_to", "page_size"},
			ProvidedOutputs: []string{"order_sn", "order_status"},
		},
		"shopee.get_order_detail": {
			Capability:      "shopee.get_order_detail",
			AccessMode:      "READ",
			RequiredInputs:  []string{"order_sn_list"},
			ProvidedOutputs: []string{"order_sn", "total_amount", "item_list", "buyer_username"},
		},
		"shopee.get_escrow_detail": {
			Capability:      "shopee.get_escrow_detail",
			AccessMode:      "READ",
			RequiredInputs:  []string{"order_sn"},
			ProvidedOutputs: []string{"escrow_amount", "commission_fee", "service_fee"},
		},
		"shopee.get_item_list": {
			Capability:      "shopee.get_item_list",
			AccessMode:      "READ",
			RequiredInputs:  []string{"offset", "page_size", "item_status"},
			ProvidedOutputs: []string{"item_id", "item_status"},
		},
		"shopee.get_item_base_info": {
			Capability:      "shopee.get_item_base_info",
			AccessMode:      "READ",
			RequiredInputs:  []string{"item_id_list"},
			ProvidedOutputs: []string{"item_id", "item_name", "item_sku"},
		},
		"shopee.update_stock": {
			Capability:      "shopee.update_stock",
			AccessMode:      "WRITE",
			RequiredInputs:  []string{"item_id", "stock_list"},
			ProvidedOutputs: []string{"success_list", "failure_list"},
			SideEffects:     []string{"Modifies live Shopee product stock"},
		},
		"postgres.inspect_database": {
			Capability:      "postgres.inspect_database",
			AccessMode:      "READ",
			ProvidedOutputs: []string{"schemas", "tables", "columns"},
		},
		"postgres.query": {
			Capability:      "postgres.query",
			AccessMode:      "READ",
			RequiredInputs:  []string{"sql"},
			ProvidedOutputs: []string{"columns", "rows"},
		},
		"postgres.upsert": {
			Capability:      "postgres.upsert",
			AccessMode:      "WRITE",
			RequiredInputs:  []string{"table", "conflict_columns", "rows"},
			ProvidedOutputs: []string{"rows_affected"},
			SideEffects:     []string{"Inserts or updates rows in PostgreSQL"},
		},
		"postgres.update": {
			Capability:      "postgres.update",
			AccessMode:      "WRITE",
			RequiredInputs:  []string{"sql"},
			ProvidedOutputs: []string{"rows_affected"},
			SideEffects:     []string{"Updates rows in PostgreSQL"},
		},
		"postgres.delete": {
			Capability:      "postgres.delete",
			AccessMode:      "WRITE",
			RequiredInputs:  []string{"sql"},
			ProvidedOutputs: []string{"rows_affected"},
			SideEffects:     []string{"Deletes rows from PostgreSQL"},
		},
		"slack.send_message": {
			Capability:      "slack.send_message",
			AccessMode:      "WRITE",
			RequiredInputs:  []string{"channel", "text"},
			ProvidedOutputs: []string{"ts"},
			SideEffects:     []string{"Posts a message to a Slack channel"},
		},
	}
}

// ValidateTask deterministically validates selected capabilities against
// the dependency graph and capability contracts without mutating the selection.
func ValidateTask(_ string, selected []string, graph DependencyGraph, contracts map[string]Contract) ValidationResult {
	if len(selected) == 0 {
		return ValidationResult{
			Status:      StatusIncomplete,
			Explanation: "No capabilities were selected to execute the task.",
		}
	}

	selectedSet := make(map[string]bool, len(selected))
	for _, s := range selected {
		selectedSet[strings.ToLower(strings.TrimSpace(s))] = true
	}

	var missingDeps []string
	var contractIssues []string
	var risks []string
	hasUnknown := false
	hasWrite := false

	for capID := range selectedSet {
		c, ok := contracts[capID]
		if !ok {
			hasUnknown = true
			contractIssues = append(contractIssues, fmt.Sprintf("unknown contract for capability %q", capID))
			continue
		}
		if c.AccessMode == "WRITE" {
			hasWrite = true
			risks = append(risks, c.SideEffects...)
		}
	}

	for _, edge := range graph.Edges {
		if !selectedSet[edge.Capability] {
			continue
		}
		if edge.Kind == DepRequired && !selectedSet[edge.DependsOn] {
			missingDeps = append(missingDeps, fmt.Sprintf("%s requires %s (%s)", edge.Capability, edge.DependsOn, edge.Reason))
		}
	}

	if len(missingDeps) > 0 {
		return ValidationResult{
			Status:              StatusIncomplete,
			MissingDependencies: missingDeps,
			ContractIssues:      contractIssues,
			ExecutionRisks:      risks,
			Explanation:         "One or more required capability dependencies are missing.",
		}
	}
	if hasUnknown {
		return ValidationResult{
			Status:         StatusUnknown,
			ContractIssues: contractIssues,
			ExecutionRisks: risks,
			Explanation:    "One or more selected capabilities lack a known contract.",
		}
	}
	if hasWrite {
		return ValidationResult{
			Status:         StatusRequiresConfirmation,
			ExecutionRisks: risks,
			Explanation:    "All required dependencies are satisfied, but the plan includes WRITE operations with side effects.",
		}
	}
	return ValidationResult{
		Status:      StatusComplete,
		Explanation: "All required dependencies and capability contracts are satisfied.",
	}
}

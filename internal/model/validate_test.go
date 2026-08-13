package model

import (
	"encoding/json"
	"os"
	"testing"
)

func TestInvalidFixturesAreActuallyRejected(t *testing.T) {
	data, err := os.ReadFile(fixturePath("model-invalid.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name                string          `json:"name"`
			Model               string          `json:"model"`
			Value               json.RawMessage `json:"value"`
			SemanticExpectation string          `json:"semanticExpectation"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, item := range fixture.Cases {
		t.Run(item.Name, func(t *testing.T) {
			if item.SemanticExpectation != "reject" {
				t.Fatalf("semantic expectation = %q, want reject", item.SemanticExpectation)
			}
			if err := ValidateFixture(item.Model, item.Value); err == nil {
				t.Fatalf("%s fixture was accepted", item.Model)
			}
		})
	}
}

func TestProtocolPathRulesIncludeSchemaAuditCases(t *testing.T) {
	for _, invalid := range []string{"", ".", "..", "/leading", "trailing/", "a//b", "a/./b", "a/../b", `a\b`} {
		if err := ValidateProtocolPath(invalid); err == nil {
			t.Errorf("invalid protocol path accepted: %q", invalid)
		}
	}
}

func TestGoldenArtifactsAreCompleteAndValid(t *testing.T) {
	if err := ValidateGoldenArtifacts(fixturePath("artifacts.json")); err != nil {
		t.Fatal(err)
	}
}

func TestValidOperationForms(t *testing.T) {
	hash := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	tests := []Operation{
		{OperationID: "write", Action: "write", TargetEndpoint: "right", Path: "a.txt", SourceEndpoint: "left", SourcePath: "a.txt", Expected: ExpectedState{Kind: "absent"}, TargetHash: hash, DependsOn: []string{}},
		{OperationID: "keep", Action: "keep-both", TargetEndpoint: "right", Path: "a.left.txt", SourceEndpoint: "left", SourcePath: "a.txt", Expected: ExpectedState{Kind: "absent"}, TargetHash: hash, DependsOn: []string{}},
		{OperationID: "mkdir", Action: "mkdir", TargetEndpoint: "right", Path: "folder", Expected: ExpectedState{Kind: "absent"}, DependsOn: []string{}},
		{OperationID: "delete", Action: "delete", TargetEndpoint: "right", Path: "a.txt", Expected: ExpectedState{Kind: "file", ContentHash: hash}, DependsOn: []string{}, DeletionEvidence: &DeletionEvidence{BaselinePresent: true, OtherEndpointMatches: true, WithinBudget: true}},
	}
	for _, operation := range tests {
		if err := operation.Validate(); err != nil {
			t.Errorf("%s rejected: %v", operation.Action, err)
		}
	}
}

func TestValidReceiptStateCombinations(t *testing.T) {
	hash := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	tests := []Receipt{
		{SchemaVersion: "v0", ReceiptID: "running", ChangesetID: hash, Status: "running", OperationResults: []OperationResult{}, Verification: Verification{Status: "pending"}, BaselineCommitted: false},
		{SchemaVersion: "v0", ReceiptID: "success", ChangesetID: hash, Status: "succeeded", OperationResults: []OperationResult{{OperationID: "op", Status: "succeeded", Replayed: true}}, Verification: Verification{Status: "passed"}, BaselineCommitted: true},
		{SchemaVersion: "v0", ReceiptID: "failure", ChangesetID: hash, Status: "failed", OperationResults: []OperationResult{{OperationID: "op", Status: "failed", ErrorCode: "adapter-failure"}}, Verification: Verification{Status: "failed"}, BaselineCommitted: false},
		{SchemaVersion: "v0", ReceiptID: "partial", ChangesetID: hash, Status: "partial", OperationResults: []OperationResult{{OperationID: "op", Status: "succeeded"}}, Verification: Verification{Status: "pending"}, BaselineCommitted: false},
	}
	for _, receipt := range tests {
		if err := receipt.Validate(); err != nil {
			t.Errorf("%s rejected: %v", receipt.Status, err)
		}
	}
}

func TestValidDiscriminatedEnvelopes(t *testing.T) {
	falseValue := false
	messages := []AdapterMessage{
		{ProtocolVersion: "v0", MessageType: "request", RequestID: "request", Method: "scan", Payload: json.RawMessage(`{}`)},
		{ProtocolVersion: "v0", MessageType: "response", RequestID: "request", Payload: json.RawMessage(`{}`)},
		{ProtocolVersion: "v0", MessageType: "error", RequestID: "request", Error: &ProtocolError{Code: "provider-temporary", Message: "fictional outage", Temporary: true}},
	}
	for _, message := range messages {
		if err := message.Validate(); err != nil {
			t.Errorf("%s rejected: %v", message.MessageType, err)
		}
	}
	results := []CLIResult{
		{SchemaVersion: "v0", Command: "version", Success: true, ExitCode: 0, Versions: &Versions{Program: "0.1.0-pre-alpha", Schema: "v0", AdapterProtocol: "v0"}},
		{SchemaVersion: "v0", Command: "plan", Success: true, ExitCode: 0, Blocked: &falseValue, Result: json.RawMessage(`{"changesetId":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)},
		{SchemaVersion: "v0", Command: "apply", Success: false, ExitCode: 5, Error: &CLIError{Code: "state-drift", Message: "fixture state changed"}},
	}
	for _, result := range results {
		if err := result.Validate(); err != nil {
			t.Errorf("%s result rejected: %v", result.Command, err)
		}
	}
}

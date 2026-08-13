// Package model defines SyncLoom's internal Go representation of the v0 wire
// contracts. The stable surface is the JSON schema, not this package.
package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const VersionV0 = "v0"

type Extensions map[string]json.RawMessage

type EndpointConfig struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	Root          string     `json:"root"`
	CredentialRef string     `json:"credentialRef,omitempty"`
	Extensions    Extensions `json:"extensions,omitempty"`
}

type EndpointPair[T any] struct {
	Left  T `json:"left"`
	Right T `json:"right"`
}

type StateConfig struct {
	Location   string     `json:"location"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type SafetyConfig struct {
	MaxDeleteCount   int        `json:"maxDeleteCount"`
	MaxDeletePercent float64    `json:"maxDeletePercent"`
	FollowLinks      bool       `json:"followLinks"`
	Extensions       Extensions `json:"extensions,omitempty"`
}

type Config struct {
	SchemaVersion string                       `json:"schemaVersion"`
	Endpoints     EndpointPair[EndpointConfig] `json:"endpoints"`
	State         StateConfig                  `json:"state"`
	Safety        SafetyConfig                 `json:"safety"`
	Extensions    Extensions                   `json:"extensions,omitempty"`
}

type EndpointIdentity struct {
	ID              string     `json:"id"`
	Kind            string     `json:"kind"`
	RootFingerprint string     `json:"rootFingerprint"`
	Extensions      Extensions `json:"extensions,omitempty"`
}

type EntryKind string

const (
	EntryFile      EntryKind = "file"
	EntryDirectory EntryKind = "directory"
)

type Entry struct {
	Path        string     `json:"path"`
	Kind        EntryKind  `json:"kind"`
	ContentHash string     `json:"contentHash,omitempty"`
	Size        *int64     `json:"size,omitempty"`
	MIMEHint    string     `json:"mimeHint,omitempty"`
	References  []string   `json:"references,omitempty"`
	Extensions  Extensions `json:"extensions,omitempty"`
}

type Baseline struct {
	SchemaVersion string                         `json:"schemaVersion"`
	BaselineID    string                         `json:"baselineId"`
	Endpoints     EndpointPair[EndpointIdentity] `json:"endpoints"`
	Entries       []Entry                        `json:"entries"`
	Extensions    Extensions                     `json:"extensions,omitempty"`
}

type EndpointPrecondition struct {
	EndpointID string     `json:"endpointId"`
	SnapshotID string     `json:"snapshotId"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type ExpectedState struct {
	Kind        string     `json:"kind"`
	ContentHash string     `json:"contentHash,omitempty"`
	Extensions  Extensions `json:"extensions,omitempty"`
}

type DeletionEvidence struct {
	BaselinePresent      bool       `json:"baselinePresent"`
	OtherEndpointMatches bool       `json:"otherEndpointMatches"`
	WithinBudget         bool       `json:"withinBudget"`
	Extensions           Extensions `json:"extensions,omitempty"`
}

type Operation struct {
	OperationID      string            `json:"operationId"`
	Action           string            `json:"action"`
	TargetEndpoint   string            `json:"targetEndpoint"`
	Path             string            `json:"path"`
	SourceEndpoint   string            `json:"sourceEndpoint,omitempty"`
	SourcePath       string            `json:"sourcePath,omitempty"`
	Expected         ExpectedState     `json:"expected"`
	TargetHash       string            `json:"targetHash,omitempty"`
	DependsOn        []string          `json:"dependsOn"`
	DeletionEvidence *DeletionEvidence `json:"deletionEvidence,omitempty"`
	Extensions       Extensions        `json:"extensions,omitempty"`
}

type Conflict struct {
	ConflictID string     `json:"conflictId"`
	Path       string     `json:"path"`
	Kind       string     `json:"kind"`
	Reason     string     `json:"reason"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type Blocker struct {
	BlockerID  string     `json:"blockerId"`
	Kind       string     `json:"kind"`
	Reason     string     `json:"reason"`
	ConflictID string     `json:"conflictId,omitempty"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type MediaImpact struct {
	MediaPath    string     `json:"mediaPath"`
	MIMEHint     string     `json:"mimeHint,omitempty"`
	ReferencedBy []string   `json:"referencedBy"`
	Extensions   Extensions `json:"extensions,omitempty"`
}

type Changeset struct {
	SchemaVersion string                             `json:"schemaVersion"`
	ChangesetID   string                             `json:"changesetId"`
	BaselineID    string                             `json:"baselineId"`
	Preconditions EndpointPair[EndpointPrecondition] `json:"preconditions"`
	Operations    []Operation                        `json:"operations"`
	Conflicts     []Conflict                         `json:"conflicts"`
	Blockers      []Blocker                          `json:"blockers"`
	Blocked       bool                               `json:"blocked"`
	MediaImpacts  []MediaImpact                      `json:"mediaImpacts,omitempty"`
	Extensions    Extensions                         `json:"extensions,omitempty"`
}

type OperationResult struct {
	OperationID string     `json:"operationId"`
	Status      string     `json:"status"`
	Replayed    bool       `json:"replayed"`
	ErrorCode   string     `json:"errorCode,omitempty"`
	Extensions  Extensions `json:"extensions,omitempty"`
}

type Verification struct {
	Status     string     `json:"status"`
	Details    string     `json:"details,omitempty"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type Receipt struct {
	SchemaVersion     string            `json:"schemaVersion"`
	ReceiptID         string            `json:"receiptId"`
	ChangesetID       string            `json:"changesetId"`
	Status            string            `json:"status"`
	OperationResults  []OperationResult `json:"operationResults"`
	Verification      Verification      `json:"verification"`
	BaselineCommitted bool              `json:"baselineCommitted"`
	Extensions        Extensions        `json:"extensions,omitempty"`
}

type ProtocolError struct {
	Code       string     `json:"code"`
	Message    string     `json:"message"`
	Temporary  bool       `json:"temporary"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type AdapterMessage struct {
	ProtocolVersion string          `json:"protocolVersion"`
	MessageType     string          `json:"messageType"`
	RequestID       string          `json:"requestId"`
	Method          string          `json:"method,omitempty"`
	Payload         json.RawMessage `json:"payload,omitempty"`
	Error           *ProtocolError  `json:"error,omitempty"`
	Extensions      Extensions      `json:"extensions,omitempty"`
}

type CLIError struct {
	Code       string     `json:"code"`
	Message    string     `json:"message"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type Versions struct {
	Program         string     `json:"program"`
	Schema          string     `json:"schema"`
	AdapterProtocol string     `json:"adapterProtocol"`
	Extensions      Extensions `json:"extensions,omitempty"`
}

type CLIResult struct {
	SchemaVersion string          `json:"schemaVersion"`
	Command       string          `json:"command"`
	Success       bool            `json:"success"`
	ExitCode      int             `json:"exitCode"`
	Blocked       *bool           `json:"blocked,omitempty"`
	Result        json.RawMessage `json:"result,omitempty"`
	Error         *CLIError       `json:"error,omitempty"`
	Versions      *Versions       `json:"versions,omitempty"`
	Extensions    Extensions      `json:"extensions,omitempty"`
}

// StrictUnmarshal applies the schema's default unknown-field rejection to a
// Go model. Full JSON Schema validation remains outside T2's zero-dependency scope.
func StrictUnmarshal(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func ValidateProtocolPath(path string) error {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "\\") {
		return fmt.Errorf("path %q must be endpoint-relative and use / separators", path)
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("path %q contains an invalid segment", path)
		}
	}
	return nil
}

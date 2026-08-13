package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

var stableErrorCodes = map[string]bool{
	"precondition-failed": true,
	"adapter-failure":     true,
	"verification-failed": true,
	"internal-error":      true,
}

func requireVersion(version string) error {
	if version != VersionV0 {
		return fmt.Errorf("version must be %q", VersionV0)
	}
	return nil
}

func requireString(name, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}

func validateHash(value string) error {
	if len(value) != len("sha256:")+64 || !strings.HasPrefix(value, "sha256:") {
		return errors.New("hash must use sha256 and 64 lowercase hexadecimal digits")
	}
	for _, char := range value[len("sha256:"):] {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return errors.New("hash must use sha256 and 64 lowercase hexadecimal digits")
		}
	}
	return nil
}

func validateJSONObject(data json.RawMessage) error {
	if len(data) == 0 {
		return errors.New("JSON object is required")
	}
	var value map[string]json.RawMessage
	if err := json.Unmarshal(data, &value); err != nil || value == nil {
		return errors.New("value must be a JSON object")
	}
	return nil
}

func (endpoint EndpointConfig) Validate() error {
	if err := requireString("endpoint.id", endpoint.ID); err != nil {
		return err
	}
	if err := requireString("endpoint.kind", endpoint.Kind); err != nil {
		return err
	}
	return requireString("endpoint.root", endpoint.Root)
}

func (config Config) Validate() error {
	if err := requireVersion(config.SchemaVersion); err != nil {
		return err
	}
	if err := config.Endpoints.Left.Validate(); err != nil {
		return fmt.Errorf("left endpoint: %w", err)
	}
	if err := config.Endpoints.Right.Validate(); err != nil {
		return fmt.Errorf("right endpoint: %w", err)
	}
	if config.Endpoints.Left.ID == config.Endpoints.Right.ID {
		return errors.New("endpoint ids must be distinct")
	}
	if err := requireString("state.location", config.State.Location); err != nil {
		return err
	}
	if config.Safety.MaxDeleteCount < 0 || config.Safety.MaxDeletePercent < 0 || config.Safety.MaxDeletePercent > 100 {
		return errors.New("delete limits are outside the allowed range")
	}
	if config.Safety.FollowLinks {
		return errors.New("followLinks must be false in v0")
	}
	return nil
}

func (identity EndpointIdentity) Validate() error {
	if err := requireString("endpoint identity id", identity.ID); err != nil {
		return err
	}
	if err := requireString("endpoint identity kind", identity.Kind); err != nil {
		return err
	}
	return requireString("rootFingerprint", identity.RootFingerprint)
}

func (entry Entry) Validate() error {
	if err := ValidateProtocolPath(entry.Path); err != nil {
		return err
	}
	for _, reference := range entry.References {
		if err := ValidateProtocolPath(reference); err != nil {
			return fmt.Errorf("reference: %w", err)
		}
	}
	for index, reference := range entry.References {
		for prior := 0; prior < index; prior++ {
			if entry.References[prior] == reference {
				return errors.New("entry references must be unique")
			}
		}
	}
	switch entry.Kind {
	case EntryFile:
		if err := validateHash(entry.ContentHash); err != nil {
			return fmt.Errorf("file contentHash: %w", err)
		}
		if entry.Size == nil || *entry.Size < 0 {
			return errors.New("file size must be present and non-negative")
		}
	case EntryDirectory:
		if entry.ContentHash != "" || entry.Size != nil || entry.MIMEHint != "" || len(entry.References) != 0 {
			return errors.New("directory cannot carry file-only fields")
		}
	default:
		return errors.New("entry kind must be file or directory")
	}
	return nil
}

func (baseline Baseline) Validate() error {
	if err := requireVersion(baseline.SchemaVersion); err != nil {
		return err
	}
	if err := requireString("baselineId", baseline.BaselineID); err != nil {
		return err
	}
	if err := baseline.Endpoints.Left.Validate(); err != nil {
		return err
	}
	if err := baseline.Endpoints.Right.Validate(); err != nil {
		return err
	}
	if baseline.Endpoints.Left.ID == baseline.Endpoints.Right.ID {
		return errors.New("baseline endpoint ids must be distinct")
	}
	seen := map[string]bool{}
	for _, entry := range baseline.Entries {
		if err := entry.Validate(); err != nil {
			return fmt.Errorf("entry %q: %w", entry.Path, err)
		}
		if seen[entry.Path] {
			return fmt.Errorf("duplicate baseline path %q", entry.Path)
		}
		seen[entry.Path] = true
	}
	return nil
}

func (expected ExpectedState) Validate() error {
	switch expected.Kind {
	case "file":
		if err := validateHash(expected.ContentHash); err != nil {
			return fmt.Errorf("expected file contentHash: %w", err)
		}
	case "absent", "directory":
		if expected.ContentHash != "" {
			return fmt.Errorf("expected %s state cannot carry contentHash", expected.Kind)
		}
	default:
		return errors.New("expected.kind must be absent, file, or directory")
	}
	return nil
}

func (operation Operation) Validate() error {
	if err := requireString("operationId", operation.OperationID); err != nil {
		return err
	}
	if operation.TargetEndpoint != "left" && operation.TargetEndpoint != "right" {
		return errors.New("targetEndpoint must be left or right")
	}
	if err := ValidateProtocolPath(operation.Path); err != nil {
		return err
	}
	if err := operation.Expected.Validate(); err != nil {
		return err
	}
	hasSource := operation.SourceEndpoint != "" || operation.SourcePath != ""
	validSource := (operation.SourceEndpoint == "left" || operation.SourceEndpoint == "right") && operation.SourceEndpoint != operation.TargetEndpoint && operation.SourcePath != ""
	if operation.SourcePath != "" {
		if err := ValidateProtocolPath(operation.SourcePath); err != nil {
			return fmt.Errorf("sourcePath: %w", err)
		}
	}
	switch operation.Action {
	case "write":
		if !validSource || !hasSource {
			return errors.New("write requires an opposite sourceEndpoint and sourcePath")
		}
		if operation.Expected.Kind != "absent" && operation.Expected.Kind != "file" {
			return errors.New("write expected.kind must be absent or file")
		}
		if err := validateHash(operation.TargetHash); err != nil {
			return fmt.Errorf("write targetHash: %w", err)
		}
		if operation.DeletionEvidence != nil {
			return errors.New("write cannot carry deletionEvidence")
		}
	case "keep-both":
		if !validSource || !hasSource {
			return errors.New("keep-both requires an opposite sourceEndpoint and sourcePath")
		}
		if operation.Expected.Kind != "absent" {
			return errors.New("keep-both requires expected.kind absent")
		}
		if err := validateHash(operation.TargetHash); err != nil {
			return fmt.Errorf("keep-both targetHash: %w", err)
		}
		if operation.DeletionEvidence != nil {
			return errors.New("keep-both cannot carry deletionEvidence")
		}
	case "mkdir":
		if hasSource || operation.TargetHash != "" || operation.DeletionEvidence != nil {
			return errors.New("mkdir cannot carry source, targetHash, or deletionEvidence")
		}
		if operation.Expected.Kind != "absent" {
			return errors.New("mkdir requires expected.kind absent")
		}
	case "delete":
		if hasSource || operation.TargetHash != "" {
			return errors.New("delete cannot carry source or targetHash")
		}
		if operation.Expected.Kind != "file" && operation.Expected.Kind != "directory" {
			return errors.New("delete requires an existing file or directory precondition")
		}
		evidence := operation.DeletionEvidence
		if evidence == nil || !evidence.BaselinePresent || !evidence.OtherEndpointMatches || !evidence.WithinBudget {
			return errors.New("delete requires complete deletionEvidence")
		}
	default:
		return errors.New("unsupported operation action")
	}
	return nil
}

func (changeset Changeset) Validate() error {
	if err := requireVersion(changeset.SchemaVersion); err != nil {
		return err
	}
	if err := validateHash(changeset.ChangesetID); err != nil {
		return fmt.Errorf("changesetId: %w", err)
	}
	if err := requireString("baselineId", changeset.BaselineID); err != nil {
		return err
	}
	for side, precondition := range map[string]EndpointPrecondition{"left": changeset.Preconditions.Left, "right": changeset.Preconditions.Right} {
		if precondition.EndpointID == "" || precondition.SnapshotID == "" {
			return fmt.Errorf("%s precondition requires endpointId and snapshotId", side)
		}
	}
	operations := map[string]Operation{}
	for _, operation := range changeset.Operations {
		if err := operation.Validate(); err != nil {
			return fmt.Errorf("operation %q: %w", operation.OperationID, err)
		}
		if _, exists := operations[operation.OperationID]; exists {
			return fmt.Errorf("duplicate operationId %q", operation.OperationID)
		}
		operations[operation.OperationID] = operation
	}
	for id, operation := range operations {
		seenDependencies := map[string]bool{}
		for _, dependency := range operation.DependsOn {
			if seenDependencies[dependency] {
				return fmt.Errorf("operation %q repeats dependency %q", id, dependency)
			}
			seenDependencies[dependency] = true
			if dependency == id {
				return fmt.Errorf("operation %q depends on itself", id)
			}
			if _, exists := operations[dependency]; !exists {
				return fmt.Errorf("operation %q depends on unknown operation %q", id, dependency)
			}
		}
	}
	visiting, visited := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if visiting[id] {
			return errors.New("operation dependency graph contains a cycle")
		}
		if visited[id] {
			return nil
		}
		visiting[id] = true
		for _, dependency := range operations[id].DependsOn {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		visiting[id], visited[id] = false, true
		return nil
	}
	for id := range operations {
		if err := visit(id); err != nil {
			return err
		}
	}
	conflicts := map[string]bool{}
	for _, conflict := range changeset.Conflicts {
		if conflict.ConflictID == "" || conflict.Reason == "" {
			return errors.New("conflict requires conflictId and reason")
		}
		if err := ValidateProtocolPath(conflict.Path); err != nil {
			return err
		}
		if conflicts[conflict.ConflictID] {
			return fmt.Errorf("duplicate conflictId %q", conflict.ConflictID)
		}
		kinds := map[string]bool{"text-diverged": true, "type-change": true, "delete-modify": true, "keep-both-collision": true}
		if !kinds[conflict.Kind] {
			return errors.New("unsupported conflict kind")
		}
		conflicts[conflict.ConflictID] = true
	}
	if changeset.Blocked != (len(changeset.Blockers) > 0) {
		return errors.New("blocked must equal whether blockers is non-empty")
	}
	blockedConflicts := map[string]bool{}
	blockerIDs := map[string]bool{}
	for _, blocker := range changeset.Blockers {
		if blocker.BlockerID == "" || blocker.Reason == "" || blockerIDs[blocker.BlockerID] {
			return errors.New("blockers require unique blockerId and a reason")
		}
		blockerIDs[blocker.BlockerID] = true
		switch blocker.Kind {
		case "conflict":
			if !conflicts[blocker.ConflictID] {
				return errors.New("conflict blocker must reference an existing conflict")
			}
			blockedConflicts[blocker.ConflictID] = true
		case "delete-budget", "precondition-drift", "capability":
			if blocker.ConflictID != "" {
				return errors.New("non-conflict blocker cannot carry conflictId")
			}
		default:
			return errors.New("unsupported blocker kind")
		}
	}
	for conflictID := range conflicts {
		if !blockedConflicts[conflictID] {
			return fmt.Errorf("conflict %q requires a conflict blocker", conflictID)
		}
	}
	for _, impact := range changeset.MediaImpacts {
		if err := ValidateProtocolPath(impact.MediaPath); err != nil {
			return err
		}
		seenReferences := map[string]bool{}
		for _, reference := range impact.ReferencedBy {
			if err := ValidateProtocolPath(reference); err != nil {
				return err
			}
			if seenReferences[reference] {
				return errors.New("media impact references must be unique")
			}
			seenReferences[reference] = true
		}
	}
	return nil
}

func (result OperationResult) Validate() error {
	if result.OperationID == "" {
		return errors.New("operation result requires operationId")
	}
	switch result.Status {
	case "succeeded":
		if result.ErrorCode != "" {
			return errors.New("succeeded result cannot carry errorCode")
		}
	case "failed":
		if !stableErrorCodes[result.ErrorCode] {
			return errors.New("failed result requires a stable errorCode")
		}
	case "skipped":
		if result.ErrorCode != "" {
			return errors.New("skipped result cannot carry errorCode")
		}
	default:
		return errors.New("unsupported operation result status")
	}
	if result.Replayed && result.Status != "succeeded" {
		return errors.New("only succeeded results may be replayed")
	}
	return nil
}

func (receipt Receipt) Validate() error {
	if err := requireVersion(receipt.SchemaVersion); err != nil {
		return err
	}
	if receipt.ReceiptID == "" {
		return errors.New("receiptId is required")
	}
	if err := validateHash(receipt.ChangesetID); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, result := range receipt.OperationResults {
		if err := result.Validate(); err != nil {
			return err
		}
		if seen[result.OperationID] {
			return errors.New("receipt operationId values must be unique")
		}
		seen[result.OperationID] = true
	}
	switch receipt.Status {
	case "running":
		if receipt.Verification.Status != "pending" || receipt.BaselineCommitted {
			return errors.New("running receipt requires pending verification and uncommitted baseline")
		}
	case "succeeded":
		if receipt.Verification.Status != "passed" || !receipt.BaselineCommitted {
			return errors.New("succeeded receipt requires passed verification and committed baseline")
		}
		for _, result := range receipt.OperationResults {
			if result.Status != "succeeded" {
				return errors.New("succeeded receipt cannot contain non-succeeded operation results")
			}
		}
	case "failed", "partial":
		if receipt.Verification.Status != "pending" && receipt.Verification.Status != "failed" {
			return errors.New("failed or partial receipt verification must be pending or failed")
		}
		if receipt.BaselineCommitted {
			return errors.New("failed or partial receipt cannot commit baseline")
		}
	default:
		return errors.New("unsupported receipt status")
	}
	return nil
}

func (protocolError ProtocolError) Validate() error {
	codes := map[string]bool{"invalid-request": true, "unsupported": true, "precondition-failed": true, "provider-temporary": true, "provider-permanent": true, "protocol-failure": true}
	if !codes[protocolError.Code] || protocolError.Message == "" {
		return errors.New("protocol error requires a stable code and message")
	}
	if protocolError.Temporary != (protocolError.Code == "provider-temporary") {
		return errors.New("temporary is true only for provider-temporary")
	}
	return nil
}

func (message AdapterMessage) Validate() error {
	if err := requireVersion(message.ProtocolVersion); err != nil {
		return err
	}
	if message.RequestID == "" {
		return errors.New("requestId is required")
	}
	methods := map[string]bool{"handshake": true, "scan": true, "read": true, "write": true, "delete": true, "verify": true}
	switch message.MessageType {
	case "request":
		if !methods[message.Method] || message.Error != nil {
			return errors.New("request requires a supported method and no error")
		}
		return validateJSONObject(message.Payload)
	case "response":
		if message.Method != "" || message.Error != nil {
			return errors.New("response cannot carry method or error")
		}
		return validateJSONObject(message.Payload)
	case "error":
		if message.Method != "" || len(message.Payload) != 0 || message.Error == nil {
			return errors.New("error message requires error and forbids method and payload")
		}
		return message.Error.Validate()
	default:
		return errors.New("messageType must be request, response, or error")
	}
}

var cliErrorExitCodes = map[string]int{
	"invalid-arguments":              2,
	"incompatible-version":           3,
	"approval-required":              4,
	"plan-blocked":                   4,
	"state-drift":                    5,
	"adapter-failure":                6,
	"partial-or-verification-failed": 7,
	"internal-error":                 8,
}

func (result CLIResult) Validate() error {
	if err := requireVersion(result.SchemaVersion); err != nil {
		return err
	}
	commands := map[string]bool{"version": true, "plan": true, "apply": true, "verify": true}
	if !commands[result.Command] {
		return errors.New("unsupported command")
	}
	if result.Success {
		if result.ExitCode != 0 || result.Error != nil {
			return errors.New("successful result requires exitCode 0 and no error")
		}
		switch result.Command {
		case "version":
			if result.Versions == nil || len(result.Result) != 0 || result.Blocked != nil {
				return errors.New("version success requires only versions")
			}
			if result.Versions.Program == "" || result.Versions.Schema != VersionV0 || result.Versions.AdapterProtocol != VersionV0 {
				return errors.New("invalid version tuple")
			}
		case "plan":
			if result.Versions != nil || result.Blocked == nil {
				return errors.New("plan success requires blocked and forbids versions")
			}
			return validateCLIResultPayload(result.Command, result.Result)
		case "apply", "verify":
			if result.Versions != nil || result.Blocked != nil {
				return errors.New("apply/verify success forbids versions and blocked")
			}
			return validateCLIResultPayload(result.Command, result.Result)
		}
		return nil
	}
	if result.Error == nil || len(result.Result) != 0 || result.Versions != nil || result.Blocked != nil {
		return errors.New("failed result requires only a stable error")
	}
	want, ok := cliErrorExitCodes[result.Error.Code]
	if !ok || want != result.ExitCode || result.Error.Message == "" {
		return errors.New("CLI error code does not match exitCode")
	}
	return nil
}

type cliResultPayload struct {
	ChangesetID string     `json:"changesetId,omitempty"`
	ReceiptID   string     `json:"receiptId,omitempty"`
	Status      string     `json:"status,omitempty"`
	Extensions  Extensions `json:"extensions,omitempty"`
}

func validateCLIResultPayload(command string, data json.RawMessage) error {
	var payload cliResultPayload
	if err := StrictUnmarshal(data, &payload); err != nil {
		return err
	}
	switch command {
	case "plan":
		if err := validateHash(payload.ChangesetID); err != nil || payload.ReceiptID != "" || payload.Status != "" {
			return errors.New("plan result requires only changesetId")
		}
	case "apply":
		if payload.ReceiptID == "" || payload.Status != "succeeded" || payload.ChangesetID != "" {
			return errors.New("apply result requires receiptId and succeeded status")
		}
	case "verify":
		if payload.Status != "verified" || payload.ChangesetID != "" || payload.ReceiptID != "" {
			return errors.New("verify result requires verified status")
		}
	default:
		return errors.New("command has no result payload")
	}
	return nil
}

func ValidateFixture(modelName string, data json.RawMessage) error {
	var target interface{ Validate() error }
	switch modelName {
	case "config":
		target = &Config{}
	case "baseline":
		target = &Baseline{}
	case "baseline-entry":
		target = &Entry{}
	case "changeset":
		target = &Changeset{}
	case "operation":
		target = &Operation{}
	case "receipt":
		target = &Receipt{}
	case "adapterMessage":
		target = &AdapterMessage{}
	case "cliResult":
		target = &CLIResult{}
	default:
		return fmt.Errorf("unknown fixture model %q", modelName)
	}
	if err := StrictUnmarshal(data, target); err != nil {
		return err
	}
	return target.Validate()
}

type ScanSnapshot struct {
	SchemaVersion string     `json:"schemaVersion"`
	EndpointID    string     `json:"endpointId"`
	SnapshotID    string     `json:"snapshotId"`
	Entries       []Entry    `json:"entries"`
	Extensions    Extensions `json:"extensions,omitempty"`
}

func (snapshot ScanSnapshot) Validate() error {
	if err := requireVersion(snapshot.SchemaVersion); err != nil {
		return err
	}
	if snapshot.EndpointID == "" || snapshot.SnapshotID == "" {
		return errors.New("snapshot requires endpointId and snapshotId")
	}
	seen := map[string]bool{}
	for _, entry := range snapshot.Entries {
		if err := entry.Validate(); err != nil {
			return err
		}
		if seen[entry.Path] {
			return errors.New("snapshot paths must be unique")
		}
		seen[entry.Path] = true
	}
	return nil
}

type GoldenArtifact struct {
	FixtureVersion    string       `json:"fixtureVersion"`
	Name              string       `json:"name"`
	Config            Config       `json:"config"`
	Baseline          Baseline     `json:"baseline"`
	Left              ScanSnapshot `json:"left"`
	Right             ScanSnapshot `json:"right"`
	ExpectedChangeset Changeset    `json:"expectedChangeset"`
	ChangesetIDStatus string       `json:"changesetIdStatus"`
	ExpectedReceipt   *Receipt     `json:"expectedReceipt,omitempty"`
	Extensions        Extensions   `json:"extensions,omitempty"`
}

func ValidateGoldenArtifacts(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var fixture struct {
		FixtureVersion string           `json:"fixtureVersion"`
		Artifacts      []GoldenArtifact `json:"artifacts"`
	}
	if err := StrictUnmarshal(data, &fixture); err != nil {
		return err
	}
	if fixture.FixtureVersion != VersionV0 {
		return errors.New("artifact collection fixtureVersion must be v0")
	}
	required := map[string]bool{"left-add": false, "right-add": false, "single-side-modify": false, "both-same-content": false, "text-diverged": false, "binary-both-changed-keep-both": false, "single-side-delete": false, "both-delete": false, "delete-budget-blocked": false, "file-directory-type-change": false, "apply-precondition-drift": false, "apply-retry": false, "readonly-normalization": false, "media-reference-impact": false}
	for _, artifact := range fixture.Artifacts {
		if _, ok := required[artifact.Name]; !ok || required[artifact.Name] {
			return fmt.Errorf("unexpected or duplicate artifact %q", artifact.Name)
		}
		required[artifact.Name] = true
		if artifact.FixtureVersion != VersionV0 || artifact.ChangesetIDStatus != "canonical-v0-rfc8785" {
			return fmt.Errorf("artifact %q has invalid version or ID status", artifact.Name)
		}
		if err := artifact.Config.Validate(); err != nil {
			return fmt.Errorf("artifact %q config: %w", artifact.Name, err)
		}
		if err := artifact.Baseline.Validate(); err != nil {
			return fmt.Errorf("artifact %q baseline: %w", artifact.Name, err)
		}
		if err := artifact.Left.Validate(); err != nil {
			return fmt.Errorf("artifact %q left: %w", artifact.Name, err)
		}
		if err := artifact.Right.Validate(); err != nil {
			return fmt.Errorf("artifact %q right: %w", artifact.Name, err)
		}
		if err := artifact.ExpectedChangeset.Validate(); err != nil {
			return fmt.Errorf("artifact %q changeset: %w", artifact.Name, err)
		}
		if artifact.Config.Endpoints.Left.ID != artifact.Baseline.Endpoints.Left.ID || artifact.Config.Endpoints.Right.ID != artifact.Baseline.Endpoints.Right.ID || artifact.Left.EndpointID != artifact.Config.Endpoints.Left.ID || artifact.Right.EndpointID != artifact.Config.Endpoints.Right.ID {
			return fmt.Errorf("artifact %q endpoint identities do not align", artifact.Name)
		}
		if artifact.ExpectedChangeset.BaselineID != artifact.Baseline.BaselineID || artifact.ExpectedChangeset.Preconditions.Left.EndpointID != artifact.Left.EndpointID || artifact.ExpectedChangeset.Preconditions.Right.EndpointID != artifact.Right.EndpointID || artifact.ExpectedChangeset.Preconditions.Left.SnapshotID != artifact.Left.SnapshotID || artifact.ExpectedChangeset.Preconditions.Right.SnapshotID != artifact.Right.SnapshotID {
			return fmt.Errorf("artifact %q changeset preconditions do not align", artifact.Name)
		}
		if artifact.ExpectedReceipt != nil {
			if err := artifact.ExpectedReceipt.Validate(); err != nil {
				return fmt.Errorf("artifact %q receipt: %w", artifact.Name, err)
			}
			if artifact.ExpectedReceipt.ChangesetID != artifact.ExpectedChangeset.ChangesetID {
				return fmt.Errorf("artifact %q receipt does not reference its changeset", artifact.Name)
			}
		}
	}
	for name, seen := range required {
		if !seen {
			return fmt.Errorf("required artifact missing: %s", name)
		}
	}
	return nil
}

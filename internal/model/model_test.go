package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

type validFixtures struct {
	Config         json.RawMessage `json:"config"`
	Baseline       json.RawMessage `json:"baseline"`
	Changeset      json.RawMessage `json:"changeset"`
	Receipt        json.RawMessage `json:"receipt"`
	AdapterMessage json.RawMessage `json:"adapterMessage"`
	CLIResult      json.RawMessage `json:"cliResult"`
}

func fixturePath(parts ...string) string {
	all := append([]string{"..", "..", "testdata", "golden"}, parts...)
	return filepath.Join(all...)
}

func TestPublicModelsStrictRoundTrip(t *testing.T) {
	data, err := os.ReadFile(fixturePath("model-valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixtures validFixtures
	if err := StrictUnmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		model    string
		data     []byte
		newValue func() any
	}{
		{"config", "config", fixtures.Config, func() any { return &Config{} }},
		{"baseline", "baseline", fixtures.Baseline, func() any { return &Baseline{} }},
		{"changeset", "changeset", fixtures.Changeset, func() any { return &Changeset{} }},
		{"receipt", "receipt", fixtures.Receipt, func() any { return &Receipt{} }},
		{"adapter-message", "adapterMessage", fixtures.AdapterMessage, func() any { return &AdapterMessage{} }},
		{"cli-result", "cliResult", fixtures.CLIResult, func() any { return &CLIResult{} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateFixture(test.model, test.data); err != nil {
				t.Fatalf("valid fixture rejected: %v", err)
			}
			first := test.newValue()
			if err := StrictUnmarshal(test.data, first); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(first)
			if err != nil {
				t.Fatal(err)
			}
			second := test.newValue()
			if err := StrictUnmarshal(encoded, second); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(first, second) {
				t.Fatalf("round trip changed value\nfirst: %#v\nsecond: %#v", first, second)
			}
		})
	}
}

func TestStrictUnmarshalRejectsUnknownCriticalField(t *testing.T) {
	var receipt Receipt
	err := StrictUnmarshal([]byte(`{"schemaVersion":"v0","unexpected":true}`), &receipt)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown-field error, got %v", err)
	}
}

func TestProtocolPathRules(t *testing.T) {
	for _, valid := range []string{"notes/example.md", "media/pixel.png", "a"} {
		if err := ValidateProtocolPath(valid); err != nil {
			t.Errorf("valid path %q: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "/absolute", `notes\example.md`, "../escape", "a//b", "a/./b"} {
		if err := ValidateProtocolPath(invalid); err == nil {
			t.Errorf("invalid path accepted: %q", invalid)
		}
	}
}

func TestDeleteRequiresCompleteEvidence(t *testing.T) {
	op := Operation{OperationID: "op-delete", Action: "delete", TargetEndpoint: "right", Path: "notes/example.md", Expected: ExpectedState{Kind: "file", ContentHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}, DependsOn: []string{}}
	if err := op.Validate(); err == nil {
		t.Fatal("delete without evidence was accepted")
	}
	op.DeletionEvidence = &DeletionEvidence{BaselinePresent: true, OtherEndpointMatches: true, WithinBudget: true}
	if err := op.Validate(); err != nil {
		t.Fatalf("valid delete rejected: %v", err)
	}
}

func TestGoldenScenariosCoverRequiredCases(t *testing.T) {
	data, err := os.ReadFile(fixturePath("scenarios.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenarios []struct {
			Name string `json:"name"`
		} `json:"scenarios"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, scenario := range fixture.Scenarios {
		seen[scenario.Name] = true
	}
	required := []string{"left-add", "right-add", "single-side-modify", "both-same-content", "text-diverged", "binary-both-changed-keep-both", "single-side-delete", "both-delete", "delete-budget-blocked", "file-directory-type-change", "apply-precondition-drift", "apply-retry", "readonly-normalization", "media-reference-impact"}
	for _, name := range required {
		if !seen[name] {
			t.Errorf("required scenario missing: %s", name)
		}
	}
}

func TestChangesetIDGoldenVectors(t *testing.T) {
	data, err := os.ReadFile(fixturePath("changeset-id-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		VectorVersion string                                                 `json:"vectorVersion"`
		Status        string                                                 `json:"status"`
		Vectors       []struct{ Name, SourceJSON, CanonicalUTF8, ID string } `json:"vectors"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.VectorVersion != VersionV0 || fixture.Status != "canonical-v0-rfc8785" || len(fixture.Vectors) < 4 {
		t.Fatal("formal vector metadata or count is invalid")
	}
	for _, vector := range fixture.Vectors {
		if vector.Name == "" || vector.SourceJSON == "" || vector.CanonicalUTF8 == "" || validateHash(vector.ID) != nil {
			t.Errorf("%s: incomplete formal vector", vector.Name)
		}
	}
}

func TestSchemaDocumentsHaveV0URNAndClosedRoot(t *testing.T) {
	names := []string{"config", "baseline", "changeset", "receipt", "adapter-message", "cli-result"}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join("..", "..", "schema", "v0", name+".schema.json"))
		if err != nil {
			t.Fatal(err)
		}
		var document map[string]any
		if err := json.Unmarshal(data, &document); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if document["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
			t.Errorf("%s: wrong dialect", name)
		}
		if document["$id"] != "urn:syncloom:schema:v0:"+name {
			t.Errorf("%s: wrong id %v", name, document["$id"])
		}
		if closed, ok := document["additionalProperties"].(bool); !ok || closed {
			t.Errorf("%s: root must reject unknown members", name)
		}
	}
}

func TestNegativeFixturesCoverEveryPublicModel(t *testing.T) {
	data, err := os.ReadFile(fixturePath("model-invalid.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Model string `json:"model"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, item := range fixture.Cases {
		seen[item.Model] = true
	}
	for _, modelName := range []string{"config", "baseline", "changeset", "receipt", "adapterMessage", "cliResult"} {
		if !seen[modelName] {
			t.Errorf("negative fixture missing for %s", modelName)
		}
	}
}

func TestNegativeFixtureLayerMetadata(t *testing.T) {
	data, err := os.ReadFile(fixturePath("model-invalid.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name                string `json:"name"`
			Model               string `json:"model"`
			ValidationLayer     string `json:"validationLayer"`
			SchemaExpectation   string `json:"schemaExpectation"`
			SemanticExpectation string `json:"semanticExpectation"`
			ViolationCategory   string `json:"violationCategory"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if got, want := len(fixture.Cases), 34; got != want {
		t.Fatalf("negative fixture count = %d, want %d", got, want)
	}
	categoryPattern := regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)
	semanticNames := map[string]bool{}
	seenNames := map[string]bool{}
	schemaCount, semanticCount := 0, 0
	for _, item := range fixture.Cases {
		if item.Name == "" || item.Model == "" || seenNames[item.Name] {
			t.Fatalf("case name must be non-empty and unique: %q", item.Name)
		}
		seenNames[item.Name] = true
		if !categoryPattern.MatchString(item.ViolationCategory) {
			t.Errorf("%s: invalid violation category %q", item.Name, item.ViolationCategory)
		}
		if item.SemanticExpectation != "reject" {
			t.Errorf("%s: semantic expectation = %q, want reject", item.Name, item.SemanticExpectation)
		}
		switch item.ValidationLayer {
		case "schema":
			schemaCount++
			if item.SchemaExpectation != "reject" {
				t.Errorf("%s: schema layer must reject in Schema, got %q", item.Name, item.SchemaExpectation)
			}
		case "semantic":
			semanticCount++
			semanticNames[item.Name] = true
			if item.SchemaExpectation != "accept" {
				t.Errorf("%s: semantic layer must accept in Schema, got %q", item.Name, item.SchemaExpectation)
			}
		default:
			t.Errorf("%s: invalid validation layer %q", item.Name, item.ValidationLayer)
		}
	}
	if schemaCount != 29 || semanticCount != 5 {
		t.Errorf("layer counts = schema %d, semantic %d; want 29, 5", schemaCount, semanticCount)
	}
	wantSemantic := map[string]bool{
		"changeset-duplicate-operation-id":   true,
		"changeset-dependency-cycle":         true,
		"changeset-unknown-dependency":       true,
		"changeset-self-dependency":          true,
		"changeset-conflict-without-blocker": true,
	}
	if !reflect.DeepEqual(semanticNames, wantSemantic) {
		t.Errorf("semantic cases = %#v, want %#v", semanticNames, wantSemantic)
	}
}

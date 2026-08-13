package changesetid_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/KaiKai306/SyncLoom/internal/changesetid"
	"github.com/KaiKai306/SyncLoom/internal/model"
)

func TestFormalChangesetIDVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "changeset-id-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		VectorVersion string                                                                                    `json:"vectorVersion"`
		Status        string                                                                                    `json:"status"`
		Vectors       []struct{ Name, SourceJSON, CanonicalUTF8, ID, EquivalenceGroup, ValidationScope string } `json:"vectors"`
		Rejects       []struct{ Name, SourceJSON, Stage, Code, ValidationScope string }                         `json:"rejectVectors"`
	}
	if err := json.Unmarshal(b, &corpus); err != nil {
		t.Fatal(err)
	}
	if corpus.VectorVersion != "v0" || corpus.Status != "canonical-v0-rfc8785" || len(corpus.Vectors) != 18 || len(corpus.Rejects) != 16 {
		t.Fatalf("invalid corpus metadata/count")
	}
	groups := map[string]string{}
	acceptedNames := map[string]bool{}
	for _, vector := range corpus.Vectors {
		acceptedNames[vector.Name] = true
		validator := changesetid.ValidateFunc(candidateValidateChangeset)
		if vector.ValidationScope == "raw-profile-projection" {
			validator = func([]byte) error { return nil }
		}
		if vector.ValidationScope != "complete-changeset-validation" && vector.ValidationScope != "raw-profile-projection" {
			t.Errorf("%s: invalid validationScope %q", vector.Name, vector.ValidationScope)
			continue
		}
		result, err := changesetid.Compute([]byte(vector.SourceJSON), validator)
		if err != nil {
			t.Errorf("%s: %v", vector.Name, err)
			continue
		}
		if !bytes.Equal(result.CanonicalUTF8, []byte(vector.CanonicalUTF8)) || result.ID != vector.ID {
			t.Errorf("%s: got %q %s", vector.Name, result.CanonicalUTF8, result.ID)
		}
		if vector.EquivalenceGroup != "" {
			if prior := groups[vector.EquivalenceGroup]; prior != "" && prior != result.ID {
				t.Errorf("%s equivalence differs", vector.Name)
			}
			groups[vector.EquivalenceGroup] = result.ID
		}
	}
	for _, name := range []string{"empty-plan", "media-mime-png", "media-mime-octet-stream", "fixed-projection-scope", "valid-surrogate-pair", "utf16-property-order", "safe-integer-positive", "safe-integer-negative", "finite-non-integral", "rfc-number-formatting", "zero-exponent-a", "zero-exponent-b", "field-absent", "field-null", "field-empty-array", "field-empty-object", "nested-names-kept", "nested-name-semantic-change"} {
		if !acceptedNames[name] {
			t.Errorf("required accepted vector missing: %s", name)
		}
	}
	rejectedNames := map[string]bool{}
	for _, vector := range corpus.Rejects {
		rejectedNames[vector.Name] = true
		if vector.ValidationScope != "raw-profile-projection" {
			t.Errorf("%s: reject vector must declare raw-profile-projection", vector.Name)
			continue
		}
		_, err := changesetid.Compute([]byte(vector.SourceJSON), func([]byte) error { return nil })
		var stable *changesetid.Error
		if !errors.As(err, &stable) || stable.Stage != vector.Stage || stable.Code != vector.Code {
			t.Errorf("%s: got %v", vector.Name, err)
		}
	}
	for _, name := range []string{"duplicate-root", "duplicate-nested", "duplicate-extensions", "lone-high-surrogate", "lone-low-surrogate", "invalid-surrogate-pair", "unsafe-integer-positive", "unsafe-integer-negative", "overflow-positive", "overflow-negative", "underflow-positive", "underflow-negative", "incomplete", "trailing-second-value", "trailing-junk", "media-item-shape"} {
		if !rejectedNames[name] {
			t.Errorf("required rejected vector missing: %s", name)
		}
	}
}

func candidateValidateChangeset(raw []byte) error {
	var changeset model.Changeset
	if err := model.StrictUnmarshal(raw, &changeset); err != nil {
		return err
	}
	return changeset.Validate()
}

func TestGoldenArtifactIdentities(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "golden", "artifacts.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Artifacts []struct {
			Name              string          `json:"name"`
			ExpectedChangeset json.RawMessage `json:"expectedChangeset"`
			ChangesetIDStatus string          `json:"changesetIdStatus"`
			ExpectedReceipt   *struct {
				ChangesetID string `json:"changesetId"`
			} `json:"expectedReceipt,omitempty"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Artifacts) != 14 {
		t.Fatalf("artifact count = %d, want 14", len(fixture.Artifacts))
	}
	for _, artifact := range fixture.Artifacts {
		result, err := changesetid.Compute(artifact.ExpectedChangeset, candidateValidateChangeset)
		if err != nil {
			t.Errorf("%s: VECTOR-REVIEW-BLOCKED: %v", artifact.Name, err)
			continue
		}
		var source struct {
			ChangesetID string `json:"changesetId"`
		}
		if err := json.Unmarshal(artifact.ExpectedChangeset, &source); err != nil {
			t.Fatal(err)
		}
		rawHash := sha256.Sum256(artifact.ExpectedChangeset)
		receiptRelation := "none"
		if artifact.ExpectedReceipt != nil {
			if artifact.ExpectedReceipt.ChangesetID == result.ID {
				receiptRelation = "exact-match"
			} else {
				receiptRelation = "mismatch"
			}
		}
		t.Logf("ARTIFACT %s raw_sha256=%x canonical_sha256=%s canonical_length=%d source_id=%s status=%s receipt_relation=%s validation=PASS recomputation=PASS", artifact.Name, rawHash, result.ID[len("sha256:"):], len(result.CanonicalUTF8), source.ChangesetID, artifact.ChangesetIDStatus, receiptRelation)
		if artifact.ChangesetIDStatus == "canonical-v0-rfc8785" {
			if source.ChangesetID != result.ID {
				t.Errorf("%s: source ID %s, want %s", artifact.Name, source.ChangesetID, result.ID)
			}
			if artifact.ExpectedReceipt != nil && artifact.ExpectedReceipt.ChangesetID != result.ID {
				t.Errorf("%s: receipt ID %s, want %s", artifact.Name, artifact.ExpectedReceipt.ChangesetID, result.ID)
			}
		}
	}
}

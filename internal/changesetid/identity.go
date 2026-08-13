package changesetid

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"github.com/go-json-experiment/json/jsontext"
)

type ValidateFunc func([]byte) error

type Result struct {
	CanonicalUTF8 []byte
	ID            string
}

func Compute(raw []byte, validate ValidateFunc) (Result, error) {
	if validate == nil {
		return Result{}, reject("validation", "missing-validator")
	}
	if err := rawProfileGate(raw); err != nil {
		return Result{}, err
	}
	if err := validate(bytes.Clone(raw)); err != nil {
		return Result{}, reject("validation", "rejected")
	}
	projected, err := project(raw)
	if err != nil {
		return Result{}, err
	}
	canonical := jsontext.Value(bytes.Clone(projected))
	if err := canonical.Canonicalize(); err != nil {
		return Result{}, reject("canonicalization", "failed")
	}
	owned := bytes.Clone(canonical)
	digest := sha256.Sum256(owned)
	return Result{CanonicalUTF8: owned, ID: fmt.Sprintf("sha256:%x", digest[:])}, nil
}

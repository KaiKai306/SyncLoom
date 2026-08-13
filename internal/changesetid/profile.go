package changesetid

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/go-json-experiment/json/jsontext"
)

const (
	maxInputBytes   = 1 << 20
	maxDepth        = 32
	maxTokens       = 4096
	maxNumberLexeme = 128
	safeInteger     = float64(9007199254740991)
)

func rawProfileGate(raw []byte) error {
	if len(raw) > maxInputBytes {
		return reject("limits", "bytes")
	}
	if !utf8.Valid(raw) {
		return reject("decoder", "invalid-utf8")
	}
	d := jsontext.NewDecoder(bytes.NewReader(raw))
	started, ended, depth, count := false, false, 0, 0
	for {
		tok, err := d.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if errors.Is(err, jsontext.ErrDuplicateName) {
				return reject("decoder", "duplicate-member")
			}
			if ended {
				return reject("decoder", "trailing-value-or-junk")
			}
			if started && errors.Is(err, io.ErrUnexpectedEOF) {
				return reject("decoder", "incomplete")
			}
			return reject("decoder", "syntax-or-unicode")
		}
		count++
		if count > maxTokens {
			return reject("limits", "tokens")
		}
		if ended {
			return reject("decoder", "trailing-value-or-junk")
		}
		started = true
		switch tok.Kind() {
		case jsontext.KindBeginObject, jsontext.KindBeginArray:
			depth++
			if depth > maxDepth {
				return reject("limits", "depth")
			}
		case jsontext.KindEndObject, jsontext.KindEndArray:
			depth--
			if depth == 0 {
				ended = true
			}
		case jsontext.KindNumber:
			if err := profileNumber(tok.Clone().String()); err != nil {
				return err
			}
			if depth == 0 {
				ended = true
			}
		default:
			if depth == 0 {
				ended = true
			}
		}
	}
	if !started {
		return reject("decoder", "empty")
	}
	if !ended {
		return reject("decoder", "incomplete")
	}
	return nil
}

func profileNumber(lexeme string) error {
	if len(lexeme) > maxNumberLexeme {
		return reject("limits", "number-lexeme")
	}
	n, err := strconv.ParseFloat(lexeme, 64)
	if err != nil || math.IsInf(n, 0) {
		return reject("numeric", "overflow")
	}
	if n == 0 {
		if decimalHasNonzeroSignificand(lexeme) {
			return reject("numeric", "underflow")
		}
		return nil
	}
	_, fraction := math.Modf(n)
	if fraction == 0 && (n < -safeInteger || n > safeInteger) {
		return reject("numeric", "unsafe-integer")
	}
	return nil
}

func decimalHasNonzeroSignificand(s string) bool {
	for _, b := range []byte(s) {
		if b == 'e' || b == 'E' {
			break
		}
		if b >= '1' && b <= '9' {
			return true
		}
	}
	return false
}

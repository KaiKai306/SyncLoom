package changesetid

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/go-json-experiment/json/jsontext"
)

func accept([]byte) error { return nil }

func requireCode(t *testing.T, err error, stage, code string) {
	t.Helper()
	var got *Error
	if !errors.As(err, &got) || got.Stage != stage || got.Code != code {
		t.Fatalf("error = %#v, want %s/%s", err, stage, code)
	}
	if errors.Unwrap(err) != nil {
		t.Fatalf("stable error unexpectedly unwraps: %v", errors.Unwrap(err))
	}
}

func TestComputeFixedProjectionAndDigest(t *testing.T) {
	raw := []byte(`{"schemaVersion":"v0","changesetId":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","baselineId":"base","preconditions":{"right":{"snapshotId":"r","endpointId":"right"},"left":{"endpointId":"left","snapshotId":"l"}},"operations":[],"conflicts":[],"blockers":[],"blocked":false,"mediaImpacts":[{"mimeHint":"image/png","mediaPath":"media/a.png","referencedBy":[],"extensions":{"mimeHint":"kept"}}],"extensions":{"changesetId":"kept","mimeHint":"kept","nested":{"changesetId":"kept"}}}`)
	result, err := Compute(raw, accept)
	want := `{"baselineId":"base","blocked":false,"blockers":[],"conflicts":[],"extensions":{"changesetId":"kept","mimeHint":"kept","nested":{"changesetId":"kept"}},"mediaImpacts":[{"extensions":{"mimeHint":"kept"},"mediaPath":"media/a.png","referencedBy":[]}],"operations":[],"preconditions":{"left":{"endpointId":"left","snapshotId":"l"},"right":{"endpointId":"right","snapshotId":"r"}},"schemaVersion":"v0"}`
	if err != nil || string(result.CanonicalUTF8) != want || result.ID != "sha256:2e674222eae6bcd2a8c91fb1092083aefe00a68e5c5bb9914e8630696805ef0b" {
		t.Fatalf("result = %q %s, err=%v", result.CanonicalUTF8, result.ID, err)
	}
	result.CanonicalUTF8[0] = 'X'
	again, err := Compute(raw, accept)
	if err != nil || again.CanonicalUTF8[0] != '{' {
		t.Fatalf("result bytes are not independently owned: %q %v", again.CanonicalUTF8, err)
	}
}

func TestComputeValidationOrdering(t *testing.T) {
	requireCode(t, func() error { _, err := Compute([]byte(`{}`), nil); return err }(), "validation", "missing-validator")
	calls := 0
	validator := func(raw []byte) error {
		calls++
		if !bytes.Contains(raw, []byte(`"changesetId"`)) || !bytes.Contains(raw, []byte(`"mimeHint"`)) {
			return fmt.Errorf("projection ran before validation")
		}
		return errors.New("private validator detail")
	}
	_, err := Compute([]byte(`{"changesetId":"x","mediaImpacts":[{"mimeHint":"x"}]}`), validator)
	requireCode(t, err, "validation", "rejected")
	if calls != 1 || strings.Contains(err.Error(), "private") {
		t.Fatalf("validator calls/error leak = %d/%q", calls, err)
	}
	calls = 0
	_, err = Compute([]byte(`{"x":9007199254740992}`), func([]byte) error { calls++; return nil })
	requireCode(t, err, "numeric", "unsafe-integer")
	if calls != 0 {
		t.Fatalf("validator called after raw/profile failure: %d", calls)
	}
}

func TestStableRawAndProjectionErrors(t *testing.T) {
	cases := []struct {
		raw         []byte
		stage, code string
	}{
		{nil, "decoder", "empty"}, {[]byte(" \n\t"), "decoder", "empty"},
		{[]byte{0x22, 0xff, 0x22}, "decoder", "invalid-utf8"},
		{[]byte(`{"a":1,"\u0061":2}`), "decoder", "duplicate-member"},
		{[]byte(`01`), "decoder", "trailing-value-or-junk"},
		{[]byte(`nul`), "decoder", "syntax-or-unicode"},
		{[]byte(`[]`), "projection", "root-not-object"},
		{[]byte(`{"mediaImpacts":{}}`), "projection", "mediaImpacts-not-array"},
		{[]byte(`{"mediaImpacts":[null]}`), "projection", "media-item-not-object"},
	}
	for _, tc := range cases {
		_, err := Compute(tc.raw, accept)
		requireCode(t, err, tc.stage, tc.code)
		if len(tc.raw) != 0 && strings.TrimSpace(string(tc.raw)) != "" && strings.Contains(err.Error(), string(tc.raw)) {
			t.Errorf("hostile input leaked for %q", tc.raw)
		}
		var upstream *jsontext.SyntacticError
		if errors.As(err, &upstream) {
			t.Errorf("upstream error leaked for %q", tc.raw)
		}
	}
}

func TestDecoderUnicodeAndStableClassifications(t *testing.T) {
	valid, err := Compute([]byte(`{"x":"\uD83D\uDE00"}`), accept)
	if err != nil || string(valid.CanonicalUTF8) != `{"x":"😀"}` {
		t.Fatalf("valid surrogate pair = %q, %v", valid.CanonicalUTF8, err)
	}

	cases := []struct {
		name        string
		raw         []byte
		stage, code string
	}{
		{"invalid-utf8", []byte{0x7b, 0x22, 0x78, 0x22, 0x3a, 0x22, 0xff, 0x22, 0x7d}, "decoder", "invalid-utf8"},
		{"lone-high-surrogate", []byte(`{"x":"\uD800"}`), "decoder", "syntax-or-unicode"},
		{"lone-low-surrogate", []byte(`{"x":"\uDC00"}`), "decoder", "syntax-or-unicode"},
		{"invalid-surrogate-pair", []byte(`{"x":"\uD800\u0041"}`), "decoder", "syntax-or-unicode"},
		{"raw-control", []byte("{\"x\":\"\x01\"}"), "decoder", "syntax-or-unicode"},
		{"empty", nil, "decoder", "empty"},
		{"whitespace", []byte(" \r\n\t"), "decoder", "empty"},
		{"incomplete", []byte(`{"x":`), "decoder", "incomplete"},
		{"trailing-value", []byte(`{} {}`), "decoder", "trailing-value-or-junk"},
		{"trailing-junk", []byte(`{}x`), "decoder", "trailing-value-or-junk"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compute(tc.raw, accept)
			requireCode(t, err, tc.stage, tc.code)
			if len(tc.raw) != 0 && strings.TrimSpace(string(tc.raw)) != "" && strings.Contains(err.Error(), string(tc.raw)) {
				t.Fatalf("hostile input leaked: %q", err)
			}
			var upstream *jsontext.SyntacticError
			if errors.As(err, &upstream) {
				t.Fatalf("upstream error leaked: %T", upstream)
			}
		})
	}
}

func TestLimitsAndNumericProfile(t *testing.T) {
	cases := []struct {
		raw         string
		stage, code string
	}{
		{strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1), "limits", "depth"},
		{`1e` + strings.Repeat("1", maxNumberLexeme), "limits", "number-lexeme"},
		{`1e400`, "numeric", "overflow"}, {`2e-324`, "numeric", "underflow"},
		{`9007199254740992`, "numeric", "unsafe-integer"},
	}
	for _, tc := range cases {
		_, err := Compute([]byte(tc.raw), accept)
		requireCode(t, err, tc.stage, tc.code)
	}
	_, err := Compute([]byte(`"`+strings.Repeat("x", maxInputBytes)+`"`), accept)
	requireCode(t, err, "limits", "bytes")
	tokens := `[` + strings.TrimSuffix(strings.Repeat("0,", maxTokens), ",") + `]`
	_, err = Compute([]byte(tokens), accept)
	requireCode(t, err, "limits", "tokens")
	for _, zero := range []string{"0", "-0", "0e1", "-0.000E-999"} {
		if err := rawProfileGate([]byte(zero)); err != nil {
			t.Errorf("zero %s: %v", zero, err)
		}
	}
}

func TestEquivalentRepresentationsAndSemanticDistinction(t *testing.T) {
	a := []byte(`{"changesetId":"x","mediaImpacts":[{"mimeHint":"a","x":1}],"extensions":{"changesetId":"keep"}}`)
	b := []byte(" { \"extensions\" : { \"changesetId\" : \"keep\" }, \"mediaImpacts\" : [ { \"x\" : 1.0, \"mimeHint\" : \"b\" } ], \"changesetId\" : \"y\" } ")
	ra, err := Compute(a, accept)
	if err != nil {
		t.Fatal(err)
	}
	rb, err := Compute(b, accept)
	if err != nil {
		t.Fatal(err)
	}
	if ra.ID != rb.ID || !bytes.Equal(ra.CanonicalUTF8, rb.CanonicalUTF8) {
		t.Fatalf("equivalent IDs differ: %s %s", ra.ID, rb.ID)
	}
	c := bytes.Replace(a, []byte("keep"), []byte("changed"), 1)
	rc, err := Compute(c, accept)
	if err != nil {
		t.Fatal(err)
	}
	if rc.ID == ra.ID {
		t.Fatal("nested extension change collapsed")
	}
}

func TestDecodedDuplicateNamesAtEveryDepth(t *testing.T) {
	for _, raw := range []string{
		`{"a":1,"\u0061":2}`,
		`{"x":{"a":1,"\u0061":2}}`,
		`{"extensions":{"a":1,"\u0061":2}}`,
	} {
		_, err := Compute([]byte(raw), accept)
		requireCode(t, err, "decoder", "duplicate-member")
	}
}

func TestNumericProfileBoundaries(t *testing.T) {
	acceptNumbers := []string{
		"9007199254740991", "-9007199254740991",
		"333333333.33333329", "0.5", "5e-324",
		"0", "-0", "0e1", "-0e1", "0e-1", "-0e-1",
		"0.000E+999", "-0.000E+999", "0.000E-999", "-0.000E-999",
	}
	for _, raw := range acceptNumbers {
		if err := rawProfileGate([]byte(raw)); err != nil {
			t.Errorf("accept %s: %v", raw, err)
		}
	}
	rejectNumbers := []struct{ raw, code string }{
		{"9007199254740992", "unsafe-integer"}, {"-9007199254740992", "unsafe-integer"},
		{"1e400", "overflow"}, {"-1e400", "overflow"},
		{"2e-324", "underflow"}, {"-2e-324", "underflow"},
		{"1e-10000", "underflow"}, {"-1e-10000", "underflow"},
	}
	for _, tc := range rejectNumbers {
		requireCode(t, profileNumber(tc.raw), "numeric", tc.code)
	}
	for _, raw := range []string{"-0", "0e1", "-0e1", "0.000E+999", "-0.000E-999"} {
		result, err := Compute([]byte(`{"n":`+raw+`}`), accept)
		if err != nil || string(result.CanonicalUTF8) != `{"n":0}` {
			t.Errorf("zero %s = %q, %v", raw, result.CanonicalUTF8, err)
		}
	}
}

func TestResourceLimitExactBoundaries(t *testing.T) {
	bytesAtLimit := `"` + strings.Repeat("x", maxInputBytes-2) + `"`
	if len(bytesAtLimit) != maxInputBytes || rawProfileGate([]byte(bytesAtLimit)) != nil {
		t.Fatal("exact byte boundary rejected")
	}
	requireCode(t, rawProfileGate([]byte(`"`+strings.Repeat("x", maxInputBytes-1)+`"`)), "limits", "bytes")

	depthAtLimit := strings.Repeat("[", maxDepth) + strings.Repeat("]", maxDepth)
	if err := rawProfileGate([]byte(depthAtLimit)); err != nil {
		t.Fatalf("exact depth boundary: %v", err)
	}
	requireCode(t, rawProfileGate([]byte("["+depthAtLimit+"]")), "limits", "depth")

	arrayWithElements := func(n int) string {
		if n == 0 {
			return "[]"
		}
		return `[` + strings.TrimSuffix(strings.Repeat("0,", n), ",") + `]`
	}
	if err := rawProfileGate([]byte(arrayWithElements(maxTokens - 2))); err != nil {
		t.Fatalf("exact token boundary: %v", err)
	}
	requireCode(t, rawProfileGate([]byte(arrayWithElements(maxTokens-1))), "limits", "tokens")

	numberAtLimit := "0." + strings.Repeat("0", maxNumberLexeme-2)
	if len(numberAtLimit) != maxNumberLexeme || rawProfileGate([]byte(numberAtLimit)) != nil {
		t.Fatal("exact number-lexeme boundary rejected")
	}
	requireCode(t, rawProfileGate([]byte(numberAtLimit+"0")), "limits", "number-lexeme")
}

func TestProjectionStructuralDistinctions(t *testing.T) {
	inputs := []string{`{}`, `{"x":null}`, `{"x":[]}`, `{"x":{}}`}
	ids := map[string]bool{}
	for _, raw := range inputs {
		result, err := Compute([]byte(raw), accept)
		if err != nil {
			t.Fatal(err)
		}
		if ids[result.ID] {
			t.Fatalf("structural collision for %s", raw)
		}
		ids[result.ID] = true
	}

	kept := []byte(`{"changesetId":"drop","mediaImpacts":[{"mimeHint":"drop","nested":{"mimeHint":"keep"}}],"extensions":{"changesetId":"keep","mimeHint":"keep"}}`)
	result, err := Compute(kept, accept)
	if err != nil {
		t.Fatal(err)
	}
	canonical := string(result.CanonicalUTF8)
	if strings.Contains(canonical, `"changesetId":"drop"`) || strings.Contains(canonical, `"mimeHint":"drop"`) || !strings.Contains(canonical, `"changesetId":"keep"`) || !strings.Contains(canonical, `"mimeHint":"keep"`) {
		t.Fatalf("projection scope = %s", canonical)
	}
	changed := bytes.Replace(kept, []byte(`"changesetId":"keep"`), []byte(`"changesetId":"changed"`), 1)
	changedResult, err := Compute(changed, accept)
	if err != nil || changedResult.ID == result.ID {
		t.Fatal("retained semantic change collapsed")
	}
	mimeChanged := bytes.Replace(kept, []byte(`"mimeHint":"drop"`), []byte(`"mimeHint":"other"`), 1)
	mimeResult, err := Compute(mimeChanged, accept)
	if err != nil || mimeResult.ID != result.ID {
		t.Fatal("direct mimeHint changed identity")
	}
}

func TestValidationOrderCountOwnershipAndRepeatability(t *testing.T) {
	calls := 0
	_, err := Compute([]byte(`{"n":9007199254740992}`), func([]byte) error { calls++; return nil })
	requireCode(t, err, "numeric", "unsafe-integer")
	if calls != 0 {
		t.Fatalf("validator calls after profile failure = %d", calls)
	}

	raw := []byte(`{"changesetId":"drop","x":1}`)
	validator := func(got []byte) error {
		calls++
		if !bytes.Equal(got, raw) {
			return errors.New("validator did not receive original raw bytes")
		}
		got[0] = 'X'
		return nil
	}
	first, err := Compute(raw, validator)
	if err != nil || calls != 1 || raw[0] != '{' {
		t.Fatalf("validation/order = %d %q %v", calls, raw, err)
	}
	second, err := Compute(raw, accept)
	if err != nil || !bytes.Equal(first.CanonicalUTF8, second.CanonicalUTF8) || first.ID != second.ID {
		t.Fatal("repeat computation differs")
	}
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(first.ID) {
		t.Fatalf("ID format = %s", first.ID)
	}
	first.CanonicalUTF8[0] = 'X'
	third, err := Compute(raw, accept)
	if err != nil || third.CanonicalUTF8[0] != '{' {
		t.Fatal("output ownership violated")
	}
	_, err = Compute(raw, func([]byte) error { return errors.New("private detail") })
	requireCode(t, err, "validation", "rejected")
	if strings.Contains(err.Error(), "private") {
		t.Fatal("validator prose leaked")
	}
}

package changesetid

// Error is SyncLoom's stable identity-computation failure classification.
// It deliberately carries neither upstream prose nor an unwrap-able cause.
type Error struct {
	Stage string
	Code  string
}

func (e *Error) Error() string { return e.Stage + ":" + e.Code }

func reject(stage, code string) error { return &Error{Stage: stage, Code: code} }

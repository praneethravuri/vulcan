package output

import (
	"encoding/json"
	"fmt"
	"io"
)

const Schema = "at.v1"

// Envelope is the machine-readable response shape for --json.
type Envelope struct {
	Schema string `json:"schema"`
	OK     bool   `json:"ok"`
	Data   any    `json:"data,omitempty"`
	Error  *Error `json:"error,omitempty"`
}

// Error is a structured failure (including honest stubs).
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Tool    string `json:"tool,omitempty"`
	Status  string `json:"status,omitempty"`
}

// WriteOK writes a success envelope.
func WriteOK(w io.Writer, data any) error {
	return write(w, Envelope{Schema: Schema, OK: true, Data: data})
}

// WriteErr writes a failure envelope.
func WriteErr(w io.Writer, err Error) error {
	return write(w, Envelope{Schema: Schema, OK: false, Error: &err})
}

func write(w io.Writer, env Envelope) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(env); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}

// StubError builds the structured error for an unimplemented tool.
func StubError(toolID string) Error {
	return Error{
		Code:    "stub",
		Message: "tool is catalogued but not implemented yet",
		Tool:    toolID,
		Status:  "stub",
	}
}

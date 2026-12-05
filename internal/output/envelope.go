package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const Schema = "vu.v1"

type Envelope struct {
	Schema string `json:"schema"`
	OK     bool   `json:"ok"`
	Data   any    `json:"data,omitempty"`
	Error  *Error `json:"error,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Tool    string `json:"tool,omitempty"`
	Status  string `json:"status,omitempty"`
}

func WriteOK(w io.Writer, data any) error {
	return write(w, Envelope{Schema: Schema, OK: true, Data: data})
}

func WriteErr(w io.Writer, err Error) error {
	return write(w, Envelope{Schema: Schema, OK: false, Error: &err})
}

func WriteFail(w io.Writer, err Error, data any) error {
	return write(w, Envelope{Schema: Schema, OK: false, Error: &err, Data: data})
}

func write(w io.Writer, env Envelope) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(env); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}

func StubError(toolID string) Error {
	return Error{
		Code:    "stub",
		Message: "tool is catalogued but not implemented yet",
		Tool:    toolID,
		Status:  "stub",
	}
}

func UnavailableError(toolID, message string) Error {
	if strings.TrimSpace(message) == "" {
		message = "tool is unavailable in this build"
	}
	return Error{
		Code:    "unavailable",
		Message: message,
		Tool:    toolID,
		Status:  "unavailable",
	}
}

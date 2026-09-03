package a2fyne

import (
	"encoding/json"
	"errors"

	"apptrix.ai/a2fyne/internal/protocol"
)

// check is a single validation rule bound to an input Component: a predicate to
// evaluate against the live data model plus the message to show when it fails.
type check struct {
	eval    func() bool
	message string
}

// parseChecks reads an input Component's `checks` array into evaluable rules.
// Each entry is either { "condition": <functionCall>, "message": ... } or a
// bare function call carrying a "message" field.
func (s *surface) parseChecks(c *protocol.Component, scope string) []check {
	raw, ok := c.Prop("checks")
	if !ok {
		return nil
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}
	var out []check
	for _, e := range entries {
		message := "Invalid value"
		if m, ok := e["message"]; ok {
			_ = json.Unmarshal(m, &message)
		}
		condition := e["condition"]
		if len(condition) == 0 {
			// Bare function call: the entry itself is the predicate.
			condition = mustJSON(e)
		}
		cond := condition
		out = append(out, check{
			message: message,
			eval:    func() bool { return protocol.Truthy(s.res.Resolve(cond, scope)) },
		})
	}
	return out
}

// runChecks returns the first failing check's message as an error, or nil.
func runChecks(checks []check) error {
	for _, c := range checks {
		if !c.eval() {
			return errors.New(c.message)
		}
	}
	return nil
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

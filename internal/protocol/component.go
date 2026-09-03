package protocol

import (
	"encoding/json"
	"strconv"
)

// Component is one node in an A2UI Component tree. Beyond the required id and
// Component-type fields, components carry an open set of type-specific
// properties which are kept as raw JSON and interpreted per Component type at
// render time.
type Component struct {
	ID   string
	Type string
	raw  map[string]json.RawMessage
}

// UnmarshalJSON captures id and Component discriminator plus every other
// property as raw JSON for later, type-aware interpretation.
func (c *Component) UnmarshalJSON(b []byte) error {
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	c.raw = m
	if v, ok := m["id"]; ok {
		_ = json.Unmarshal(v, &c.ID)
	}
	if v, ok := m["component"]; ok {
		_ = json.Unmarshal(v, &c.Type)
	}
	return nil
}

// Prop returns the raw JSON for a property and whether it is present.
func (c *Component) Prop(name string) (json.RawMessage, bool) {
	v, ok := c.raw[name]
	return v, ok
}

// Resolver evaluates dynamic property values against a Data model and function
// catalog. A scope pointer anchors relative paths for template iteration.
type Resolver struct {
	Data  *DataModel
	Funcs *functions
}

// Resolve turns a raw property value into a concrete Go value. The value may be
// a literal, a Data binding ({"path": ...}) or a function call ({"call": ...}).
// scope is the JSON Pointer prefix for relative-path resolution.
func (r *Resolver) Resolve(raw json.RawMessage, scope string) any {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil
	}
	return r.eval(v, scope)
}

func (r *Resolver) eval(v any, scope string) any {
	obj, ok := v.(map[string]any)
	if !ok {
		return v // literal string / number / bool / array
	}
	if p, ok := obj["path"].(string); ok {
		val, _ := r.Data.Get(AbsPath(p, scope))
		return val
	}
	if call, ok := obj["call"].(string); ok {
		return r.Funcs.call(r, call, obj["args"], scope)
	}
	return v
}

// ResolveString resolves a value and renders it as text.
func (r *Resolver) ResolveString(raw json.RawMessage, scope string) string {
	return ValueToString(r.Resolve(raw, scope))
}

// ResolveNumber resolves a raw property value as a float, with a fallback.
func (r *Resolver) ResolveNumber(raw json.RawMessage, scope string, def float64) float64 {
	return r.evalNumber(r.Resolve(raw, scope), scope, def)
}

// evalNumber coerces an already-decoded value (resolving it first if it is a
// binding or function call) to a float, with a fallback default.
func (r *Resolver) evalNumber(v any, scope string, def float64) float64 {
	switch t := r.eval(v, scope).(type) {
	case float64:
		return t
	case string:
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			return f
		}
	}
	return def
}

// ResolveBool resolves a value as a boolean.
func (r *Resolver) ResolveBool(raw json.RawMessage, scope string) bool {
	switch t := r.Resolve(raw, scope).(type) {
	case bool:
		return t
	case string:
		return t == "true"
	case float64:
		return t != 0
	}
	return false
}

// BindingPath returns the concrete Data-model pointer a value writes to, if the
// value is a plain Data binding. Two-way binding needs this to know where user
// input should be stored.
func BindingPath(raw json.RawMessage, scope string) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", false
	}
	if p, ok := m["path"].(string); ok {
		return AbsPath(p, scope), true
	}
	return "", false
}

// Deps returns the absolute Data-model paths a value depends on, so bound
// widgets can subscribe and refresh when those paths change.
func (r *Resolver) Deps(raw json.RawMessage, scope string) []string {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(v any) {
		obj, ok := v.(map[string]any)
		if !ok {
			return
		}
		if p, ok := obj["path"].(string); ok {
			out = append(out, AbsPath(p, scope))
		}
		if call, ok := obj["call"].(string); ok {
			if args, ok := obj["args"].(map[string]any); ok {
				for _, a := range args {
					walk(a)
				}
			}
			// formatString templates embed ${pointer} references.
			if call == "formatString" {
				if args, ok := obj["args"].(map[string]any); ok {
					if tmpl, ok := args["value"].(string); ok {
						for _, p := range templatePaths(tmpl) {
							out = append(out, AbsPath(p, scope))
						}
					}
				}
			}
		}
	}
	walk(v)
	return out
}

// AbsPath resolves a possibly-relative JSON Pointer against a scope prefix.
// Absolute pointers (leading "/") are returned unchanged.
func AbsPath(path, scope string) string {
	if path == "" || path[0] == '/' {
		return path
	}
	if scope == "" {
		return "/" + path
	}
	return scope + "/" + path
}

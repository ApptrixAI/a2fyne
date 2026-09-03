package protocol

import (
	"strconv"
	"strings"
	"sync"
)

// DataModel holds the application data for a surface, keeping it cleanly
// separated from the UI structure as the A2UI protocol requires. Values are
// addressed with RFC 6901 JSON Pointers and any part of the tree can be
// observed so that bound widgets update live as data changes.
type DataModel struct {
	mu   sync.RWMutex
	root any
	subs map[string][]*subscription
}

type subscription struct {
	path string
	fn   func()
}

// NewDataModel returns an empty data model.
func NewDataModel() *DataModel {
	return &DataModel{root: map[string]any{}, subs: map[string][]*subscription{}}
}

// Root returns the current root value (typically a map).
func (m *DataModel) Root() any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.root
}

// Get resolves a JSON Pointer, returning the value and whether it was found.
// The empty pointer "" returns the whole model.
func (m *DataModel) Get(pointer string) (any, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return getPointer(m.root, pointer)
}

// GetString resolves a pointer and renders it as a string ("" if absent).
func (m *DataModel) GetString(pointer string) string {
	v, ok := m.Get(pointer)
	if !ok {
		return ""
	}
	return ValueToString(v)
}

// Set writes value at the given JSON Pointer, creating intermediate objects as
// needed, then notifies observers affected by the change. An empty pointer
// replaces the whole model.
func (m *DataModel) Set(pointer string, value any) {
	m.mu.Lock()
	if pointer == "" || pointer == "/" {
		m.root = value
	} else {
		m.root = setPointer(m.root, splitPointer(pointer), value)
	}
	m.mu.Unlock()
	m.notify(pointer)
}

// Delete removes the value at the given pointer and notifies observers.
func (m *DataModel) Delete(pointer string) {
	if pointer == "" {
		m.Set("", map[string]any{})
		return
	}
	m.mu.Lock()
	m.root = deletePointer(m.root, splitPointer(pointer))
	m.mu.Unlock()
	m.notify(pointer)
}

// Subscribe registers fn to run whenever the value at pointer (or a value that
// contains or is contained by it) changes. It returns an unsubscribe func.
func (m *DataModel) Subscribe(pointer string, fn func()) func() {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := &subscription{path: pointer, fn: fn}
	m.subs[pointer] = append(m.subs[pointer], s)
	return func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		list := m.subs[pointer]
		for i, cur := range list {
			if cur == s {
				m.subs[pointer] = append(list[:i], list[i+1:]...)
				break
			}
		}
	}
}

// notify fires callbacks whose path overlaps the changed pointer. A change at
// /contact affects a subscriber on /contact/email (prefix) and vice versa.
func (m *DataModel) notify(changed string) {
	m.mu.RLock()
	var run []func()
	for path, list := range m.subs {
		if overlaps(path, changed) {
			for _, s := range list {
				run = append(run, s.fn)
			}
		}
	}
	m.mu.RUnlock()
	for _, fn := range run {
		fn()
	}
}

func overlaps(a, b string) bool {
	if a == b || a == "" || b == "" {
		return true
	}
	return strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

// --- JSON Pointer primitives (RFC 6901) ---

func splitPointer(pointer string) []string {
	if pointer == "" {
		return nil
	}
	pointer = strings.TrimPrefix(pointer, "/")
	parts := strings.Split(pointer, "/")
	for i, p := range parts {
		p = strings.ReplaceAll(p, "~1", "/")
		p = strings.ReplaceAll(p, "~0", "~")
		parts[i] = p
	}
	return parts
}

func getPointer(root any, pointer string) (any, bool) {
	if pointer == "" {
		return root, true
	}
	cur := root
	for _, token := range splitPointer(pointer) {
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[token]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			cur = node[i]
		default:
			return nil, false
		}
	}
	return cur, true
}

func setPointer(root any, tokens []string, value any) any {
	if len(tokens) == 0 {
		return value
	}
	token := tokens[0]
	// Arrays: only handle numeric indices into an existing slice.
	if arr, ok := root.([]any); ok {
		if i, err := strconv.Atoi(token); err == nil && i >= 0 {
			for len(arr) <= i {
				arr = append(arr, nil)
			}
			arr[i] = setPointer(arr[i], tokens[1:], value)
			return arr
		}
	}
	obj, ok := root.(map[string]any)
	if !ok {
		obj = map[string]any{}
	}
	obj[token] = setPointer(obj[token], tokens[1:], value)
	return obj
}

func deletePointer(root any, tokens []string) any {
	if len(tokens) == 0 {
		return root
	}
	token := tokens[0]
	if len(tokens) == 1 {
		if obj, ok := root.(map[string]any); ok {
			delete(obj, token)
		}
		return root
	}
	if obj, ok := root.(map[string]any); ok {
		if child, ok := obj[token]; ok {
			obj[token] = deletePointer(child, tokens[1:])
		}
	}
	return root
}

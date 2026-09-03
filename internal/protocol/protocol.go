package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Message is a single A2UI server-to-client protocol Message. Exactly one of
// the payload fields is set. Messages arrive as a stream and are applied in
// order to progressively build and update a surface.
//
// See the A2UI v1.0 specification: https://a2ui.org/specification/v1.0-a2ui/
type Message struct {
	Version          string            `json:"version,omitempty"`
	CreateSurface    *CreateSurface    `json:"createSurface,omitempty"`
	UpdateComponents *UpdateComponents `json:"updateComponents,omitempty"`
	UpdateDataModel  *UpdateDataModel  `json:"updateDataModel,omitempty"`
	DeleteSurface    *DeleteSurface    `json:"deleteSurface,omitempty"`
}

// CreateSurface initializes a new UI surface, optionally seeding it with an
// initial component tree and Data model.
type CreateSurface struct {
	SurfaceID         string          `json:"surfaceId"`
	CatalogID         string          `json:"catalogId,omitempty"`
	SurfaceProperties json.RawMessage `json:"surfaceProperties,omitempty"`
	Components        []*Component    `json:"components,omitempty"`
	DataModel         json.RawMessage `json:"dataModel,omitempty"`
}

// UpdateComponents adds or replaces component definitions within a surface.
// Components are an adjacency list: each references its children by id.
type UpdateComponents struct {
	SurfaceID  string       `json:"surfaceId"`
	Components []*Component `json:"components"`
}

// UpdateDataModel inserts or replaces Data at a JSON Pointer path. When Value
// is omitted the key at Path is removed; when Path is omitted the whole model
// is replaced.
type UpdateDataModel struct {
	SurfaceID string           `json:"surfaceId"`
	Path      string           `json:"path,omitempty"`
	Value     *json.RawMessage `json:"value,omitempty"`
}

// DeleteSurface removes a surface from the renderer.
type DeleteSurface struct {
	SurfaceID string `json:"surfaceId"`
}

// DecodeMessage parses a single A2UI Message from JSON bytes.
func DecodeMessage(data []byte) (*Message, error) {
	var m Message
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("a2ui: decode message: %w", err)
	}
	return &m, nil
}

// DecodeMessages parses A2UI messages from JSON bytes. Agents commonly emit a
// full interaction as a single JSON array, but a lone message object is also
// accepted and returned as a one-element slice.
func DecodeMessages(data []byte) ([]*Message, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		m, err := DecodeMessage(trimmed)
		if err != nil {
			return nil, err
		}
		return []*Message{m}, nil
	}
	var msgs []*Message
	if err := json.Unmarshal(trimmed, &msgs); err != nil {
		return nil, fmt.Errorf("a2ui: decode messages: %w", err)
	}
	return msgs, nil
}

// SurfaceID returns the surface a Message targets, or "" if none.
func (m *Message) SurfaceID() string {
	switch {
	case m.CreateSurface != nil:
		return m.CreateSurface.SurfaceID
	case m.UpdateComponents != nil:
		return m.UpdateComponents.SurfaceID
	case m.UpdateDataModel != nil:
		return m.UpdateDataModel.SurfaceID
	case m.DeleteSurface != nil:
		return m.DeleteSurface.SurfaceID
	}
	return ""
}

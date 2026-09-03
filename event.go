package a2fyne

// Event is a client-to-server action, dispatched when the user interacts with a
// component whose action defines a server Event. Context carries any static
// Data the component attached to the Event.
type Event struct {
	SurfaceID string         `json:"surfaceId"`
	Name      string         `json:"name"`
	Context   map[string]any `json:"context,omitempty"`
	// DataModel is a snapshot of the surface's Data at dispatch time, giving the
	// agent the current UI state to act on.
	DataModel any `json:"DataModel,omitempty"`
}

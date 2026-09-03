package a2fyne

import (
	"sync"

	"apptrix.ai/a2fyne/internal/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// A2Fyne renders a stream of A2UI messages into Fyne. It is a widget that
// always shows the active surface, so it can be placed directly in a window or
// container.
type A2Fyne struct {
	widget.BaseWidget

	mu       sync.Mutex
	surfaces map[string]*surface
	active   string
	view     *fyne.Container
	onEvent  func(Event)

	// OnSurfaceChange, if set, is called on the main thread whenever the active
	// surface changes, with its id.
	OnSurfaceChange func(id string)
}

// New creates a A2Fyne Component. onEvent receives client-to-server events dispatched by Component actions (may be nil).
func New(onEvent func(Event)) *A2Fyne {
	placeholder := widget.NewLabelWithStyle("No surface yet", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})
	m := &A2Fyne{
		surfaces: map[string]*surface{},
		view:     container.NewStack(placeholder),
		onEvent:  onEvent,
	}
	m.ExtendBaseWidget(m)
	return m
}

// CreateRenderer implements fyne.Widget.
func (m *A2Fyne) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(m.view)
}

// surface returns a managed surface by id, or nil.
func (m *A2Fyne) surface(id string) *surface {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.surfaces[id]
}

// Parse processes a single A2UI message. Pass in the raw JSON to be parsed.
func (m *A2Fyne) Parse(msg Message) {
	parsed, err := protocol.DecodeMessage(msg)
	if err != nil {
		fyne.LogError("failed to handle message", err)
		return
	}

	m.apply(parsed)
}

// ParseAll processes messages in order.
func (m *A2Fyne) ParseAll(msgs Messages) {
	parsed, err := protocol.DecodeMessages(msgs)
	if err != nil {
		fyne.LogError("failed to handle message", err)
		return
	}

	for _, msg := range parsed {
		m.apply(msg)
	}
}

func (m *A2Fyne) apply(msg *protocol.Message) {
	switch {
	case msg.CreateSurface != nil:
		cs := msg.CreateSurface
		s := newSurface(cs.SurfaceID, cs.CatalogID, m.onEvent)
		s.seedData(cs.DataModel)
		m.mu.Lock()
		m.surfaces[cs.SurfaceID] = s
		m.mu.Unlock()
		if len(cs.Components) > 0 {
			s.mergeComponents(cs.Components)
		}
		m.show(cs.SurfaceID)

	case msg.UpdateComponents != nil:
		uc := msg.UpdateComponents
		if s := m.ensure(uc.SurfaceID); s != nil {
			s.mergeComponents(uc.Components)
			m.show(uc.SurfaceID)
		}

	case msg.UpdateDataModel != nil:
		ud := msg.UpdateDataModel
		if s := m.surface(ud.SurfaceID); s != nil {
			s.applyDataUpdate(ud)
		}

	case msg.DeleteSurface != nil:
		id := msg.DeleteSurface.SurfaceID
		m.mu.Lock()
		delete(m.surfaces, id)
		wasActive := m.active == id
		m.mu.Unlock()
		if wasActive {
			m.view.Objects = []fyne.CanvasObject{widget.NewLabelWithStyle("No surface", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})}
			m.view.Refresh()
		}
	}
}

// ensure returns the named surface, creating an empty one if the stream sends
// updates before (or without) an explicit createSurface.
func (m *A2Fyne) ensure(id string) *surface {
	if s := m.surface(id); s != nil {
		return s
	}
	s := newSurface(id, "", m.onEvent)
	m.mu.Lock()
	m.surfaces[id] = s
	m.mu.Unlock()
	return s
}

// show makes a surface active and swaps it into the view.
func (m *A2Fyne) show(id string) {
	s := m.surface(id)
	if s == nil {
		return
	}
	m.mu.Lock()
	m.active = id
	m.mu.Unlock()
	m.view.Objects = []fyne.CanvasObject{s.CanvasObject()}
	m.view.Refresh()
	if m.OnSurfaceChange != nil {
		m.OnSurfaceChange(id)
	}
}

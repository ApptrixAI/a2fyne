package a2fyne

import (
	"encoding/json"
	"sync"

	"apptrix.ai/a2fyne/internal/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// surface is a single rendered A2UI view: a set of components (an adjacency
// list keyed by id) plus a data model. It turns the declarative Component tree
// into a live Fyne canvas object and keeps it in sync as data and components
// stream in.
type surface struct {
	ID        string
	CatalogID string

	mu         sync.Mutex
	components map[string]*protocol.Component
	data       *protocol.DataModel
	res        *protocol.Resolver
	onEvent    func(Event)

	holder *fyne.Container // stable wrapper swapped in place on rebuild
	unsubs []func()        // data subscriptions from the current render pass
}

func newSurface(id, catalogID string, onEvent func(Event)) *surface {
	data := protocol.NewDataModel()
	s := &surface{
		ID:         id,
		CatalogID:  catalogID,
		components: map[string]*protocol.Component{},
		data:       data,
		res:        &protocol.Resolver{Data: data, Funcs: protocol.NewFunctions()},
		onEvent:    onEvent,
		holder:     container.NewStack(),
	}
	return s
}

// CanvasObject returns the stable Fyne object for this surface. Its contents are
// replaced in place whenever the Component tree is rebuilt.
func (s *surface) CanvasObject() fyne.CanvasObject { return s.holder }

// Data exposes the surface's data model.
func (s *surface) Data() *protocol.DataModel { return s.data }

// mergeComponents adds or replaces Component definitions, then rebuilds.
func (s *surface) mergeComponents(comps []*protocol.Component) {
	s.mu.Lock()
	for _, c := range comps {
		if c != nil && c.ID != "" {
			s.components[c.ID] = c
		}
	}
	s.mu.Unlock()
	s.rebuild()
}

// seedData replaces the entire data model from a raw JSON object.
func (s *surface) seedData(raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return
	}
	s.data.Set("", v)
}

// applyDataUpdate applies an updateDataModel message: upsert when value is
// present, delete when it is omitted, whole-model replace when path is empty.
func (s *surface) applyDataUpdate(u *protocol.UpdateDataModel) {
	if u.Value == nil {
		if u.Path == "" {
			s.data.Set("", map[string]any{})
		} else {
			s.data.Delete(u.Path)
		}
		return
	}
	var v any
	if err := json.Unmarshal(*u.Value, &v); err != nil {
		return
	}
	s.data.Set(u.Path, v)
}

// rebuild renders the Component tree from "root" and swaps it into the holder,
// releasing subscriptions from the previous pass first.
func (s *surface) rebuild() {
	s.mu.Lock()
	for _, u := range s.unsubs {
		u()
	}
	s.unsubs = nil
	_, hasRoot := s.components["root"]
	s.mu.Unlock()

	var content fyne.CanvasObject
	if hasRoot {
		content = s.renderComponent("root", "", false)
	} else {
		content = widget.NewLabel("")
	}
	s.holder.Objects = []fyne.CanvasObject{content}
	s.holder.Refresh()
}

// track registers a subscription cleanup to run on the next rebuild.
func (s *surface) track(unsub func()) {
	s.mu.Lock()
	s.unsubs = append(s.unsubs, unsub)
	s.mu.Unlock()
}

func (s *surface) component(id string) *protocol.Component {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.components[id]
}

// dispatch emits a server Event with a snapshot of the current data model.
func (s *surface) dispatch(name string, ctx map[string]any) {
	if s.onEvent == nil {
		return
	}
	s.onEvent(Event{
		SurfaceID: s.ID,
		Name:      name,
		Context:   ctx,
		DataModel: s.data.Root(),
	})
}

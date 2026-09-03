package a2fyne

import (
	"image/color"
	"os"
	"strings"
	"testing"

	"apptrix.ai/a2fyne/internal/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestMain(m *testing.M) {
	test.NewApp() // provides a driver + theme so widgets can be constructed
	os.Exit(m.Run())
}

func TestPointerRoundTrip(t *testing.T) {
	d := protocol.NewDataModel()
	d.Set("/user/name", "Ada")
	d.Set("/user/age", float64(36))
	if got := d.GetString("/user/name"); got != "Ada" {
		t.Fatalf("name = %q", got)
	}
	if got := d.GetString("/user/age"); got != "36" {
		t.Fatalf("age = %q", got)
	}
	if _, ok := d.Get("/user/missing"); ok {
		t.Fatal("missing path should not resolve")
	}
	d.Delete("/user/name")
	if _, ok := d.Get("/user/name"); ok {
		t.Fatal("deleted path should not resolve")
	}
}

func TestSubscriptionOverlap(t *testing.T) {
	d := protocol.NewDataModel()
	d.Set("/contact/email", "a@b.com")
	fired := 0
	unsub := d.Subscribe("/contact/email", func() { fired++ })
	d.Set("/contact", map[string]any{"email": "c@d.com"}) // prefix change
	d.Set("/contact/email", "x@y.com")                    // exact change
	d.Set("/other", "z")                                  // unrelated
	if fired != 2 {
		t.Fatalf("expected 2 notifications, got %d", fired)
	}
	unsub()
	d.Set("/contact/email", "again")
	if fired != 2 {
		t.Fatalf("unsubscribe failed, got %d", fired)
	}
}

func TestFunctions(t *testing.T) {
	d := protocol.NewDataModel()
	d.Set("/user/name", "Ada")
	d.Set("/item/price", float64(249))
	r := &protocol.Resolver{Data: d, Funcs: protocol.NewFunctions()}

	cases := []struct{ raw, want string }{
		{`{"call":"formatString","args":{"value":"Hi ${/user/name}!"}}`, "Hi Ada!"},
		{`{"call":"formatCurrency","args":{"value":{"path":"/item/price"}}}`, "$249.00"},
		{`{"call":"email","args":{"value":"nope"}}`, "false"},
		{`{"call":"email","args":{"value":"a@b.co"}}`, "true"},
		{`{"call":"length","args":{"value":"secret12","min":8}}`, "true"},
		{`{"call":"length","args":{"value":"short","min":8}}`, "false"},
	}
	for _, c := range cases {
		got := r.ResolveString([]byte(c.raw), "")
		if got != c.want {
			t.Errorf("%s => %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestRelativePathResolution(t *testing.T) {
	if got := protocol.AbsPath("name", "/employees/1"); got != "/employees/1/name" {
		t.Fatalf("relative = %q", got)
	}
	if got := protocol.AbsPath("/global", "/employees/1"); got != "/global" {
		t.Fatalf("absolute should be unchanged, got %q", got)
	}
}

func TestDecodeContactExample(t *testing.T) {
	msgs, err := protocol.DecodeMessages([]byte(contactExample))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].CreateSurface == nil || msgs[0].CreateSurface.SurfaceID != "contact_form_1" {
		t.Fatal("first message should create surface contact_form_1")
	}
	uc := msgs[1].UpdateComponents
	if uc == nil || len(uc.Components) == 0 {
		t.Fatal("second message should carry components")
	}
	var foundButton bool
	for _, c := range uc.Components {
		if c.Type == "Button" {
			foundButton = true
		}
	}
	if !foundButton {
		t.Fatal("expected a Button Component")
	}
}

func TestDecodeSingleMessageObject(t *testing.T) {
	single := `{"version":"v1.0","createSurface":{"surfaceId":"solo","catalogId":"basic","dataModel":{"n":1}}}`
	msgs, err := protocol.DecodeMessages([]byte(" " + single))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(msgs) != 1 || msgs[0].CreateSurface == nil || msgs[0].CreateSurface.SurfaceID != "solo" {
		t.Fatalf("expected one createSurface message, got %+v", msgs)
	}
	if string(msgs[0].CreateSurface.DataModel) != `{"n":1}` {
		t.Fatalf("dataModel not decoded: %s", msgs[0].CreateSurface.DataModel)
	}
	if _, err := protocol.DecodeMessages([]byte(`{"messages":[]}`)); err != nil {
		t.Fatalf("unknown keys should be ignored, got %v", err)
	}
	if _, err := protocol.DecodeMessages([]byte(`"nope"`)); err == nil {
		t.Fatal("a bare string should not decode")
	}
}

func TestRenderAndTwoWayBinding(t *testing.T) {
	s := newSurface("t", "", nil)
	s.seedData([]byte(`{"name":""}`))
	msgs, err := protocol.DecodeMessages([]byte(bindingExample))
	if err != nil {
		t.Fatal(err)
	}
	s.mergeComponents(msgs[0].UpdateComponents.Components)

	// The greeting resolves against empty data initially.
	if texts := collectText(s.CanvasObject()); !containsSubstr(texts, "Hi ,") {
		t.Fatalf("initial greeting missing: %v", texts)
	}

	// Drive the bound entry as a user would; the greeting must update live.
	entry := findEntry(s.CanvasObject())
	if entry == nil {
		t.Fatal("no entry rendered")
	}
	entry.SetText("Ada")
	if got := s.Data().GetString("/name"); got != "Ada" {
		t.Fatalf("two-way binding failed, data /name = %q", got)
	}
	if texts := collectText(s.CanvasObject()); !containsSubstr(texts, "Hi Ada") {
		t.Fatalf("reactive text did not update: %v", texts)
	}
}

func TestManagerAppliesStream(t *testing.T) {
	var got Event
	m := New(func(ev Event) { got = ev })
	msgs, err := protocol.DecodeMessages([]byte(bindingExample2))
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		m.apply(msg) // synchronous path for tests
	}
	s := m.surface("s1")
	if s == nil {
		t.Fatal("surface not created")
	}
	btn := findButton(s.CanvasObject())
	if btn == nil {
		t.Fatal("button not rendered")
	}
	btn.OnTapped()
	if got.Name != "go" {
		t.Fatalf("Event not dispatched, got %+v", got)
	}
	if got.DataModel == nil {
		t.Fatal("Event should carry a data-model snapshot")
	}
}

func TestButtonLabelsAndLateData(t *testing.T) {
	m := New(nil)
	msgs, err := protocol.DecodeMessages([]byte(lateDataExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		m.apply(msg)
	}
	s := m.surface("late")
	if s == nil {
		t.Fatal("surface not created")
	}

	// A Button whose child is a Row of Icon + Text still shows the text, and a
	// label bound to data that arrived after the components resolves too.
	texts := collectText(s.CanvasObject())
	for _, want := range []string{"Icon and label", "Late label", "one", "two"} {
		if !containsSubstr(texts, want) {
			t.Errorf("%q missing from render: %v", want, texts)
		}
	}

	// Growing the bound list re-expands the template.
	s.Data().Set("/items/2", map[string]any{"name": "three"})
	if texts := collectText(s.CanvasObject()); !containsSubstr(texts, "three") {
		t.Errorf("appended list item not rendered: %v", texts)
	}
}

func TestTextValueAlias(t *testing.T) {
	m := New(nil)
	msgs, err := protocol.DecodeMessages([]byte(valueAliasExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		m.apply(msg)
	}
	s := m.surface("alias")
	if s == nil {
		t.Fatal("surface not created")
	}
	texts := collectText(s.CanvasObject())
	for _, want := range []string{"Booking Summary", "Jurassic World Rebirth", "Book on Odeon.co.uk"} {
		if !containsSubstr(texts, want) {
			t.Errorf("%q missing from render: %v", want, texts)
		}
	}
}

func TestTextWrapsByAxis(t *testing.T) {
	s := newSurface("wrap", "", nil)
	msgs, err := protocol.DecodeMessages([]byte(wrapExample))
	if err != nil {
		t.Fatal(err)
	}
	s.mergeComponents(msgs[0].UpdateComponents.Components)

	// A Column hands out full width, so prose wraps to it; a Row gives each
	// child its minimum width, where a wrapping text would collapse to a sliver.
	// Being inside a Row is sticky: a Column or Card nested in one is itself
	// only as wide as its minimum, so its text must not wrap either.
	for _, rt := range findRichTexts(s.CanvasObject()) {
		want := fyne.TextWrapWord
		if strings.Contains(rt.String(), "in a row") {
			want = fyne.TextWrapOff
		}
		if rt.Wrapping != want {
			t.Errorf("%q wrapping = %v, want %v", rt.String(), rt.Wrapping, want)
		}
	}
}

func TestWeightedBoxSharesExtraSpace(t *testing.T) {
	newBox := func(w float32) *canvas.Rectangle {
		r := canvas.NewRectangle(color.Transparent)
		r.SetMinSize(fyne.NewSize(w, 10))
		return r
	}
	a, b := newBox(20), newBox(20)
	l := &weightedBox{horizontal: true, weights: map[fyne.CanvasObject]float32{a: 1, b: 3}}
	objs := []fyne.CanvasObject{a, b}

	// 40pt of space beyond the two minimums splits 1:3.
	l.Layout(objs, fyne.NewSize(40+theme.Padding()+40, 10))
	if got := a.Size().Width; got != 30 {
		t.Errorf("weight 1 width = %v, want 30", got)
	}
	if got := b.Size().Width; got != 50 {
		t.Errorf("weight 3 width = %v, want 50", got)
	}
	if got := l.MinSize(objs); got.Width != 40+theme.Padding() {
		t.Errorf("MinSize width = %v, weights must not demand extra space", got.Width)
	}
}

func TestFontWeightIsNotLayoutWeight(t *testing.T) {
	s := newSurface("fw", "", nil)
	msgs, err := protocol.DecodeMessages([]byte(wrapExample))
	if err != nil {
		t.Fatal(err)
	}
	s.mergeComponents(msgs[0].UpdateComponents.Components)
	if w := s.layoutWeight("boldText", ""); w != 0 {
		t.Errorf(`weight:"bold" gave layout weight %v, want 0`, w)
	}
	if w := s.layoutWeight("grower", ""); w != 2 {
		t.Errorf("weight:2 gave layout weight %v, want 2", w)
	}
}

// --- helpers ---

func collectText(obj fyne.CanvasObject) []string {
	var out []string
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch w := o.(type) {
		case *widget.Label:
			out = append(out, w.Text)
		case *widget.Button:
			out = append(out, w.Text)
		case *widget.RichText:
			out = append(out, w.String())
		case *widget.Entry:
			out = append(out, w.Text)
		case *fyne.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(w.Content)
		}
	}
	walk(obj)
	return out
}

func findRichTexts(obj fyne.CanvasObject) []*widget.RichText {
	var out []*widget.RichText
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch w := o.(type) {
		case *widget.RichText:
			out = append(out, w)
		case *fyne.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(w.Content)
		}
	}
	walk(obj)
	return out
}

func findEntry(obj fyne.CanvasObject) *widget.Entry {
	var found *widget.Entry
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if found != nil {
			return
		}
		switch w := o.(type) {
		case *widget.Entry:
			found = w
		case *fyne.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		}
	}
	walk(obj)
	return found
}

func findButton(obj fyne.CanvasObject) *widget.Button {
	var found *widget.Button
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if found != nil {
			return
		}
		switch w := o.(type) {
		case *widget.Button:
			found = w
		case *fyne.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		}
	}
	walk(obj)
	return found
}

func containsSubstr(list []string, want string) bool {
	for _, s := range list {
		if strings.Contains(s, want) {
			return true
		}
	}
	return false
}

// --- fixtures ---

const contactExample = `[
  {"version":"v1.0","createSurface":{"surfaceId":"contact_form_1","catalogId":"basic"}},
  {"version":"v1.0","updateComponents":{"surfaceId":"contact_form_1","components":[
    {"id":"root","component":"Column","children":["label","field","submit"]},
    {"id":"label","component":"Text","text":"Email"},
    {"id":"field","component":"TextField","label":"Email","value":{"path":"/contact/email"}},
    {"id":"sl","component":"Text","text":"Submit"},
    {"id":"submit","component":"Button","child":"sl","action":{"event":{"name":"submit"}}}
  ]}}
]`

const bindingExample = `[
  {"version":"v1.0","updateComponents":{"surfaceId":"t","components":[
    {"id":"root","component":"Column","children":["greeting","name"]},
    {"id":"greeting","component":"Text","text":{"call":"formatString","args":{"value":"Hi ${/name},"}}},
    {"id":"name","component":"TextField","label":"Name","value":{"path":"/name"}}
  ]}}
]`

const bindingExample2 = `[
  {"version":"v1.0","createSurface":{"surfaceId":"s1","catalogId":"basic","dataModel":{"n":"x"}}},
  {"version":"v1.0","updateComponents":{"surfaceId":"s1","components":[
    {"id":"root","component":"Column","children":["b"]},
    {"id":"bl","component":"Text","text":"Go"},
    {"id":"b","component":"Button","child":"bl","action":{"event":{"name":"go"}}}
  ]}}
]`

const lateDataExample = `[
  {"version":"v1.0","createSurface":{"surfaceId":"late","catalogId":"basic"}},
  {"version":"v1.0","updateComponents":{"surfaceId":"late","components":[
    {"id":"root","component":"Column","children":["iconBtn","lateBtn","list"]},
    {"id":"iconRow","component":"Row","children":["icon","iconLbl"]},
    {"id":"icon","component":"Icon","name":"send"},
    {"id":"iconLbl","component":"Text","text":"Icon and label"},
    {"id":"iconBtn","component":"Button","child":"iconRow","action":{"event":{"name":"send"}}},
    {"id":"lateLbl","component":"Text","text":{"path":"/action/label"}},
    {"id":"lateBtn","component":"Button","child":"lateLbl","action":{"event":{"name":"late"}}},
    {"id":"list","component":"List","children":{"path":"/items","componentId":"itemTpl"}},
    {"id":"itemTpl","component":"Text","text":{"path":"name"}}
  ]}},
  {"version":"v1.0","updateDataModel":{"surfaceId":"late","path":"/action","value":{"label":"Late label"}}},
  {"version":"v1.0","updateDataModel":{"surfaceId":"late","path":"/items","value":[{"name":"one"},{"name":"two"}]}}
]`

// Agents routinely send Text content as "value" rather than the catalog's
// "text", and omit createSurface entirely.
const valueAliasExample = `[
  {"version":"v1.0","updateComponents":{"surfaceId":"alias","components":[
    {"id":"root","component":"Column","children":["header","movieRow","btnRow"]},
    {"id":"header","component":"Text","value":"Booking Summary","weight":"bold"},
    {"id":"movieRow","component":"Row","children":["movieLabel","movieValue"]},
    {"id":"movieLabel","component":"Text","value":"Film:","weight":"bold"},
    {"id":"movieValue","component":"Text","value":"Jurassic World Rebirth"},
    {"id":"btnRow","component":"Row","children":["confirmBtn"]},
    {"id":"confirmText","component":"Text","value":"Book on Odeon.co.uk"},
    {"id":"confirmBtn","component":"Button","child":"confirmText",
      "action":{"functionCall":{"call":"openUrl","args":{"url":"https://www.odeon.co.uk/"}}}}
  ]}}
]`

const wrapExample = `[
  {"version":"v1.0","updateComponents":{"surfaceId":"wrap","components":[
    {"id":"root","component":"Column","children":["boldText","para","row"]},
    {"id":"boldText","component":"Text","text":"Heading","weight":"bold"},
    {"id":"para","component":"Text","text":"A paragraph long enough that it has to wrap onto more than one line inside a column."},
    {"id":"row","component":"Row","children":["label","grower","nestedCard"]},
    {"id":"label","component":"Text","text":"A label in a row keeps its natural width."},
    {"id":"grower","component":"Text","text":"Also in a row.","weight":2},
    {"id":"nestedCard","component":"Card","child":"nestedCol"},
    {"id":"nestedCol","component":"Column","children":["nested"]},
    {"id":"nested","component":"Text","text":"Nested in a column in a card in a row."}
  ]}}
]`

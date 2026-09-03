package a2fyne

import (
	"image/png"
	"os"
	"testing"

	"apptrix.ai/a2fyne/internal/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestSnapshot renders a rich surface exercising most Component types to a PNG
// so the result can be inspected visually. It is gated behind A2UI_SNAPSHOT to
// avoid writing files during normal `go test`.
//
//	A2UI_SNAPSHOT=/tmp/a2ui.png go test ./ -run TestSnapshot
func TestSnapshot(t *testing.T) {
	out := os.Getenv("A2UI_SNAPSHOT")
	if out == "" {
		t.Skip("set A2UI_SNAPSHOT=<path.png> to render a snapshot")
	}

	m := New(nil)
	msgs, err := protocol.DecodeMessages([]byte(snapshotFixture))
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		m.apply(msg)
	}

	w := test.NewWindow(m)
	defer w.Close()
	w.Resize(fyne.NewSize(520, 820))

	img := w.Canvas().Capture()
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote snapshot to %s", out)
}

const snapshotFixture = `[
  {"version":"v1.0","createSurface":{"surfaceId":"snap","catalogId":"basic",
    "dataModel":{"user":{"name":"Ada"},"kpi":{"revenue":48210.5,"orders":1284},"prefs":{"notify":true,"volume":65,"theme":"dark"}}}},
  {"version":"v1.0","updateComponents":{"surfaceId":"snap","components":[
    {"id":"root","component":"Column","children":["header","greet","div","cards","div2","name","notify","volume","theme","div3","actions"]},
    {"id":"header","component":"Row","children":["hicon","title"]},
    {"id":"hicon","component":"Icon","name":"accountCircle"},
    {"id":"title","component":"Text","weight":"bold","text":"Account overview"},
    {"id":"greet","component":"Text","variant":"caption","text":{"call":"formatString","args":{"value":"Signed in as ${/user/name}"}}},
    {"id":"div","component":"Divider"},
    {"id":"cards","component":"Row","justify":"spaceBetween","children":["c1","c2"]},
    {"id":"c1","component":"Card","child":"c1col"},
    {"id":"c1col","component":"Column","children":["c1l","c1v"]},
    {"id":"c1l","component":"Text","variant":"caption","text":"Revenue"},
    {"id":"c1v","component":"Text","weight":"bold","text":{"call":"formatCurrency","args":{"value":{"path":"/kpi/revenue"}}}},
    {"id":"c2","component":"Card","child":"c2col"},
    {"id":"c2col","component":"Column","children":["c2l","c2v"]},
    {"id":"c2l","component":"Text","variant":"caption","text":"Orders"},
    {"id":"c2v","component":"Text","weight":"bold","text":{"path":"/kpi/orders"}},
    {"id":"div2","component":"Divider"},
    {"id":"name","component":"TextField","label":"Display name","value":{"path":"/user/name"}},
    {"id":"notify","component":"CheckBox","label":"Enable notifications","value":{"path":"/prefs/notify"}},
    {"id":"volume","component":"Slider","label":"Volume","min":0,"max":100,"steps":20,"value":{"path":"/prefs/volume"}},
    {"id":"theme","component":"ChoicePicker","label":"Theme","variant":"mutuallyExclusive","value":{"path":"/prefs/theme"},
      "options":[{"label":"Light","value":"light"},{"label":"Dark","value":"dark"}]},
    {"id":"div3","component":"Divider"},
    {"id":"actions","component":"Row","children":["save","cancel"]},
    {"id":"savel","component":"Text","text":"Save changes"},
    {"id":"save","component":"Button","variant":"primary","child":"savel","action":{"event":{"name":"save"}}},
    {"id":"cancell","component":"Text","text":"Cancel"},
    {"id":"cancel","component":"Button","variant":"borderless","child":"cancell","action":{"event":{"name":"cancel"}}}
  ]}}
]`

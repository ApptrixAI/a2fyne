package a2fyne

import (
	"strings"
	"testing"
)

func TestCatalogID(t *testing.T) {
	if got := catalogID(); got != "https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json" {
		t.Fatalf("unexpected catalog id %q", got)
	}
}

func TestComponentNames(t *testing.T) {
	names := componentNames()
	joined := strings.Join(names, ",")
	for _, want := range []string{"Text", "Column", "Button", "TextField", "Modal"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %s in %v", want, names)
		}
	}
	for _, skip := range []string{"Video", "AudioPlayer"} {
		if strings.Contains(joined, skip) {
			t.Errorf("unsupported %s advertised in %v", skip, names)
		}
	}
	if !sort_IsSorted(names) {
		t.Errorf("names not sorted: %v", names)
	}
}

func sort_IsSorted(s []string) bool {
	for i := 1; i < len(s); i++ {
		if s[i-1] > s[i] {
			return false
		}
	}
	return true
}

func TestInstructions(t *testing.T) {
	p := Instructions("render_surface")
	for _, want := range []string{"render_surface", catalogID(), "[UI EVENT]", "formatString"} {
		if !strings.Contains(p, want) {
			t.Errorf("instructions missing %q", want)
		}
	}
	if p != Instructions("render_surface") {
		t.Error("instructions are not deterministic")
	}
}

func TestToolInputMessages(t *testing.T) {
	wrapped := Messages(`{"messages":[{"version":"v1.0"}]}`)
	if got := string(ToolInputMessages(wrapped)); got != `[{"version":"v1.0"}]` {
		t.Errorf("wrapped: got %s", got)
	}
	bare := Messages(`[{"version":"v1.0"}]`)
	if got := string(ToolInputMessages(bare)); got != string(bare) {
		t.Errorf("bare: got %s", got)
	}
}

func TestEventPrompt(t *testing.T) {
	ev := Event{SurfaceID: "main", Name: "submit", DataModel: map[string]any{"name": "Ann"}}
	p := ev.Prompt()
	for _, want := range []string{"[UI EVENT]", `"submit"`, `"main"`, `"name": "Ann"`} {
		if !strings.Contains(p, want) {
			t.Errorf("event prompt missing %q:\n%s", want, p)
		}
	}
}

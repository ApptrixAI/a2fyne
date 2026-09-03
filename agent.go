package a2fyne

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Message represents a raw JSON message
type Message []byte

// Messages represents an array of raw JSON messages
type Messages []byte

// basicCatalogJSON is the A2UI v1.0 basic catalog definition. It is the source
// of truth for the catalog id and the model-facing guidance in Instructions.
//
//go:embed catalog_basic.json
var basicCatalogJSON []byte

// unsupported lists basic-catalog components this renderer does not draw, so
// they are left out of the guidance given to a model.
var unsupported = map[string]bool{"Video": true, "AudioPlayer": true}

type catalog struct {
	CatalogID    string                     `json:"catalogId"`
	Instructions string                     `json:"instructions"`
	Components   map[string]json.RawMessage `json:"components"`
}

func basicCatalog() catalog {
	var cat catalog
	_ = json.Unmarshal(basicCatalogJSON, &cat)
	return cat
}

// catalogID returns the id of the A2UI catalog this package renders. An agent
// must reference it in every createSurface message.
func catalogID() string {
	return basicCatalog().CatalogID
}

// componentNames returns the sorted names of the catalog components this
// package renders.
func componentNames() []string {
	cat := basicCatalog()
	names := make([]string, 0, len(cat.Components))
	for n := range cat.Components {
		if !unsupported[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// Instructions returns system-prompt text that teaches a language model how to
// produce A2UI messages this package can render: the message sequence, the
// component model, data binding, actions, and the catalog's own guidance.
//
// tool is the name of the function-calling tool the model should invoke with an
// array of A2UI messages (see ToolDescription and ToolInputSchema). Events the
// model receives via Event.Prompt are described as "[UI EVENT]" turns.
//
// Applications typically prepend their own persona and append this text as the
// system prompt.
func Instructions(tool string) string {
	cat := basicCatalog()

	var b strings.Builder
	fmt.Fprintf(&b, "You can render live, interactive UI to the user by calling the %s tool — it is rendered ", tool)
	b.WriteString("natively with Fyne widgets. Prefer a rendered UI whenever the user wants to input structured data, ")
	b.WriteString("make a choice, see a dashboard, or interact — and use text for explanation and conversation.\n\n")
	fmt.Fprintf(&b, "When you call %s, pass a JSON array of A2UI v1.0 messages:\n", tool)
	b.WriteString(`- First: {"version":"v1.0","createSurface":{"surfaceId":"<id>","catalogId":"` + cat.CatalogID + `","dataModel":{ ...seed values... }}}` + "\n")
	b.WriteString(`- Then: {"version":"v1.0","updateComponents":{"surfaceId":"<id>","components":[ ... ]}}` + "\n")
	b.WriteString("- To change a surface already on screen, reuse its surfaceId with updateComponents or updateDataModel.\n\n")
	b.WriteString("A2UI rules:\n")
	b.WriteString("- Components are an adjacency list. Every tree starts at the component with id \"root\". Parents reference children by id via `children` (Row/Column/List) or `child` (Card/Button).\n")
	b.WriteString("- Available components: " + strings.Join(componentNames(), ", ") + ".\n")
	b.WriteString("- Bind inputs (TextField, CheckBox, Slider, ChoicePicker) to the data model with {\"path\":\"/some/path\"} and seed their values in dataModel.\n")
	b.WriteString("- A Button has a `child` referencing a Text id and an `action`: {\"event\":{\"name\":\"...\"}} for a server action (it comes back to you as a [UI EVENT]) or {\"functionCall\":{\"call\":\"openUrl\",\"args\":{\"url\":\"...\"}}}.\n")
	b.WriteString("- Text supports weight:\"bold\" and variant:\"caption\". Use Divider between sections; keep the layout a single top-level Column.\n\n")
	b.WriteString("When a [UI EVENT] arrives, the user interacted with the UI (e.g. pressed a submit button). Respond conversationally using the provided data-model snapshot, and update the surface if it helps (e.g. show a confirmation, clear the form, advance a step).\n\n")
	b.WriteString("Catalog guidance:\n")
	b.WriteString(cat.Instructions)
	return b.String()
}

// ToolDescription returns a description for the function-calling tool through
// which a model renders UI. Pair it with ToolInputSchema when declaring the
// tool to the model, and use ToolInputMessages to read what the model sends.
func ToolDescription() string {
	return "Render an interactive UI to the user with the A2UI protocol. Call this whenever a form, " +
		"dashboard, chooser, settings panel, product card, or other interactive interface would serve " +
		"the user better than plain text. Pass the full ordered array of A2UI messages (a createSurface " +
		"followed by updateComponents, and optionally updateDataModel). To update a UI already on screen, " +
		"reuse its surfaceId with updateComponents/updateDataModel instead of creating a new surface."
}

// ToolInputSchema returns the JSON Schema for the render tool's input: an
// object with a required "messages" array of A2UI message objects.
func ToolInputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"messages": map[string]any{
				"type":        "array",
				"description": "Ordered array of A2UI protocol message objects to apply.",
				"items":       map[string]any{"type": "object"},
			},
		},
		"required": []string{"messages"},
	}
}

// ToolInputMessages extracts the A2UI message array from a render tool call's
// input, ready to pass to A2Fyne.ParseAll. It accepts the {"messages": [...]}
// shape declared by ToolInputSchema, and falls back to the raw input so a model
// that sends a bare array still renders.
func ToolInputMessages(input []byte) Messages {
	var in struct {
		Messages json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(input, &in); err == nil && len(in.Messages) > 0 {
		return Messages(in.Messages)
	}
	return input
}

// Prompt formats the event as a conversational turn to feed back to the agent,
// in the "[UI EVENT]" form described by Instructions. It names the action and
// surface and includes the data-model snapshot.
func (ev Event) Prompt() string {
	data, _ := json.MarshalIndent(ev.DataModel, "", "  ")
	return fmt.Sprintf(
		"[UI EVENT] The user triggered the %q action on the surface %q.\nCurrent data model:\n%s\n\n"+
			"Acknowledge what they did and update or replace the surface if appropriate.",
		ev.Name, ev.SurfaceID, string(data))
}

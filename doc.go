// Package a2fyne renders agent-generated user interfaces described in the A2UI
// protocol (https://a2ui.org) using the Fyne toolkit.
//
// A2UI ("Agent to UI") lets an AI agent describe a UI as a stream of declarative
// JSON messages rather than emitting code. Each message creates a surface,
// streams in Component definitions, or updates a separate data model. A client
// renders those messages using its own trusted widget catalog — here, Fyne.
// This keeps agent output "safe like data, but expressive like code".
//
// # Usage
//
// Create a A2Fyne, place it in a window (it is a fyne.Widget), and feed it
// messages as they arrive from the agent:
//
//	m := a2fyne.NewManager(func(ev a2fyne.Event) {
//		// A Component action fired — reply by streaming more messages.
//	})
//	win.SetContent(m)
//
//	m.ParseAll(jsonFromAgent) // safe to call from a background goroutine
//
// # Prompting an agent
//
// [Instructions] returns system-prompt text teaching a model to emit A2UI this
// package renders; [ToolDescription] and [ToolInputSchema] declare a render
// tool, [ToolInputMessages] unpacks its calls, and [Event.Prompt] formats an
// interaction as the next conversational turn.
//
// # Model
//
//   - Components form an adjacency list keyed by id; each references its
//     children by id (see [Component]).
//   - Property values are dynamic: a literal, a data binding ({"path": ...})
//     resolved via JSON Pointer, or a function call ({"call": ...}).
//   - The [dataModel] is addressed with RFC 6901 JSON Pointers and is observable,
//     so bound widgets update live and inputs write back through two-way binding.
//   - Component actions dispatch server [Event]s (with a snapshot of the data
//     model) or run local functions such as openUrl.
//
// The renderer targets the A2UI v1.0 basic catalog: Text, Image, Icon, Row,
// Column, List, Card, Tabs, Divider, Button, TextField, CheckBox, ChoicePicker,
// Slider, DateTimeInput and Modal.
package a2fyne

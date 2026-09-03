# a2fyne — A2UI rendered with Fyne

`a2fyne` renders **agent-generated user interfaces** described in the
[A2UI protocol](https://a2ui.org) using the [Fyne](https://fyne.io) toolkit.

A2UI ("Agent to UI") lets an AI agent describe an interface as a stream of
declarative JSON messages instead of emitting code. The agent streams *what* it
wants shown; the client renders it with its own trusted widget catalog — here,
native Fyne widgets. UIs generated this way are **safe like data, but
expressive like code**: the agent can only compose components the client already
trusts.

```
  prompt ──▶  agent  ──▶  A2UI messages (JSON stream)  ──▶  a2fyne.Manager  ──▶  live Fyne UI
                                                                  ▲                     │
                                                                  └── events / data ────┘
```
## Usage

```go
import fyne2ui "apptrix.ai/a2fyne"

// A Manager is a widget that shows the active surface; place it in a window.
m := a2fyne.NewManager(func(ev a2fyne.Event) {
    // A rendered component fired a server action. ev.DataModel is a snapshot
    // of the surface's data — reply by streaming more messages back.
})
win.SetContent(m)

// Feed it messages as they arrive from the agent (safe from any goroutine).
msgs, _ := a2fyne.DecodeMessages(jsonFromAgent)
m.ApplyAll(msgs)
```

### Prompting an agent

The package also carries what an LLM needs to target this renderer, so apps
don't have to hand-write it:

```go
// System prompt: your persona, then the A2UI rules and catalog guidance.
system := "You are a helpful assistant…\n\n" + a2fyne.Instructions("render_surface")

// Declare a tool the model calls with an array of A2UI messages.
desc, schema := a2fyne.ToolDescription(), a2fyne.ToolInputSchema()

// When the model calls it, hand the messages to the renderer …
m.ParseAll(a2fyne.ToolInputMessages(toolCall.Input))

// … and feed UI interactions back as the next turn.
onEvent := func(ev a2fyne.Event) { conversation.Add(ev.Prompt()) }
```

`CatalogID` and `ComponentNames` expose the embedded basic catalog for custom
prompts.

### Model

- **Components** form an adjacency list keyed by `id`; each references its
  children by id (`children` for Row/Column/List, `child` for Card/Button).
  Every tree starts at the component with id `"root"`.
- **Dynamic properties** are a literal, a data binding (`{"path": "/a/b"}`
  resolved via [RFC 6901](https://www.rfc-editor.org/rfc/rfc6901) JSON Pointer),
  or a function call (`{"call": "formatCurrency", "args": {...}}`).
- **The data model** is separate from UI structure and is observable, so bound
  `Text` updates live and inputs write back through **two-way binding**.
- **Actions** dispatch server `Event`s (with a data-model snapshot) or run local
  functions such as `openUrl`.
- **Templates**: a `children` value of `{"componentId": "...", "path": "/list"}`
  repeats a component once per element of a data-model list.

### Supported catalog

Targets the A2UI v1.0 *basic* catalog:

`Text` · `Image` · `Icon` · `Row` · `Column` · `List` · `Card` · `Tabs` ·
`Divider` · `Button` · `TextField` · `CheckBox` · `ChoicePicker` · `Slider` ·
`DateTimeInput` · `Modal`

Catalog functions: `formatString`, `formatNumber`, `formatCurrency`,
`formatDate`, `pluralize`, `openUrl`, and the validation predicates `required`,
`email`, `regex`, `length`, `numeric`, `and`, `or`, `not`.

## Development

```shell
go test ./...                                   # unit + render tests
go vet ./...

# Render a surface to a PNG for visual inspection:
A2UI_SNAPSHOT=/tmp/a2ui.png go test ./fyne2ui/ -run TestSnapshot
```

## Notes & limitations

- Layout `justify`/`align` are approximated with spacers, since Fyne's box
  layouts don't expose flexbox-style distribution directly.
- `Image` loads from its URL over the network; `DateTimeInput` is approximated
  with a text entry (Fyne has no native date picker); `Video`/`AudioPlayer`
  are not rendered.
- Template lists render against the data model present at build time; growing a
  bound list re-renders on the next `updateComponents`.

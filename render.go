package a2fyne

import (
	"encoding/json"
	"net/url"
	"strconv"

	"apptrix.ai/a2fyne/internal/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// renderComponent renders the Component with the given id, resolving relative
// data paths against scope. inRow reports whether the parent container lays its
// children out horizontally, which changes how text claims width. Unknown ids
// and types degrade to a visible placeholder rather than failing the surface.
func (s *surface) renderComponent(id, scope string, inRow bool) fyne.CanvasObject {
	c := s.component(id)
	if c == nil {
		return widget.NewLabel("⟨missing: " + id + "⟩")
	}
	switch c.Type {
	case "Text":
		return s.renderText(c, scope, inRow)
	case "Image":
		return s.renderImage(c, scope)
	case "Icon":
		return s.renderIcon(c, scope)
	case "Row":
		return s.renderLinear(c, scope, true, inRow)
	case "Column", "List":
		return s.renderLinear(c, scope, false, inRow)
	case "Card":
		return s.renderCard(c, scope, inRow)
	case "Tabs":
		return s.renderTabs(c, scope, inRow)
	case "Divider":
		return s.renderDivider(c)
	case "Button":
		return s.renderButton(c, scope)
	case "TextField":
		return s.renderTextField(c, scope)
	case "CheckBox":
		return s.renderCheckBox(c, scope)
	case "ChoicePicker":
		return s.renderChoicePicker(c, scope)
	case "Slider":
		return s.renderSlider(c, scope)
	case "DateTimeInput":
		return s.renderDateTime(c, scope)
	case "Modal":
		return s.renderModal(c, scope)
	default:
		return widget.NewLabel("⟨unsupported: " + c.Type + "⟩")
	}
}

// --- Text ---

func (s *surface) renderText(c *protocol.Component, scope string, inRow bool) fyne.CanvasObject {
	raw, _ := textProp(c)
	variant := s.propString(c, "variant", scope)
	weight := s.propString(c, "weight", scope)

	style := widget.RichTextStyle{Inline: false}
	style.ColorName = theme.ColorNameForeground
	style.TextStyle.Bold = weight == "bold"
	switch variant {
	case "caption":
		style.SizeName = theme.SizeNameCaptionText
	default:
		style.SizeName = theme.SizeNameText
	}

	seg := &widget.TextSegment{Text: s.res.ResolveString(raw, scope), Style: style}
	rt := widget.NewRichText(seg)
	// A Column hands its children the full container width, so prose can wrap to
	// it. A Row gives each child only its minimum width, and a wrapping RichText
	// reports a near-zero minimum there — it would collapse to one character per
	// line — so inside a Row text keeps its natural width instead.
	if inRow {
		rt.Wrapping = fyne.TextWrapOff
	} else {
		rt.Wrapping = fyne.TextWrapWord
	}
	s.bind(raw, scope, func() {
		seg.Text = s.res.ResolveString(raw, scope)
		rt.Refresh()
	})
	return rt
}

// --- Image ---

func (s *surface) renderImage(c *protocol.Component, scope string) fyne.CanvasObject {
	raw, _ := c.Prop("url")
	src := s.res.ResolveString(raw, scope)
	var img *canvas.Image
	if uri, err := storage.ParseURI(src); err == nil {
		img = canvas.NewImageFromURI(uri)
	} else {
		img = canvas.NewImageFromResource(theme.BrokenImageIcon())
	}
	switch s.propString(c, "fit", scope) {
	case "cover", "fill":
		img.FillMode = canvas.ImageFillStretch
	case "none":
		img.FillMode = canvas.ImageFillOriginal
	default:
		img.FillMode = canvas.ImageFillContain
	}
	// Approximate the catalog size variants.
	size := float32(160)
	switch s.propString(c, "variant", scope) {
	case "icon":
		size = 32
	case "avatar":
		size = 48
	case "smallFeature":
		size = 96
	case "mediumFeature":
		size = 160
	case "largeFeature", "header":
		size = 260
	}
	img.SetMinSize(fyne.NewSize(size, size))
	return img
}

// --- Icon ---

func (s *surface) renderIcon(c *protocol.Component, scope string) fyne.CanvasObject {
	name := s.propString(c, "name", scope)
	return widget.NewIcon(iconResource(name))
}

// --- Row / Column / List ---

func (s *surface) renderLinear(c *protocol.Component, scope string, horizontal, inRow bool) fyne.CanvasObject {
	if c.Type == "List" {
		horizontal = s.propString(c, "direction", scope) == "horizontal"
	}
	raw, _ := c.Prop("children")
	justify := s.propString(c, "justify", scope)

	// inRow is sticky: a Column nested in a Row is itself only as wide as its
	// minimum, so its children cannot claim a full container width either.
	childInRow := horizontal || inRow
	box := arrange(s.renderChildren(raw, scope, childInRow), horizontal, justify)
	// A templated child list depends on data that may arrive (or change length)
	// after this pass, so re-expand the template when the bound list changes.
	if base, ok := s.templatePath(raw, scope); ok {
		s.track(s.data.Subscribe(base, func() {
			fresh := arrange(s.renderChildren(raw, scope, childInRow), horizontal, justify)
			box.Layout = fresh.Layout
			box.Objects = fresh.Objects
			box.Refresh()
		}))
	}
	return box
}

// child is a rendered Component together with the share of leftover space it
// claims from its Row or Column.
type child struct {
	obj    fyne.CanvasObject
	weight float32
}

// arrange lays children along an axis, approximating A2UI justify semantics with
// spacers since Fyne's box layouts do not expose them directly. When any child
// declares a weight the container switches to a weighted box layout so that
// leftover space is shared out in proportion.
func arrange(children []child, horizontal bool, justify string) *fyne.Container {
	spacer := func() fyne.CanvasObject { return layout.NewSpacer() }
	var items []fyne.CanvasObject
	weights := map[fyne.CanvasObject]float32{}
	weighted := false
	add := func(c child) {
		items = append(items, c.obj)
		if c.weight > 0 {
			weights[c.obj] = c.weight
			weighted = true
		}
	}
	switch justify {
	case "center":
		items = append(items, spacer())
		for _, c := range children {
			add(c)
		}
		items = append(items, spacer())
	case "end":
		items = append(items, spacer())
		for _, c := range children {
			add(c)
		}
	case "spaceBetween", "spaceAround", "spaceEvenly":
		for i, c := range children {
			if i > 0 {
				items = append(items, spacer())
			}
			add(c)
		}
	default: // start, stretch, unset
		for _, c := range children {
			add(c)
		}
	}
	if weighted {
		return container.New(&weightedBox{horizontal: horizontal, weights: weights}, items...)
	}
	if horizontal {
		return container.NewHBox(items...)
	}
	return container.NewVBox(items...)
}

// weightedBox lays children out like Fyne's box layout — each at its minimum
// size along the axis — but hands any leftover space to the children that
// declared an A2UI weight, in proportion. Spacers count as weight 1 so justify
// still works alongside weighted children.
type weightedBox struct {
	horizontal bool
	weights    map[fyne.CanvasObject]float32
}

func (w *weightedBox) share(o fyne.CanvasObject) float32 {
	if isSpacer(o) {
		return 1
	}
	return w.weights[o]
}

func (w *weightedBox) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	padding := theme.Padding()
	var total, totalWeight float32
	visible := 0
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		totalWeight += w.share(o)
		if isSpacer(o) {
			continue
		}
		visible++
		total += w.along(o.MinSize())
	}
	extra := w.along(size) - total - padding*float32(visible-1)
	perWeight := float32(0)
	if extra > 0 && totalWeight > 0 {
		perWeight = extra / totalWeight
	}

	var x, y float32
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		o.Move(fyne.NewPos(x, y))
		grow := perWeight * w.share(o)
		if isSpacer(o) {
			if w.horizontal {
				o.Resize(fyne.NewSize(grow, size.Height))
				x += grow
			} else {
				o.Resize(fyne.NewSize(size.Width, grow))
				y += grow
			}
			continue
		}
		min := o.MinSize()
		if w.horizontal {
			o.Resize(fyne.NewSize(min.Width+grow, size.Height))
			x += padding + min.Width + grow
		} else {
			o.Resize(fyne.NewSize(size.Width, min.Height+grow))
			y += padding + min.Height + grow
		}
	}
}

// MinSize matches the unweighted box layout: weights only distribute space that
// is already available, they never demand more.
func (w *weightedBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	padding := theme.Padding()
	addPadding := false
	for _, o := range objects {
		if !o.Visible() || isSpacer(o) {
			continue
		}
		childMin := o.MinSize()
		if w.horizontal {
			min.Height = fyne.Max(childMin.Height, min.Height)
			min.Width += childMin.Width
			if addPadding {
				min.Width += padding
			}
		} else {
			min.Width = fyne.Max(childMin.Width, min.Width)
			min.Height += childMin.Height
			if addPadding {
				min.Height += padding
			}
		}
		addPadding = true
	}
	return min
}

func (w *weightedBox) along(s fyne.Size) float32 {
	if w.horizontal {
		return s.Width
	}
	return s.Height
}

func isSpacer(o fyne.CanvasObject) bool {
	_, ok := o.(layout.SpacerObject)
	return ok
}

// renderChildren renders a ChildList: either a static array of Component ids or
// a {componentId, path} template repeated once per data-model list element.
func (s *surface) renderChildren(raw json.RawMessage, scope string, inRow bool) []child {
	if len(raw) == 0 {
		return nil
	}
	render := func(id, scope string) child {
		return child{obj: s.renderComponent(id, scope, inRow), weight: s.layoutWeight(id, scope)}
	}
	var ids []string
	if err := json.Unmarshal(raw, &ids); err == nil {
		out := make([]child, 0, len(ids))
		for _, id := range ids {
			out = append(out, render(id, scope))
		}
		return out
	}
	if base, ok := s.templatePath(raw, scope); ok {
		tmpl, _ := decodeTemplate(raw)
		listVal, _ := s.data.Get(base)
		list, _ := listVal.([]any)
		out := make([]child, 0, len(list))
		for i := range list {
			out = append(out, render(tmpl.ComponentID, base+"/"+strconv.Itoa(i)))
		}
		return out
	}
	return nil
}

// layoutWeight reads a child's "weight": the catalog's flex-grow analogue, the
// share of a Row or Column's leftover space the child claims. Agents also send
// the font weight ("bold") in this property; that parses as no layout weight,
// and renderText reads the same property for boldness.
func (s *surface) layoutWeight(id, scope string) float32 {
	c := s.component(id)
	if c == nil {
		return 0
	}
	raw, ok := c.Prop("weight")
	if !ok {
		return 0
	}
	if w := s.res.ResolveNumber(raw, scope, 0); w > 0 {
		return float32(w)
	}
	return 0
}

// childTemplate is the {componentId, path} form of a ChildList: one instance of
// componentId per element of the list at path.
type childTemplate struct {
	ComponentID string `json:"componentId"`
	Path        string `json:"path"`
}

func decodeTemplate(raw json.RawMessage) (childTemplate, bool) {
	var t childTemplate
	if err := json.Unmarshal(raw, &t); err != nil || t.ComponentID == "" {
		return childTemplate{}, false
	}
	return t, true
}

// templatePath returns the absolute data path a templated ChildList iterates,
// or false when the children are a static id array.
func (s *surface) templatePath(raw json.RawMessage, scope string) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var ids []string
	if json.Unmarshal(raw, &ids) == nil {
		return "", false
	}
	t, ok := decodeTemplate(raw)
	if !ok {
		return "", false
	}
	return protocol.AbsPath(t.Path, scope), true
}

// --- Card ---

func (s *surface) renderCard(c *protocol.Component, scope string, inRow bool) fyne.CanvasObject {
	child := s.propString(c, "child", scope)
	var content fyne.CanvasObject
	if child != "" {
		content = s.renderComponent(child, scope, inRow)
	}
	card := widget.NewCard("", "", content)
	return card
}

// --- Tabs ---

func (s *surface) renderTabs(c *protocol.Component, scope string, inRow bool) fyne.CanvasObject {
	raw, _ := c.Prop("tabs")
	var tabs []struct {
		Title json.RawMessage `json:"title"`
		Child string          `json:"child"`
	}
	tabsWidget := container.NewAppTabs()
	if err := json.Unmarshal(raw, &tabs); err == nil {
		for _, t := range tabs {
			title := s.res.ResolveString(t.Title, scope)
			var content fyne.CanvasObject = widget.NewLabel("")
			if t.Child != "" {
				content = s.renderComponent(t.Child, scope, inRow)
			}
			tabsWidget.Append(container.NewTabItem(title, content))
		}
	}
	if len(tabsWidget.Items) == 0 {
		if child := s.propString(c, "child", scope); child != "" {
			return s.renderComponent(child, scope, inRow)
		}
	}
	return tabsWidget
}

// --- Divider ---

func (s *surface) renderDivider(*protocol.Component) fyne.CanvasObject {
	return widget.NewSeparator()
}

// --- Button ---

func (s *surface) renderButton(c *protocol.Component, scope string) fyne.CanvasObject {
	child := s.propString(c, "child", scope)
	content := s.childContent(child, scope)
	btn := widget.NewButtonWithIcon(content.label, content.icon, func() { s.runAction(c, scope) })
	// The label may come from a binding whose data lands after this pass.
	content.rebind(s, scope, func(l string) { btn.SetText(l) })
	switch s.propString(c, "variant", scope) {
	case "primary":
		btn.Importance = widget.HighImportance
	case "borderless":
		btn.Importance = widget.LowImportance
	}
	return btn
}

// runAction executes a Component's action: a server Event or a local function.
func (s *surface) runAction(c *protocol.Component, scope string) {
	raw, ok := c.Prop("action")
	if !ok {
		return
	}
	var action struct {
		Event *struct {
			Name    string         `json:"name"`
			Context map[string]any `json:"context"`
		} `json:"event"`
		FunctionCall json.RawMessage `json:"functionCall"`
	}
	if err := json.Unmarshal(raw, &action); err != nil {
		return
	}
	switch {
	case action.Event != nil:
		s.dispatch(action.Event.Name, action.Event.Context)
	case len(action.FunctionCall) > 0:
		s.runLocalFunction(action.FunctionCall, scope)
	}
}

// runLocalFunction executes a client-side function call such as openUrl.
func (s *surface) runLocalFunction(raw json.RawMessage, scope string) {
	var fc struct {
		Call string          `json:"call"`
		Args json.RawMessage `json:"args"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return
	}
	if fc.Call == "openUrl" {
		args := map[string]json.RawMessage{}
		_ = json.Unmarshal(fc.Args, &args)
		target := s.res.ResolveString(args["url"], scope)
		if u, err := url.Parse(target); err == nil && fyne.CurrentApp() != nil {
			_ = fyne.CurrentApp().OpenURL(u)
		}
	}
}

// --- TextField ---

func (s *surface) renderTextField(c *protocol.Component, scope string) fyne.CanvasObject {
	valRaw, _ := c.Prop("value")
	path, bound := protocol.BindingPath(valRaw, scope)

	var entry *widget.Entry
	switch s.propString(c, "variant", scope) {
	case "longText":
		entry = widget.NewMultiLineEntry()
		entry.Wrapping = fyne.TextWrapWord
	case "obscured":
		entry = widget.NewPasswordEntry()
	default:
		entry = widget.NewEntry()
	}
	entry.SetPlaceHolder(s.propString(c, "placeholder", scope))
	entry.SetText(s.res.ResolveString(valRaw, scope))

	if bound {
		entry.OnChanged = func(txt string) { s.data.Set(path, txt) }
		// Reflect external data changes without clobbering the user mid-edit.
		s.track(s.data.Subscribe(path, func() {
			if v := s.data.GetString(path); v != entry.Text {
				entry.SetText(v)
			}
		}))
	}

	checks := s.parseChecks(c, scope)
	if len(checks) > 0 {
		entry.Validator = func(string) error { return runChecks(checks) }
	}
	return labelled(s.propString(c, "label", scope), entry)
}

// --- CheckBox ---

func (s *surface) renderCheckBox(c *protocol.Component, scope string) fyne.CanvasObject {
	valRaw, _ := c.Prop("value")
	path, bound := protocol.BindingPath(valRaw, scope)
	check := widget.NewCheck(s.propString(c, "label", scope), nil)
	check.SetChecked(s.res.ResolveBool(valRaw, scope))
	if bound {
		check.OnChanged = func(b bool) { s.data.Set(path, b) }
		s.track(s.data.Subscribe(path, func() {
			if v := s.res.ResolveBool(valRaw, scope); v != check.Checked {
				check.SetChecked(v)
			}
		}))
	}
	return check
}

// --- ChoicePicker ---

func (s *surface) renderChoicePicker(c *protocol.Component, scope string) fyne.CanvasObject {
	valRaw, _ := c.Prop("value")
	path, bound := protocol.BindingPath(valRaw, scope)
	options := s.parseOptions(c, scope)
	labels := make([]string, len(options))
	valueByLabel := map[string]string{}
	labelByValue := map[string]string{}
	for i, o := range options {
		labels[i] = o.Label
		valueByLabel[o.Label] = o.Value
		labelByValue[o.Value] = o.Label
	}

	multi := s.propString(c, "variant", scope) == "multipleSelection"
	if multi {
		group := widget.NewCheckGroup(labels, nil)
		if bound {
			group.OnChanged = func(sel []string) {
				vals := make([]any, 0, len(sel))
				for _, l := range sel {
					vals = append(vals, valueByLabel[l])
				}
				s.data.Set(path, vals)
			}
		}
		return labelled(s.propString(c, "label", scope), group)
	}

	radio := widget.NewRadioGroup(labels, nil)
	radio.Selected = labelByValue[s.res.ResolveString(valRaw, scope)]
	if bound {
		radio.OnChanged = func(sel string) { s.data.Set(path, valueByLabel[sel]) }
		s.track(s.data.Subscribe(path, func() {
			if l := labelByValue[s.data.GetString(path)]; l != radio.Selected {
				radio.SetSelected(l)
			}
		}))
	}
	return labelled(s.propString(c, "label", scope), radio)
}

type choiceOption struct{ Label, Value string }

func (s *surface) parseOptions(c *protocol.Component, scope string) []choiceOption {
	raw, ok := c.Prop("options")
	if !ok {
		return nil
	}
	// Options may be a literal array, or a binding to one. Resolve first.
	v := s.res.Resolve(raw, scope)
	list, _ := v.([]any)
	var out []choiceOption
	for _, item := range list {
		switch t := item.(type) {
		case string:
			out = append(out, choiceOption{Label: t, Value: t})
		case map[string]any:
			label := protocol.ValueToString(t["label"])
			value := protocol.ValueToString(t["value"])
			if value == "" {
				value = label
			}
			if label == "" {
				label = value
			}
			out = append(out, choiceOption{Label: label, Value: value})
		}
	}
	return out
}

// --- Slider ---

func (s *surface) renderSlider(c *protocol.Component, scope string) fyne.CanvasObject {
	valRaw, _ := c.Prop("value")
	path, bound := protocol.BindingPath(valRaw, scope)
	minRaw, _ := c.Prop("min")
	maxRaw, _ := c.Prop("max")
	min := s.res.ResolveNumber(minRaw, scope, 0)
	max := s.res.ResolveNumber(maxRaw, scope, 100)
	slider := widget.NewSlider(min, max)
	if stepsRaw, ok := c.Prop("steps"); ok {
		if steps := s.res.ResolveNumber(stepsRaw, scope, 0); steps > 0 {
			slider.Step = (max - min) / steps
		}
	}
	slider.SetValue(s.res.ResolveNumber(valRaw, scope, min))
	valueLabel := widget.NewLabel(strconv.FormatFloat(slider.Value, 'g', -1, 64))
	slider.OnChanged = func(f float64) {
		valueLabel.SetText(strconv.FormatFloat(f, 'g', -1, 64))
		if bound {
			s.data.Set(path, f)
		}
	}
	row := container.NewBorder(nil, nil, nil, valueLabel, slider)
	return labelled(s.propString(c, "label", scope), row)
}

// --- DateTimeInput (approximated with a text entry) ---

func (s *surface) renderDateTime(c *protocol.Component, scope string) fyne.CanvasObject {
	valRaw, _ := c.Prop("value")
	path, bound := protocol.BindingPath(valRaw, scope)
	entry := widget.NewEntry()
	entry.SetPlaceHolder("YYYY-MM-DD")
	entry.SetText(s.res.ResolveString(valRaw, scope))
	if bound {
		entry.OnChanged = func(txt string) { s.data.Set(path, txt) }
	}
	return labelled(s.propString(c, "label", scope), entry)
}

// --- Modal ---

func (s *surface) renderModal(c *protocol.Component, scope string) fyne.CanvasObject {
	trigger := s.propString(c, "trigger", scope)
	content := s.childContent(trigger, scope)
	label := content.label
	if label == "" && content.icon == nil {
		label = "Open"
	}
	return widget.NewButtonWithIcon(label, content.icon, func() {
		app := fyne.CurrentApp()
		if app == nil {
			return
		}
		var content fyne.CanvasObject = widget.NewLabel("")
		if cc := s.propString(c, "content", scope); cc != "" {
			content = s.renderComponent(cc, scope, false)
		}
		w := app.NewWindow(label)
		w.SetContent(container.NewPadded(content))
		w.Resize(fyne.NewSize(360, 240))
		w.Show()
	})
}

// --- shared helpers ---

// textProp returns the content property of a Text Component. The catalog names
// it "text", but agents frequently emit "value" instead (the spelling used by
// the input components), so accept that alias rather than rendering a blank.
func textProp(c *protocol.Component) (json.RawMessage, bool) {
	if raw, ok := c.Prop("text"); ok {
		return raw, true
	}
	return c.Prop("value")
}

// propString resolves a property to a string ("" if absent).
func (s *surface) propString(c *protocol.Component, name, scope string) string {
	if raw, ok := c.Prop(name); ok {
		return s.res.ResolveString(raw, scope)
	}
	return ""
}

// buttonContent is a child Component subtree flattened into what a Fyne button
// can show: a label, an optional leading icon, and the raw text values behind
// the label so it can be re-resolved when their data changes.
type buttonContent struct {
	id    string
	label string
	icon  fyne.Resource
	texts []json.RawMessage
}

// rebind re-flattens the subtree and hands the fresh label to set whenever any
// binding the label depends on changes.
func (b buttonContent) rebind(s *surface, scope string, set func(string)) {
	for _, raw := range b.texts {
		s.bind(raw, scope, func() { set(s.childContent(b.id, scope).label) })
	}
}

// childContent flattens the child of a Button or Modal into displayable
// content. The child is usually a Text, but agents also emit a bare Icon or a
// Row wrapping an Icon and a Text, so walk the subtree instead of reading a
// single "text" property.
func (s *surface) childContent(id, scope string) buttonContent {
	out := buttonContent{id: id}
	if id == "" {
		return out
	}
	if s.component(id) == nil {
		out.label = id // surface the dangling reference rather than a blank button
		return out
	}
	seen := map[string]bool{}
	var walk func(string)
	walk = func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		c := s.component(id)
		if c == nil {
			return
		}
		switch c.Type {
		case "Text":
			raw, _ := textProp(c)
			if t := s.res.ResolveString(raw, scope); t != "" {
				if out.label != "" {
					out.label += " "
				}
				out.label += t
			}
			out.texts = append(out.texts, raw)
		case "Icon":
			if out.icon == nil {
				out.icon = iconResource(s.propString(c, "name", scope))
			}
		case "Row", "Column", "List":
			raw, _ := c.Prop("children")
			var ids []string
			if json.Unmarshal(raw, &ids) == nil {
				for _, child := range ids {
					walk(child)
				}
			}
		case "Card":
			walk(s.propString(c, "child", scope))
		}
	}
	walk(id)
	return out
}

// bind resolves value now and re-runs update whenever any dependency changes.
func (s *surface) bind(raw json.RawMessage, scope string, update func()) {
	for _, p := range s.res.Deps(raw, scope) {
		s.track(s.data.Subscribe(p, update))
	}
}

// labelled prefixes a control with a small caption label when one is given.
func labelled(label string, control fyne.CanvasObject) fyne.CanvasObject {
	if label == "" {
		return control
	}
	caption := widget.NewLabelWithStyle(label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVBox(caption, control)
}

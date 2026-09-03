package protocol

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// functions implements the callable catalog functions referenced by
// components — string formatting, number/currency/date formatting, and the
// validation predicates used by input `checks`.
type functions struct{}

func NewFunctions() *functions { return &functions{} }

var templateRe = regexp.MustCompile(`\$\{([^}]+)\}`)

// templatePaths extracts the JSON Pointer references from a formatString
// template such as "Hello ${/user/name}".
func templatePaths(tmpl string) []string {
	var out []string
	for _, m := range templateRe.FindAllStringSubmatch(tmpl, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

// call evaluates a named catalog function and returns its result. Validation
// predicates return a bool; formatters return a string. args is the decoded
// arguments object (map[string]any) whose members may themselves be literals,
// Data bindings or nested function calls.
func (f *functions) call(r *Resolver, name string, args any, scope string) any {
	a, _ := args.(map[string]any)
	argVal := func(key string) any { return r.eval(a[key], scope) }
	argStr := func(key string) string { return ValueToString(argVal(key)) }
	argNum := func(key string, def float64) float64 { return r.evalNumber(a[key], scope, def) }
	has := func(key string) bool { _, ok := a[key]; return ok }

	switch name {
	case "formatString":
		tmpl := argStr("value")
		return templateRe.ReplaceAllStringFunc(tmpl, func(m string) string {
			ptr := strings.TrimSpace(templateRe.FindStringSubmatch(m)[1])
			return r.Data.GetString(AbsPath(ptr, scope))
		})

	case "formatNumber":
		n := argNum("value", 0)
		if has("decimals") {
			return strconv.FormatFloat(n, 'f', int(argNum("decimals", 0)), 64)
		}
		return ValueToString(n)

	case "formatCurrency":
		symbol := "$"
		if has("symbol") {
			symbol = argStr("symbol")
		}
		return symbol + strconv.FormatFloat(argNum("value", 0), 'f', 2, 64)

	case "formatDate":
		return argStr("value")

	case "pluralize":
		if int(argNum("value", 0)) == 1 {
			return argStr("singular")
		}
		return argStr("plural")

	case "required":
		return strings.TrimSpace(argStr("value")) != ""

	case "email":
		return emailRe.MatchString(argStr("value"))

	case "numeric":
		_, err := strconv.ParseFloat(argStr("value"), 64)
		return err == nil

	case "length":
		s := argStr("value")
		if has("min") && len(s) < int(argNum("min", 0)) {
			return false
		}
		if has("max") && len(s) > int(argNum("max", 1<<30)) {
			return false
		}
		return true

	case "regex":
		re, err := regexp.Compile(argStr("pattern"))
		if err != nil {
			return false
		}
		return re.MatchString(argStr("value"))

	case "and":
		for _, v := range asList(argVal("values")) {
			if !Truthy(v) {
				return false
			}
		}
		return true

	case "or":
		for _, v := range asList(argVal("values")) {
			if Truthy(v) {
				return true
			}
		}
		return false

	case "not":
		return !Truthy(argVal("value"))
	}
	return fmt.Sprintf("<unknown fn %q>", name)
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func asList(v any) []any {
	if list, ok := v.([]any); ok {
		return list
	}
	return nil
}

func Truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != "" && t != "false"
	case float64:
		return t != 0
	case nil:
		return false
	default:
		return true
	}
}

// ValueToString renders a JSON-decoded value as human text.
func ValueToString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		// Drop trailing .0 for whole numbers.
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'g', -1, 64)
	default:
		return ""
	}
}

package apidocs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The module has no YAML parser and the spec isn't worth a dependency, so these
// tests check structure with the standard library: every $ref resolves, and the
// documented operations match the routes the SCIM handler registers.

// scimRoutePrefix is the part of each route the spec's server URL already holds.
const scimRoutePrefix = "/scim/v2/{tenantID}"

var refPattern = regexp.MustCompile(`\$ref:\s*["']?#/([^"'\s},]+)`)

var httpMethods = []string{"get", "put", "post", "delete", "patch", "options", "head", "trace"}

func readSpec(t *testing.T) string {
	t.Helper()
	b, err := specFS.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatalf("read embedded spec: %v", err)
	}
	spec := string(b)
	if !strings.HasPrefix(spec, "openapi: 3.") {
		t.Fatal("spec does not start with an openapi: 3.x version line")
	}
	// YAML forbids tabs in indentation, and a parser rejects the whole file.
	if strings.Contains(spec, "\t") {
		t.Fatal("spec contains a tab character")
	}
	return spec
}

// specKeys returns every block-mapping key in the spec as a JSON pointer
// without the leading "#/" (e.g. "paths/~1Users/get"), the form $ref uses.
// Block-scalar text and sequence-item lines are skipped, so prose that happens
// to contain a colon is not mistaken for a key.
func specKeys(spec string) map[string]bool {
	type level struct {
		indent int
		key    string
	}
	keys := map[string]bool{}
	var stack []level
	scalarIndent := -1 // indent of the key that owns the current block scalar
	for _, line := range strings.Split(spec, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if scalarIndent >= 0 {
			if indent > scalarIndent {
				continue
			}
			scalarIndent = -1
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if strings.HasPrefix(trimmed, "-") {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key = strings.Trim(key, `"'`)
		key = strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
		if v := strings.TrimSpace(value); strings.HasPrefix(v, "|") || strings.HasPrefix(v, ">") {
			scalarIndent = indent
		}
		stack = append(stack, level{indent, key})
		parts := make([]string, len(stack))
		for i, l := range stack {
			parts[i] = l.key
		}
		keys[strings.Join(parts, "/")] = true
	}
	return keys
}

func TestSpecRefsResolve(t *testing.T) {
	spec := readSpec(t)
	keys := specKeys(spec)
	refs := refPattern.FindAllStringSubmatch(spec, -1)
	if len(refs) == 0 {
		t.Fatal("found no $ref in the spec; the pattern no longer matches it")
	}
	for _, m := range refs {
		if !keys[m[1]] {
			t.Errorf("$ref #/%s does not resolve", m[1])
		}
	}
}

// scimRoutes reads the method-qualified routes registered in the SCIM handler,
// in the spec's "paths/~1Users/get" form. Catch-all patterns without a method
// are not operations and are skipped.
func scimRoutes(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../scim/handler.go", nil, 0)
	if err != nil {
		t.Fatalf("parse SCIM handler: %v", err)
	}
	var routes []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		lit, isLit := call.Args[0].(*ast.BasicLit)
		if !ok || sel.Sel.Name != "HandleFunc" || !isLit || lit.Kind != token.STRING {
			return true
		}
		pattern, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Fatalf("unquote route %s: %v", lit.Value, err)
		}
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			return true
		}
		path, ok = strings.CutPrefix(path, scimRoutePrefix)
		if !ok {
			t.Errorf("route %q is outside %s, which the spec's server URL assumes", pattern, scimRoutePrefix)
			return true
		}
		routes = append(routes, "paths/"+strings.ReplaceAll(path, "/", "~1")+"/"+strings.ToLower(method))
		return true
	})
	if len(routes) == 0 {
		t.Fatal("found no routes in the SCIM handler; the parser no longer matches it")
	}
	return routes
}

// Every registered operation is documented, and every documented operation is
// served, so the spec can't drift from the router in either direction.
func TestSpecMatchesRoutes(t *testing.T) {
	keys := specKeys(readSpec(t))
	routes := scimRoutes(t)

	for _, r := range routes {
		if !keys[r] {
			t.Errorf("route %s is not documented in the spec", r)
		}
	}
	for k := range keys {
		parts := strings.Split(k, "/")
		if len(parts) == 3 && parts[0] == "paths" && slices.Contains(httpMethods, parts[2]) && !slices.Contains(routes, k) {
			t.Errorf("spec documents %s, which no route serves", k)
		}
	}
}

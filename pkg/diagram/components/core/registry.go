package core

import (
	"sort"
	"strings"
)

// componentTypes maps every accepted type name, lower-cased, to its canonical
// name. Aliases point at the canonical type they draw as. Type names are
// matched case-insensitively, so `db:database` and `db:Database` are the same.
//
// Adding a component: add its canonical name here, then handle it in
// buildComponentTree / layoutVMChildren (pkg/layout) and drawNode
// (pkg/diagram). An unregistered type is reported as an error instead of
// being dropped from the drawing.
var componentTypes = map[string]string{
	"browser":          "Browser",
	"vm":               "VM",
	"server":           "Server",
	"terminal":         "Terminal",
	"database":         "Database",
	"cylinder":         "Cylinder",
	"led":              "Led",
	"messagequeue":     "MessageQueue",
	"queue":            "MessageQueue",
	"cdn":              "CDN",
	"edge":             "CDN",
	"apigateway":       "APIGateway",
	"backgroundworker": "BackgroundWorker",
	"package":          "Package",
	"artifact":         "Artifact",
	"file":             "Artifact",
	"rectangle":        "Rectangle",
}

// CanonicalType resolves a type name or alias (any letter case) to the
// canonical component type. ok is false for unknown types.
func CanonicalType(name string) (canonical string, ok bool) {
	canonical, ok = componentTypes[strings.ToLower(strings.TrimSpace(name))]
	return canonical, ok
}

// ComponentTypeNames returns every accepted type name, aliases included,
// in canonical spelling and sorted, for error messages and docs.
func ComponentTypeNames() []string {
	aliases := map[string]string{"queue": "Queue", "edge": "Edge", "file": "File"}
	names := make([]string, 0, len(componentTypes))
	for key, canonical := range componentTypes {
		if alias, isAlias := aliases[key]; isAlias {
			names = append(names, alias)
			continue
		}
		names = append(names, canonical)
	}
	sort.Strings(names)
	return names
}

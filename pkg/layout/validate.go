package layout

import (
	"fmt"
	"strings"

	"github.com/saasuke-labs/nagare/pkg/diagram/components/core"
	"github.com/saasuke-labs/nagare/pkg/parser"
)

// Normalize checks that every declared node has a known component type and
// returns a copy of the AST with each type spelled canonically (aliases such
// as Queue become MessageQueue, and `server` becomes Server), so layout and
// drawing only ever see canonical names. The input is not modified.
func Normalize(root parser.Node) (parser.Node, error) {
	out := root
	out.Children = make([]parser.Node, len(root.Children))
	for i, child := range root.Children {
		normalized, err := normalizeNode(child)
		if err != nil {
			return parser.Node{}, err
		}
		out.Children[i] = normalized
	}
	return out, nil
}

func normalizeNode(node parser.Node) (parser.Node, error) {
	switch node.Type {
	case parser.NODE_ELEMENT, parser.NODE_CONTAINER, "":
		return parser.Node{}, atLine(node.Line, fmt.Errorf(
			"%q has no component type: declare it as %s:Type(...) or Type(...)", node.Text, node.Text))
	}

	canonical, ok := core.CanonicalType(string(node.Type))
	if !ok {
		return parser.Node{}, atLine(node.Line, fmt.Errorf(
			"unknown component type %q for %q (known types: %s)",
			node.Type, node.Text, strings.Join(core.ComponentTypeNames(), ", ")))
	}

	out := node
	out.Type = parser.NodeType(canonical)
	if len(node.Children) > 0 {
		out.Children = make([]parser.Node, len(node.Children))
		for i, child := range node.Children {
			normalized, err := normalizeNode(child)
			if err != nil {
				return parser.Node{}, err
			}
			out.Children[i] = normalized
		}
	}
	return out, nil
}

// checkConnectionRefs reports arrows whose endpoints name no component.
func checkConnectionRefs(connections []parser.Connection, nodeIndex map[string]core.Shape) error {
	for _, conn := range connections {
		for _, id := range []string{conn.FromID, conn.ToID} {
			if _, ok := nodeIndex[id]; !ok {
				return atLine(conn.Line, fmt.Errorf(
					"arrow %s --> %s refers to unknown component %q%s",
					conn.FromID, conn.ToID, id, suggestID(id, nodeIndex)))
			}
		}
	}
	return nil
}

// suggestID returns ` (did you mean "x"?)` when a declared id differs from
// the unknown one only by letter case.
func suggestID(id string, nodeIndex map[string]core.Shape) string {
	for known := range nodeIndex {
		if strings.EqualFold(known, id) {
			return fmt.Sprintf(" (did you mean %q?)", known)
		}
	}
	return ""
}

func atLine(line int, err error) error {
	if line <= 0 {
		return err
	}
	return &parser.LineError{Line: line, Err: err}
}

package diagram

import (
	"strings"
	"testing"
)

// Aliases and lower-case type names must draw the same component as the
// canonical name. Before types were normalized, Queue, Edge and File got
// layout geometry but drew nothing.
func TestTypeAliasesDraw(t *testing.T) {
	svg, err := CreateDiagram(`@layout(w: 900, h: 200)
q:Queue(x: 20, y: 20)
e:Edge(x: 240, y: 20)
f:File(x: 460, y: 20)
s:server(x: 680, y: 20)`)
	if err != nil {
		t.Fatalf("CreateDiagram: %v", err)
	}
	for _, class := range []string{"nagare-messagequeue", "nagare-cdn", "nagare-artifact", "nagare-server"} {
		if !strings.Contains(svg, class) {
			t.Errorf("SVG has no %s component", class)
		}
	}
}

func TestCreateDiagramReportsUnknownType(t *testing.T) {
	_, err := CreateDiagram("web:Server\ncache:Redis")
	if err == nil || !strings.Contains(err.Error(), `line 2: unknown component type "Redis"`) {
		t.Fatalf("got %v", err)
	}
}

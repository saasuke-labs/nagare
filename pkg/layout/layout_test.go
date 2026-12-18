package layout

import (
	"testing"

	"github.com/saasuke-labs/nagare/pkg/components"
	diagrambrowser "github.com/saasuke-labs/nagare/pkg/diagram/components/browser"
	"github.com/saasuke-labs/nagare/pkg/diagram/components/core"
	diagramserver "github.com/saasuke-labs/nagare/pkg/diagram/components/server"
	diagramvm "github.com/saasuke-labs/nagare/pkg/diagram/components/vm"
	"github.com/saasuke-labs/nagare/pkg/parser"
	"github.com/saasuke-labs/nagare/pkg/tokenizer"
)

type stubProps struct {
	last string
}

func (s *stubProps) Parse(input string) error {
	s.last = input
	return nil
}

func TestCalculateStoresAbsoluteShapesAndConnections(t *testing.T) {
	root := parser.Node{
		Globals: make(map[string]parser.State),
		Children: []parser.Node{
			{
				Type: "VM",
				Text: "vm1",
				States: map[string]parser.State{
					"vm1": {Name: "vm1", PropsDef: "x:100,y:50,w:640,h:420"},
				},
				Children: []parser.Node{
					{
						Type: "Server",
						Text: "srv1",
						States: map[string]parser.State{
							"srv1": {Name: "srv1", PropsDef: "x:30,y:40"},
						},
					},
				},
			},
		},
		Connections: []parser.Connection{
			{
				FromID: "srv1",
				FromAnchor: parser.AnchorDescriptor{
					Raw:        "e",
					Horizontal: 1,
				},
				ToID: "vm1",
				ToAnchor: parser.AnchorDescriptor{
					Raw:        "w",
					Horizontal: -1,
				},
			},
			{
				FromID: "srv1",
				FromAnchor: parser.AnchorDescriptor{
					Raw:        "wn",
					Horizontal: -1,
					Vertical:   -1,
				},
				ToID: "vm1",
				ToAnchor: parser.AnchorDescriptor{
					Raw:        "en",
					Horizontal: 1,
					Vertical:   -1,
				},
			},
		},
	}

	result, _ := Calculate(root, 1024, 768)

	if len(result.Children) != len(root.Children)+len(root.Connections) {
		expected := len(root.Children) + len(root.Connections)
		t.Fatalf("expected %d components, got %d", expected, len(result.Children))
	}

	arrowStart := len(result.Children) - len(root.Connections)
	if arrowStart < 0 {
		t.Fatalf("unexpected arrow start index %d", arrowStart)
	}

	for i := 0; i < arrowStart; i++ {
		if _, ok := result.Children[i].(*components.Arrow); ok {
			t.Fatalf("expected child %d to be a non-arrow component", i)
		}
	}
	for i := arrowStart; i < len(result.Children); i++ {
		if _, ok := result.Children[i].(*components.Arrow); !ok {
			t.Fatalf("expected child %d to be an arrow component", i)
		}
	}

	serverShape, ok := result.NodeIndex["srv1"]
	if !ok {
		t.Fatalf("expected srv1 shape in node index")
	}

	vmShape, ok := result.NodeIndex["vm1"]
	if !ok {
		t.Fatalf("expected vm1 shape in node index")
	}

	contentOffsetX := vmShape.Width * components.VMContentAreaXRatio
	contentOffsetY := vmShape.Height * components.VMContentAreaYRatio

	expectedServerX := vmShape.X + contentOffsetX + 30
	expectedServerY := vmShape.Y + contentOffsetY + 40

	if serverShape.X != expectedServerX {
		t.Fatalf("expected server X %f, got %f", expectedServerX, serverShape.X)
	}
	if serverShape.Y != expectedServerY {
		t.Fatalf("expected server Y %f, got %f", expectedServerY, serverShape.Y)
	}

	if len(result.Connections) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(result.Connections))
	}

	first := result.Connections[0]
	if first.Start.X != expectedServerX+serverShape.Width {
		t.Fatalf("expected first connection start X %f, got %f", expectedServerX+serverShape.Width, first.Start.X)
	}
	if first.Start.Y != expectedServerY+serverShape.Height/2 {
		t.Fatalf("expected first connection start Y %f, got %f", expectedServerY+serverShape.Height/2, first.Start.Y)
	}
	if first.End.X != vmShape.X {
		t.Fatalf("expected first connection end X %f, got %f", vmShape.X, first.End.X)
	}
	if first.End.Y != vmShape.Y+vmShape.Height/2 {
		t.Fatalf("expected first connection end Y %f, got %f", vmShape.Y+vmShape.Height/2, first.End.Y)
	}

	second := result.Connections[1]
	if second.Start.X != expectedServerX {
		t.Fatalf("expected second connection start X %f, got %f", expectedServerX, second.Start.X)
	}
	if second.Start.Y != expectedServerY+serverShape.Height*0.25 {
		t.Fatalf("expected second connection start Y %f, got %f", expectedServerY+serverShape.Height*0.25, second.Start.Y)
	}
	if second.End.X != vmShape.X+vmShape.Width {
		t.Fatalf("expected second connection end X %f, got %f", vmShape.X+vmShape.Width, second.End.X)
	}
	if second.End.Y != vmShape.Y+vmShape.Height*0.25 {
		t.Fatalf("expected second connection end Y %f, got %f", vmShape.Y+vmShape.Height*0.25, second.End.Y)
	}
}

func TestComputeAnchorPointRespectsAnchorOrder(t *testing.T) {
	shape := components.Shape{X: 10, Y: 20, Width: 200, Height: 160}

	sw := computeAnchorPoint(shape, normalizeAnchor(parser.AnchorDescriptor{Raw: "sw"}))
	if !floatsNearlyEqual(sw.X, shape.X+shape.Width*0.25) {
		t.Fatalf("expected sw anchor X to be %f, got %f", shape.X+shape.Width*0.25, sw.X)
	}
	if !floatsNearlyEqual(sw.Y, shape.Y+shape.Height) {
		t.Fatalf("expected sw anchor Y to be %f, got %f", shape.Y+shape.Height, sw.Y)
	}

	ws := computeAnchorPoint(shape, normalizeAnchor(parser.AnchorDescriptor{Raw: "ws"}))
	if !floatsNearlyEqual(ws.X, shape.X) {
		t.Fatalf("expected ws anchor X to be %f, got %f", shape.X, ws.X)
	}
	if !floatsNearlyEqual(ws.Y, shape.Y+shape.Height*0.75) {
		t.Fatalf("expected ws anchor Y to be %f, got %f", shape.Y+shape.Height*0.75, ws.Y)
	}
}

func TestComputeAnchorPointSupportsFractionalAnchors(t *testing.T) {
	shape := components.Shape{X: 10, Y: 20, Width: 200, Height: 100}

	topQuarter := parser.AnchorDescriptor{
		Raw:                   "n25",
		HorizontalFraction:    0.25,
		HasHorizontalFraction: true,
	}
	topPoint := computeAnchorPoint(shape, normalizeAnchor(topQuarter))
	if !floatsNearlyEqual(topPoint.X, shape.X+shape.Width*0.25) {
		t.Fatalf("expected fractional north anchor X to be %f, got %f", shape.X+shape.Width*0.25, topPoint.X)
	}
	if !floatsNearlyEqual(topPoint.Y, shape.Y) {
		t.Fatalf("expected fractional north anchor Y to be %f, got %f", shape.Y, topPoint.Y)
	}

	rightThird := parser.AnchorDescriptor{
		Raw:                 "e333333",
		VerticalFraction:    0.333333,
		HasVerticalFraction: true,
	}
	rightPoint := computeAnchorPoint(shape, normalizeAnchor(rightThird))
	if !floatsNearlyEqual(rightPoint.X, shape.X+shape.Width) {
		t.Fatalf("expected fractional east anchor X to be %f, got %f", shape.X+shape.Width, rightPoint.X)
	}
	if !floatsNearlyEqual(rightPoint.Y, shape.Y+shape.Height*0.333333) {
		t.Fatalf("expected fractional east anchor Y to be %f, got %f", shape.Y+shape.Height*0.333333, rightPoint.Y)
	}
}

func TestCalculateUsesLayoutGlobalOverrides(t *testing.T) {
	root := parser.Node{
		Globals: map[string]parser.State{
			"layout": {Name: "layout", PropsDef: "w:800,h:600"},
		},
	}

	result, _ := Calculate(root, 1024, 768)

	if result.Bounds.Width != 800 {
		t.Fatalf("expected bounds width 800, got %f", result.Bounds.Width)
	}
	if result.Bounds.Height != 600 {
		t.Fatalf("expected bounds height 600, got %f", result.Bounds.Height)
	}
}

func TestRouteArrowPointsRespectsAnchorPriority(t *testing.T) {
	start := core.Point{X: 10, Y: 10}
	end := core.Point{X: 110, Y: 80}
	fromAnchor := parser.AnchorDescriptor{Horizontal: 1}
	toAnchor := parser.AnchorDescriptor{Vertical: 1}

	points := routeArrowPoints(start, end, fromAnchor, toAnchor)

	expected := []core.Point{
		start,
		{X: start.X + arrowElbowPadding, Y: start.Y},
		{X: start.X + arrowElbowPadding, Y: end.Y},
		end,
	}

	if len(points) != len(expected) {
		t.Fatalf("expected %d points, got %d", len(expected), len(points))
	}

	for i := range points {
		if !floatsNearlyEqual(points[i].X, expected[i].X) || !floatsNearlyEqual(points[i].Y, expected[i].Y) {
			t.Fatalf("point %d mismatch: got %+v, expected %+v", i, points[i], expected[i])
		}
	}
}

func TestVMChildGeometryRespectsResolvedAlignment(t *testing.T) {
	code := `@layout(w:950,h:400)

browser:Browser@home
vps:VM@ubuntu {
    nginx:Server@nginx
    app:Server@app
}

@browser(x:50,y:175,w:200,h:150)
@vps(x:300,y:50,w:600,h:300)

@home(url: "https://www.nagare.com", bg: "#e6f3ff", fg: "#333", text: "Home Page")
@ubuntu(title: "home@ubuntu", bg: "#333", fg: "#ccc", text: "Ubuntu")
@nginx(x:50,y:&browser.c,w:200,h:50, title: "nginx", icon: "nginx", port: 80, bg: "#e6f3ff", fg: "#333")
@app(x:350,y:&browser.c,w:200,h:50, title: "App", icon: "golang", port: 8080, bg: "#f0f8ff", fg: "#333")`

	tokens := tokenizer.Tokenize(code)
	ast, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	layout, _ := Calculate(ast, 800, 400)

	var vm *diagramvm.Component
	for _, child := range layout.Children {
		if candidate, ok := child.(*diagramvm.Component); ok {
			vm = candidate
			break
		}
	}

	if vm == nil {
		t.Fatalf("expected VM component in layout children")
	}

	expectedRelativeY := map[string]float64{
		"nginx": 135,
		"app":   135,
	}

	for _, child := range vm.Children {
		server, ok := child.(*diagramserver.Adapter)
		if !ok {
			continue
		}

		expectedY, ok := expectedRelativeY[server.Text]
		if !ok {
			continue
		}

		if !floatsNearlyEqual(server.Comp.Box.Y, expectedY) {
			t.Fatalf("expected %s relative Y to be %.2f, got %.2f", server.Text, expectedY, server.Comp.Box.Y)
		}
	}
}

func TestApplyNamedStatePropertiesWithGeometry(t *testing.T) {
	shape := &components.Shape{Width: 50, Height: 40, X: 0, Y: 0}
	props := &stubProps{}
	node := parser.Node{
		State: "custom",
		States: map[string]parser.State{
			"custom": {Name: "custom", PropsDef: "x:12,y:24,w:300,h:150"},
		},
	}

	stateName := applyNamedStateProperties(node, shape, props, true)

	if stateName != "custom" {
		t.Fatalf("expected state name 'custom', got %q", stateName)
	}
	if !floatsNearlyEqual(shape.X, 12) || !floatsNearlyEqual(shape.Y, 24) {
		t.Fatalf("expected geometry translation to 12,24 got %f,%f", shape.X, shape.Y)
	}
	if !floatsNearlyEqual(shape.Width, 300) || !floatsNearlyEqual(shape.Height, 150) {
		t.Fatalf("expected geometry size 300x150 got %fx%f", shape.Width, shape.Height)
	}
	if props.last == "" {
		t.Fatalf("expected props parser to be invoked")
	}
}

func TestCalculateAppliesInlineNodeProps(t *testing.T) {
	code := `browser:Browser(title: "Home",x:120,y:90,w:300,h:200)`

	tokens := tokenizer.Tokenize(code)
	ast, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	layout, _ := Calculate(ast, 800, 400)
	shape, ok := layout.NodeIndex["browser"]
	if !ok {
		t.Fatalf("expected browser in node index")
	}

	if !floatsNearlyEqual(shape.X, 120) || !floatsNearlyEqual(shape.Y, 90) {
		t.Fatalf("expected inline position 120,90 got %.2f,%.2f", shape.X, shape.Y)
	}
	if !floatsNearlyEqual(shape.Width, 300) || !floatsNearlyEqual(shape.Height, 200) {
		t.Fatalf("expected inline size 300x200 got %.2fx%.2f", shape.Width, shape.Height)
	}
}

// TestResolveActionConnectionsBrowserRequest verifies that a Browser's
// "request" global state generates a solid-line Arrow connection.
func TestResolveActionConnectionsBrowserRequest(t *testing.T) {
	root := parser.Node{
		Children: []parser.Node{
			{Type: "Browser", Text: "b"},
			{Type: "Server", Text: "s"},
		},
		GlobalStates: []parser.State{
			{Name: "b.request", PropsDef: "target:@s,dir:lr"},
		},
	}

	nodeIndex := map[string]components.Shape{
		"b": {X: 0, Y: 0, Width: 320, Height: 210},
		"s": {X: 400, Y: 0, Width: 200, Height: 140},
	}

	connectorIndex := map[string]core.ActionConnector{
		"b": diagrambrowser.New("b"),
	}

	arrows, err := resolveActionConnections(root, nodeIndex, connectorIndex)
	if err != nil {
		t.Fatalf("resolveActionConnections: %v", err)
	}

	if len(arrows) != 1 {
		t.Fatalf("expected 1 action arrow, got %d", len(arrows))
	}
	arrow := arrows[0]
	if arrow.FromID != "b" {
		t.Fatalf("expected FromID 'b', got %q", arrow.FromID)
	}
	if arrow.ToID != "s" {
		t.Fatalf("expected ToID 's', got %q", arrow.ToID)
	}
	if arrow.Style != "" {
		t.Fatalf("request action should produce a solid (empty style) arrow, got %q", arrow.Style)
	}
	if !arrow.MarkerEnd {
		t.Fatalf("expected arrow to have an end marker")
	}
}

// TestResolveActionConnectionsBrowserResponse verifies that a Browser's
// "response" global state generates a dashed-line Arrow connection.
func TestResolveActionConnectionsBrowserResponse(t *testing.T) {
	root := parser.Node{
		Children: []parser.Node{
			{Type: "Browser", Text: "b"},
			{Type: "Server", Text: "s"},
		},
		GlobalStates: []parser.State{
			{Name: "b.response", PropsDef: "target:@s,dir:lr"},
		},
	}

	nodeIndex := map[string]components.Shape{
		"b": {X: 0, Y: 0, Width: 320, Height: 210},
		"s": {X: 400, Y: 0, Width: 200, Height: 140},
	}

	connectorIndex := map[string]core.ActionConnector{
		"b": diagrambrowser.New("b"),
	}

	arrows, err := resolveActionConnections(root, nodeIndex, connectorIndex)
	if err != nil {
		t.Fatalf("resolveActionConnections: %v", err)
	}

	if len(arrows) != 1 {
		t.Fatalf("expected 1 action arrow, got %d", len(arrows))
	}
	if arrows[0].Style != "dashed" {
		t.Fatalf("response action should produce a dashed arrow, got %q", arrows[0].Style)
	}
}

// TestResolveActionConnectionsAnyComponent verifies that request/response
// work on components without their own connector, including nested ones that
// are not in connectorIndex, and that other actions draw nothing.
func TestResolveActionConnectionsAnyComponent(t *testing.T) {
	root := parser.Node{
		Children: []parser.Node{
			{Type: "Server", Text: "srv"},
			{Type: "Database", Text: "db"},
		},
		GlobalStates: []parser.State{
			{Name: "srv.request", PropsDef: "target:@db"},
			{Name: "db.response", PropsDef: "target:@srv"},
			{Name: "db.read", PropsDef: "begin:0s,dur:1s"},
		},
	}

	nodeIndex := map[string]components.Shape{
		"srv": {X: 0, Y: 0, Width: 200, Height: 140},
		"db":  {X: 300, Y: 300, Width: 120, Height: 400},
	}

	arrows, err := resolveActionConnections(root, nodeIndex, map[string]core.ActionConnector{})
	if err != nil {
		t.Fatalf("resolveActionConnections: %v", err)
	}

	if len(arrows) != 2 {
		t.Fatalf("expected 2 action arrows, got %d", len(arrows))
	}
	// db sits mostly below srv, so the ports are inferred vertically.
	if arrows[0].FromAnchor != "s" || arrows[0].ToAnchor != "n" {
		t.Fatalf("expected inferred s -> n, got %s -> %s", arrows[0].FromAnchor, arrows[0].ToAnchor)
	}
	if arrows[0].Style != "" || arrows[1].Style != "dashed" {
		t.Fatalf("expected solid request and dashed response, got %q and %q", arrows[0].Style, arrows[1].Style)
	}
}

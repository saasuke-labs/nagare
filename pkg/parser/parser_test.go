package parser

import (
	"reflect"
	"strings"
	"testing"

	"github.com/saasuke-labs/nagare/pkg/tokenizer"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name          string
		tokens        []tokenizer.Token
		expected      Node
		expectedError string
	}{
		{
			name: "single identifier",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "Server"},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Children: []Node{
					{Type: NODE_ELEMENT, Text: "Server", Depth: 0},
				},
			},
		},
		{
			name: "container with children",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "VM"},
				{Type: tokenizer.LEFT_BRACE},
				{Type: tokenizer.IDENTIFIER, Value: "nginx"},
				{Type: tokenizer.IDENTIFIER, Value: "app"},
				{Type: tokenizer.RIGHT_BRACE},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Children: []Node{
					{
						Type:  NODE_CONTAINER,
						Text:  "VM",
						Depth: 0,
						Children: []Node{
							{Type: NODE_ELEMENT, Text: "nginx", Depth: 1},
							{Type: NODE_ELEMENT, Text: "app", Depth: 1},
						},
					},
				},
			},
		},
		{
			name: "too deep nesting",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "VM"},
				{Type: tokenizer.LEFT_BRACE},
				{Type: tokenizer.IDENTIFIER, Value: "Server"},
				{Type: tokenizer.LEFT_BRACE},
				{Type: tokenizer.IDENTIFIER, Value: "App"},
				{Type: tokenizer.RIGHT_BRACE},
				{Type: tokenizer.RIGHT_BRACE},
			},
			expectedError: "nesting depth exceeded maximum of 1",
		},
		{
			name:     "empty tokens",
			tokens:   []tokenizer.Token{},
			expected: Node{Type: NODE_ELEMENT, Depth: 0},
		},
		{
			name: "connection single-letter anchors",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "foo"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "w"},
				{Type: tokenizer.ARROW, Value: "-->"},
				{Type: tokenizer.IDENTIFIER, Value: "bar"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "e"},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Connections: []Connection{
					{
						FromID: "foo",
						FromAnchor: AnchorDescriptor{
							Raw:        "w",
							Horizontal: -1,
							Vertical:   0,
							Directions: []rune{'w'},
						},
						ToID: "bar",
						ToAnchor: AnchorDescriptor{
							Raw:        "e",
							Horizontal: 1,
							Vertical:   0,
							Directions: []rune{'e'},
						},
					},
				},
			},
		},
		{
			name: "connection compound anchors",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "source"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "wn"},
				{Type: tokenizer.ARROW, Value: "-->"},
				{Type: tokenizer.IDENTIFIER, Value: "sink"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "se"},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Connections: []Connection{
					{
						FromID: "source",
						FromAnchor: AnchorDescriptor{
							Raw:        "wn",
							Horizontal: -1,
							Vertical:   -1,
							Directions: []rune{'w', 'n'},
						},
						ToID: "sink",
						ToAnchor: AnchorDescriptor{
							Raw:        "se",
							Horizontal: 1,
							Vertical:   1,
							Directions: []rune{'s', 'e'},
						},
					},
				},
			},
		},
		{
			name: "connection numeric anchors",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "foo"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "n25"},
				{Type: tokenizer.ARROW, Value: "-->"},
				{Type: tokenizer.IDENTIFIER, Value: "bar"},
				{Type: tokenizer.DOT},
				{Type: tokenizer.IDENTIFIER, Value: "s5"},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Connections: []Connection{
					{
						FromID: "foo",
						FromAnchor: AnchorDescriptor{
							Raw:                   "n25",
							Vertical:              -1,
							Directions:            []rune{'n'},
							HorizontalFraction:    0.25,
							HasHorizontalFraction: true,
						},
						ToID: "bar",
						ToAnchor: AnchorDescriptor{
							Raw:                   "s5",
							Vertical:              1,
							Directions:            []rune{'s'},
							HorizontalFraction:    0.5,
							HasHorizontalFraction: true,
						},
					},
				},
			},
		},

		{
			name: "type declaration with inline props",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "browser"},
				{Type: tokenizer.COLON},
				{Type: tokenizer.IDENTIFIER, Value: "Browser"},
				{Type: tokenizer.LEFT_PAREN},
				{Type: tokenizer.IDENTIFIER, Value: "title"},
				{Type: tokenizer.COLON},
				{Type: tokenizer.IDENTIFIER, Value: "home"},
				{Type: tokenizer.RIGHT_PAREN},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Children: []Node{
					{
						Type:     NodeType("Browser"),
						Text:     "browser",
						PropsDef: "title:home",
						Depth:    0,
					},
				},
			},
		},
		{
			name: "anonymous inline type props",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "DB"},
				{Type: tokenizer.LEFT_PAREN},
				{Type: tokenizer.IDENTIFIER, Value: "x"},
				{Type: tokenizer.COLON},
				{Type: tokenizer.IDENTIFIER, Value: "10"},
				{Type: tokenizer.RIGHT_PAREN},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Children: []Node{
					{
						Type:     NodeType("DB"),
						Text:     "db-3eaf1a",
						PropsDef: "x:10",
						Depth:    0,
					},
				},
			},
		},
		{
			name: "type declaration remains",
			tokens: []tokenizer.Token{
				{Type: tokenizer.IDENTIFIER, Value: "App"},
				{Type: tokenizer.COLON},
				{Type: tokenizer.IDENTIFIER, Value: "Service"},
			},
			expected: Node{
				Type:  NODE_ELEMENT,
				Depth: 0,
				Children: []Node{
					{
						Type:  NodeType("Service"),
						Text:  "App",
						Depth: 0,
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.tokens)
			if tt.expectedError != "" {
				if err == nil {
					t.Errorf("Parse() expected error %v, got nil", tt.expectedError)
					return
				}
				if err.Error() != tt.expectedError {
					t.Errorf("Parse() error = %v, want %v", err, tt.expectedError)
				}
				return
			}
			if err != nil {
				t.Errorf("Parse() unexpected error = %v", err)
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Parse() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestParseSupportsDottedActionStates(t *testing.T) {
	code := `@layout(w:1000,h:800)

db:Database

@db(x:50,y:100,w:100,h:100)
@db.read(begin:1s,dur:2s)
@db.write(begin:4s,dur:2s)
@db.read(begin:7s,dur:2s)`

	tokens := tokenizer.Tokenize(code)
	got, err := Parse(tokens)
	if err != nil {
		t.Fatalf("Parse() unexpected error = %v", err)
	}

	if got.Globals == nil {
		t.Fatal("expected Globals to be populated")
	}

	if _, ok := got.Globals["db.read"]; !ok {
		t.Fatal("expected dotted state key db.read in Globals")
	}

	if _, ok := got.Globals["db.write"]; !ok {
		t.Fatal("expected dotted state key db.write in Globals")
	}

	if len(got.GlobalStates) != 5 {
		t.Fatalf("expected 5 global state entries, got %d", len(got.GlobalStates))
	}

	readCount := 0
	for _, s := range got.GlobalStates {
		if s.Name == "db.read" {
			readCount++
		}
	}

	if readCount != 2 {
		t.Fatalf("expected 2 db.read action entries, got %d", readCount)
	}
}

func TestActionAfterUnpropsedDeclaration(t *testing.T) {
	// An action on the line after a declaration without props must stay a
	// top-level action, not become an inline state of the node.
	node, err := Parse(tokenizer.Tokenize("db:Database\n@db.read(begin: 1s)\nweb:Server@busy\n@busy(bg: red)"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 nodes, got %d: %+v", len(node.Children), node.Children)
	}
	if node.Children[0].State != "" {
		t.Fatalf("db took %q as inline state", node.Children[0].State)
	}
	if node.Children[1].State != "busy" {
		t.Fatalf("web state = %q, want busy", node.Children[1].State)
	}
	if len(node.GlobalStates) != 2 || node.GlobalStates[0].Name != "db.read" || node.GlobalStates[0].Line != 2 {
		t.Fatalf("unexpected global states: %+v", node.GlobalStates)
	}
}

func TestParseErrorsNameTheLine(t *testing.T) {
	_, err := Parse(tokenizer.Tokenize("@layout(w: 400)\n\nweb:Server(x: 20, y: 20\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3: unclosed parenthesis") {
		t.Fatalf("got %v, want an error on line 3", err)
	}
	_, err = Parse(tokenizer.Tokenize("web:Server\nvm:VM {\n  a:Server\n"))
	if err == nil || !strings.HasPrefix(err.Error(), "line 3:") {
		t.Fatalf("got %v, want an error on line 3", err)
	}
}

func TestInlineStateWithProps(t *testing.T) {
	node, err := Parse(tokenizer.Tokenize("b:Rectangle@fn(x: 100, y: 150)\n@fn(h: 30, w: 300)\nc:Rectangle@fn\n@c(x: 400)"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 nodes, got %d: %+v", len(node.Children), node.Children)
	}
	b := node.Children[0]
	if b.State != "fn" || b.PropsDef != "x:100,y:150" {
		t.Fatalf("b: state %q props %q, want fn and x:100,y:150", b.State, b.PropsDef)
	}
	if fn, ok := node.Globals["fn"]; !ok || fn.PropsDef != "h:30,w:300" {
		t.Fatalf("@fn definition = %+v", node.Globals["fn"])
	}
	if node.Children[1].State != "fn" {
		t.Fatalf("c state = %q", node.Children[1].State)
	}
}

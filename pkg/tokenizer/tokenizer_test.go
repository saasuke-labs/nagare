package tokenizer

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "single word",
			input: "Server",
			expected: []Token{
				{Type: IDENTIFIER, Value: "Server"},
			},
		},
		{
			name:     "empty input",
			input:    "",
			expected: []Token{},
		},
		{
			name:  "multiple lines",
			input: "Server1\nServer2\nServer3",
			expected: []Token{
				{Type: IDENTIFIER, Value: "Server1"},
				{Type: IDENTIFIER, Value: "Server2"},
				{Type: IDENTIFIER, Value: "Server3"},
			},
		},
		{
			name:  "with empty lines",
			input: "Server1\n\nServer2",
			expected: []Token{
				{Type: IDENTIFIER, Value: "Server1"},
				{Type: IDENTIFIER, Value: "Server2"},
			},
		},
		{
			name:  "nested structure",
			input: "Browser\nVM {\n    nginx\n    app\n}",
			expected: []Token{
				{Type: IDENTIFIER, Value: "Browser"},
				{Type: IDENTIFIER, Value: "VM"},
				{Type: LEFT_BRACE},
				{Type: IDENTIFIER, Value: "nginx"},
				{Type: IDENTIFIER, Value: "app"},
				{Type: RIGHT_BRACE},
			},
		},
		{
			name:  "inline type props",
			input: "browser:Browser(title: home)",
			expected: []Token{
				{Type: IDENTIFIER, Value: "browser"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "Browser"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "title"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "home"},
				{Type: RIGHT_PAREN},
			},
		},
		{
			name:  "anonymous typed node with props",
			input: "DB(x: 10)",
			expected: []Token{
				{Type: IDENTIFIER, Value: "DB"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "x"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "10"},
				{Type: RIGHT_PAREN},
			},
		},
		{
			name:  "connection arrow",
			input: "foo.w --> bar.e",
			expected: []Token{
				{Type: IDENTIFIER, Value: "foo"},
				{Type: DOT},
				{Type: IDENTIFIER, Value: "w"},
				{Type: ARROW, Value: "-->"},
				{Type: IDENTIFIER, Value: "bar"},
				{Type: DOT},
				{Type: IDENTIFIER, Value: "e"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withoutLines(Tokenize(tt.input))
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// withoutLines drops line numbers so table tests can compare types and values only.
func withoutLines(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for i, tok := range tokens {
		tok.Line = 0
		out[i] = tok
	}
	return out
}

func TestTokenizeComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "hash line comment",
			input: "# the web tier\nweb:Server",
			expected: []Token{
				{Type: IDENTIFIER, Value: "web"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "Server"},
			},
		},
		{
			name:  "indented hash and slash comments",
			input: "vm:VM {\n    # child\n    // another\n    app:Server\n}",
			expected: []Token{
				{Type: IDENTIFIER, Value: "vm"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "VM"},
				{Type: LEFT_BRACE},
				{Type: IDENTIFIER, Value: "app"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "Server"},
				{Type: RIGHT_BRACE},
			},
		},
		{
			name:  "trailing slash comment",
			input: "a.e --> b.w // main path",
			expected: []Token{
				{Type: IDENTIFIER, Value: "a"},
				{Type: DOT},
				{Type: IDENTIFIER, Value: "e"},
				{Type: ARROW, Value: "-->"},
				{Type: IDENTIFIER, Value: "b"},
				{Type: DOT},
				{Type: IDENTIFIER, Value: "w"},
			},
		},
		{
			name:  "trailing hash comment",
			input: "DB(x: 10)  # anonymous id",
			expected: []Token{
				{Type: IDENTIFIER, Value: "DB"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "x"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "10"},
				{Type: RIGHT_PAREN},
			},
		},
		{
			name:  "colour value is not a comment",
			input: "x(bg: #fff)",
			expected: []Token{
				{Type: IDENTIFIER, Value: "x"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "bg"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "#fff"},
				{Type: RIGHT_PAREN},
			},
		},
		{
			name:  "unquoted url is not a comment",
			input: "b(url: https://x.io)",
			expected: []Token{
				{Type: IDENTIFIER, Value: "b"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "url"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "https"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: "//x"},
				{Type: DOT},
				{Type: IDENTIFIER, Value: "io"},
				{Type: RIGHT_PAREN},
			},
		},
		{
			name:  "comment markers inside strings are kept",
			input: `t(title: "# not // a comment")`,
			expected: []Token{
				{Type: IDENTIFIER, Value: "t"},
				{Type: LEFT_PAREN},
				{Type: IDENTIFIER, Value: "title"},
				{Type: COLON},
				{Type: IDENTIFIER, Value: `"`},
				{Type: IDENTIFIER, Value: "# not // a comment"},
				{Type: IDENTIFIER, Value: `"`},
				{Type: RIGHT_PAREN},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withoutLines(Tokenize(tt.input))
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestTokenizeLines(t *testing.T) {
	input := "# header\n\na:Server\n  b:Database // db\na.e --> b.w\nt(title: \"two\nlines\")\nend"
	tokens := Tokenize(input)
	want := map[string]int{"a": 3, "Server": 3, "b": 4, "Database": 4, "-->": 5, "t": 6, "two\nlines": 6, "end": 8}
	for _, tok := range tokens {
		v := tok.Value
		if line, ok := want[v]; ok {
			if tok.Line != line {
				t.Errorf("token %q on line %d, want %d", v, tok.Line, line)
			}
			delete(want, v)
		}
	}
	if len(want) > 0 {
		t.Errorf("tokens not seen: %v", want)
	}
}

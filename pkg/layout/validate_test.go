package layout

import (
	"strings"
	"testing"

	"github.com/saasuke-labs/nagare/pkg/parser"
	"github.com/saasuke-labs/nagare/pkg/tokenizer"
)

func calculateSource(t *testing.T, src string) (Layout, error) {
	t.Helper()
	ast, err := parser.Parse(tokenizer.Tokenize(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Calculate(ast, 800, 400)
}

func TestCalculateRejectsMistakes(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "unknown type",
			src:  "web:Server(x: 10, y: 10)\n\ncache:Redis(x: 300, y: 10)",
			want: `line 3: unknown component type "Redis" for "cache"`,
		},
		{
			name: "unknown type nested in a VM",
			src:  "vm:VM(x: 10, y: 10) {\n  app:Servr(x: 10, y: 10)\n}",
			want: `line 2: unknown component type "Servr"`,
		},
		{
			name: "bare word",
			src:  "web:Server\nthis is prose",
			want: `line 2: "this" has no component type`,
		},
		{
			name: "arrow to an undeclared id",
			src:  "web:Server\ndb:Database\n\nweb.e --> dbb.w",
			want: `line 4: arrow web --> dbb refers to unknown component "dbb"`,
		},
		{
			name: "arrow id with the wrong case",
			src:  "web:Server\ndb:Database\nWeb.e --> db.w",
			want: `(did you mean "web"?)`,
		},
		{
			name: "action on an undeclared id",
			src:  "web:Server\n@api.request(target: @web)",
			want: `line 2: @api.request refers to unknown component "api"`,
		},
		{
			name: "action targeting an undeclared id",
			src:  "web:Server\n@web.request(target: @db)",
			want: `line 2: @web.request targets unknown component "db"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calculateSource(t, tt.src)
			if err == nil {
				t.Fatalf("expected an error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.want)
			}
		})
	}
}

func TestNormalizeResolvesAliasesAndCase(t *testing.T) {
	ast, err := parser.Parse(tokenizer.Tokenize(
		"q:Queue\ne:edge\nf:File\nvm:vm {\n  s:server\n}\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	normalized, err := Normalize(ast)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}

	got := []string{}
	for _, child := range normalized.Children {
		got = append(got, string(child.Type))
		for _, nested := range child.Children {
			got = append(got, string(nested.Type))
		}
	}
	want := "MessageQueue CDN Artifact VM Server"
	if strings.Join(got, " ") != want {
		t.Fatalf("types = %v, want %s", got, want)
	}
	if ast.Children[0].Type != "Queue" {
		t.Fatalf("Normalize modified its input: %q", ast.Children[0].Type)
	}
}

func TestCalculateAcceptsComments(t *testing.T) {
	src := `# Web tier
@layout(w: 600, h: 300)
web:Server(x: 20, y: 20) // the API
// storage
db:Database(x: 300, y: 20, bg: #fff)
web.e --> db.w`
	l, err := calculateSource(t, src)
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if len(l.Connections) != 1 {
		t.Fatalf("expected 1 arrow, got %d", len(l.Connections))
	}
	if _, ok := l.NodeIndex["db"]; !ok {
		t.Fatalf("db missing from layout")
	}
}

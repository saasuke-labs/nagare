package parser

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/saasuke-labs/nagare/pkg/tokenizer"
)

// NodeType represents the type of AST node
type NodeType string

const (
	NODE_ELEMENT   NodeType = "Element"   // Default type for leaf nodes
	NODE_CONTAINER NodeType = "Container" // Default type for nodes with children
)

// State represents a named set of props for a node
type State struct {
	Name     string
	PropsDef string // Raw props definition string to be parsed by components
	Line     int    // 1-based source line of the @ (0 when unknown)
}

// Node represents a node in the AST
type Node struct {
	Type         NodeType // Can be a predefined type or a custom type string
	Text         string   // The name/label of the node
	Children     []Node
	Depth        int    // Track nesting level
	State        string // Current state name if specified with @
	PropsDef     string // Inline props definition from node declarations like Type(x:1)
	States       map[string]State
	Globals      map[string]State
	GlobalStates []State
	Connections  []Connection
	Line         int // 1-based source line of the declaration (0 when unknown)
}

// AnchorDescriptor captures anchor metadata for connection endpoints.
type AnchorDescriptor struct {
	Raw        string
	Horizontal float64
	Vertical   float64
	Directions []rune
	// Fractions represent normalized positions along the opposing axis of the
	// anchor's primary direction (e.g. HorizontalFraction is used for north/south
	// anchors to determine the X offset along the top/bottom edge).
	HorizontalFraction    float64
	VerticalFraction      float64
	HasHorizontalFraction bool
	HasVerticalFraction   bool
}

// Connection represents a link between two nodes in the AST.
type Connection struct {
	FromID     string
	FromAnchor AnchorDescriptor
	ToID       string
	ToAnchor   AnchorDescriptor
	Style      string
	Line       int // 1-based source line of the arrow (0 when unknown)
}

func (n Node) String() string {
	tabs := strings.Repeat("  ", n.Depth)
	childrenStr := ""

	for _, child := range n.Children {
		childrenStr += "<" + child.String() + ">"
	}

	if childrenStr != "" {
		return fmt.Sprintf("%s%s(%d) {\n%s%s}\n", tabs, n.Text, len(n.Children), childrenStr, tabs)
	}

	return fmt.Sprintf("%s%s\n", tabs, n.Text)
}

// Parse converts tokens into an AST. Errors name the source line when the
// tokens carry line numbers, e.g. "line 4: expected type after colon".
func Parse(tokens []tokenizer.Token) (Node, error) {
	parser := &Parser{
		tokens:  tokens,
		current: 0,
	}
	node, err := parser.parse(0)
	if err != nil {
		var le *LineError
		if errors.As(err, &le) {
			return Node{}, err
		}
		if line := parser.currentLine(); line > 0 {
			return Node{}, &LineError{Line: line, Err: err}
		}
		return Node{}, err
	}
	return node, nil
}

// LineError is an error tied to a line of the diagram source.
type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e *LineError) Unwrap() error { return e.Err }

// currentLine returns the line of the token being parsed, or of the last
// token when the input ended early.
func (p *Parser) currentLine() int {
	if len(p.tokens) == 0 {
		return 0
	}
	i := p.current
	if i >= len(p.tokens) {
		i = len(p.tokens) - 1
	}
	return p.tokens[i].Line
}

type Parser struct {
	tokens  []tokenizer.Token
	current int
}

// findNodesWithState returns all nodes in the tree that use the given state
func (p *Parser) findNodesWithState(root *Node, stateName string) []*Node {
	var nodes []*Node
	if root.State == stateName {
		nodes = append(nodes, root)
	}
	for i := range root.Children {
		nodes = append(nodes, p.findNodesWithState(&root.Children[i], stateName)...)
	}
	return nodes
}

// findNodesWithName returns all nodes in the tree that have the given identifier
func (p *Parser) findNodesWithName(root *Node, name string) []*Node {
	var nodes []*Node
	if root.Text == name {
		nodes = append(nodes, root)
	}
	for i := range root.Children {
		nodes = append(nodes, p.findNodesWithName(&root.Children[i], name)...)
	}
	return nodes
}

func (p *Parser) parseState() (*State, error) {
	if p.current >= len(p.tokens) || p.tokens[p.current].Type != tokenizer.AT {
		return nil, errors.New("expected @ for state definition")
	}
	line := p.tokens[p.current].Line
	p.current++ // Move past @

	if p.current >= len(p.tokens) || p.tokens[p.current].Type != tokenizer.IDENTIFIER {
		return nil, errors.New("expected state name after @")
	}

	var nameBuilder strings.Builder
	nameBuilder.WriteString(p.tokens[p.current].Value)
	p.current++ // Move past first state name segment

	// Support dotted state names for actions, e.g. @db.read(...)
	for p.current+1 < len(p.tokens) &&
		p.tokens[p.current].Type == tokenizer.DOT &&
		p.tokens[p.current+1].Type == tokenizer.IDENTIFIER {
		nameBuilder.WriteString(".")
		nameBuilder.WriteString(p.tokens[p.current+1].Value)
		p.current += 2
	}

	name := nameBuilder.String()

	propsDef, err := p.parsePropsDefinition()
	if err != nil {
		return nil, err
	}

	return &State{
		Name:     name,
		PropsDef: propsDef,
		Line:     line,
	}, nil
}

func (p *Parser) parsePropsDefinition() (string, error) {
	if p.current >= len(p.tokens) || p.tokens[p.current].Type != tokenizer.LEFT_PAREN {
		return "", errors.New("expected ( for props definition")
	}
	openLine := p.tokens[p.current].Line
	p.current++

	var propsDef strings.Builder
	parenCount := 1
	inQuotes := false

	for p.current < len(p.tokens) && parenCount > 0 {
		token := p.tokens[p.current]

		switch {
		case token.Type == tokenizer.IDENTIFIER && (token.Value == "\"" || token.Value == "'"):
			inQuotes = !inQuotes
			propsDef.WriteString("\"")
		case token.Type == tokenizer.COMMA && !inQuotes:
			propsDef.WriteString(",")
		case token.Type == tokenizer.COLON && !inQuotes:
			propsDef.WriteString(":")
		case token.Type == tokenizer.LEFT_PAREN:
			parenCount++
			if parenCount > 1 {
				propsDef.WriteString("(")
			}
		case token.Type == tokenizer.RIGHT_PAREN:
			parenCount--
			if parenCount > 0 {
				propsDef.WriteString(")")
			}
		default:
			propsDef.WriteString(token.Value)
			if !inQuotes && token.Type != tokenizer.COLON && token.Type != tokenizer.COMMA {
				nextToken := p.peekNext()
				if nextToken != nil && nextToken.Type != tokenizer.COLON && nextToken.Type != tokenizer.COMMA && nextToken.Type != tokenizer.RIGHT_PAREN {
					propsDef.WriteString(" ")
				}
			}
		}
		p.current++
	}

	if parenCount > 0 {
		err := errors.New("unclosed parenthesis in props definition")
		if openLine > 0 {
			return "", &LineError{Line: openLine, Err: err}
		}
		return "", err
	}

	return propsDef.String(), nil
}

func generateAnonymousNodeID(nodeType string, position int) string {
	hash := sha1.Sum([]byte(fmt.Sprintf("%s-%d", nodeType, position)))
	return fmt.Sprintf("%s-%x", strings.ToLower(nodeType), hash[:3])
}

func (p *Parser) peekNext() *tokenizer.Token {
	if p.current+1 < len(p.tokens) {
		return &p.tokens[p.current+1]
	}
	return nil
}

func (p *Parser) parse(depth int) (Node, error) {
	if depth > 1 {
		return Node{}, errors.New("nesting depth exceeded maximum of 1")
	}

	root := Node{
		Type:    NODE_ELEMENT,
		Depth:   depth,
		Globals: make(map[string]State),
	}

	for p.current < len(p.tokens) {
		token := p.tokens[p.current]

		switch token.Type {
		case tokenizer.AT:
			if depth > 0 {
				return Node{}, errors.New("state definitions must be at root level")
			}
			state, err := p.parseState()
			if err != nil {
				return Node{}, err
			}

			// Store the state definition for lookup during layout/render phases
			root.Globals[state.Name] = *state
			root.GlobalStates = append(root.GlobalStates, *state)

			// Associate the state with nodes that explicitly reference it by state name
			nodesByState := p.findNodesWithState(&root, state.Name)
			for _, node := range nodesByState {
				if node.States == nil {
					node.States = make(map[string]State)
				}
				node.States[state.Name] = *state
			}

			// Also associate the state with nodes that match the identifier/name
			nodesByName := p.findNodesWithName(&root, state.Name)
			for _, node := range nodesByName {
				if node.States == nil {
					node.States = make(map[string]State)
				}
				node.States[state.Name] = *state
			}

		case tokenizer.RIGHT_BRACE:
			if depth == 0 {
				return Node{}, errors.New("unexpected closing brace at root level")
			}
			return root, nil
		case tokenizer.IDENTIFIER:
			if connection, ok, err := p.tryParseConnection(); err != nil {
				return Node{}, err
			} else if ok {
				root.Connections = append(root.Connections, *connection)
				continue
			}

			start := p.current
			// Look ahead for type declaration
			nodeName := strings.TrimSpace(token.Value)
			nodeType := NODE_ELEMENT // Default type
			propsDef := ""
			p.current++ // Move past identifier

			// Check if next token is a colon (type declaration)
			if p.current < len(p.tokens) && p.tokens[p.current].Type == tokenizer.COLON {
				p.current++ // Move past colon
				if p.current >= len(p.tokens) {
					return Node{}, errors.New("unexpected end of input after colon")
				}
				if p.tokens[p.current].Type != tokenizer.IDENTIFIER {
					return Node{}, errors.New("expected type after colon")
				}
				// Use the declared type
				nodeType = NodeType(p.tokens[p.current].Value)
				p.current++ // Move past type
			} else if p.current < len(p.tokens) && p.tokens[p.current].Type == tokenizer.LEFT_PAREN {
				nodeType = NodeType(nodeName)
				nodeName = generateAnonymousNodeID(nodeName, start)
			}

			// Check for state declaration with @
			var stateName string
			if p.current < len(p.tokens) && p.tokens[p.current].Type == tokenizer.AT {
				// Disambiguate an inline state reference (node:Type@state,
				// optionally followed by props: node:Type@state(x: 1)) from
				// top-level statements: state definitions (@state(...)) and
				// actions (@id.action(...)). An action is never inline. A
				// statement on a later line is never inline. "@name(" on the
				// declaration's own line is an inline state with props.
				at := p.tokens[p.current]
				prev := p.tokens[p.current-1]
				followedBy := func(t tokenizer.TokenType) bool {
					return p.current+2 < len(p.tokens) &&
						p.tokens[p.current+1].Type == tokenizer.IDENTIFIER &&
						p.tokens[p.current+2].Type == t
				}
				sameLine := at.Line > 0 && at.Line == prev.Line
				onNextLine := at.Line > prev.Line
				isAction := followedBy(tokenizer.DOT)
				// Without line numbers (hand-built tokens) "@name(" stays a
				// state definition, as before.
				isDefinition := followedBy(tokenizer.LEFT_PAREN) && !sameLine
				if !isAction && !isDefinition && !onNextLine {
					p.current++ // Move past @
					if p.current >= len(p.tokens) {
						return Node{}, errors.New("unexpected end of input after @")
					}
					if p.tokens[p.current].Type != tokenizer.IDENTIFIER {
						return Node{}, errors.New("expected state name after @")
					}
					stateName = p.tokens[p.current].Value
					p.current++ // Move past state name
				}
			}

			if p.current < len(p.tokens) && p.tokens[p.current].Type == tokenizer.LEFT_PAREN {
				parsedProps, err := p.parsePropsDefinition()
				if err != nil {
					return Node{}, err
				}
				propsDef = parsedProps
			}

			// Check if it's a container (has braces)
			isContainer := p.current < len(p.tokens) &&
				p.tokens[p.current].Type == tokenizer.LEFT_BRACE

			var states map[string]State

			if isContainer {
				if nodeType == NODE_ELEMENT {
					nodeType = NODE_CONTAINER
				}
				// This is a container node
				containerNode := Node{
					Type:     nodeType, // Use declared type or default
					Text:     nodeName,
					Depth:    depth,
					State:    stateName,
					PropsDef: propsDef,
					States:   states,
					Line:     token.Line,
				}
				p.current++ // Skip the left brace

				// Parse children until we find closing brace
				for p.current < len(p.tokens) && p.tokens[p.current].Type != tokenizer.RIGHT_BRACE {
					childNode, err := p.parse(depth + 1)
					if err != nil {
						return Node{}, err
					}
					containerNode.Children = append(containerNode.Children, childNode)
				}

				if p.current >= len(p.tokens) {
					return Node{}, errors.New("unexpected end of input: missing closing brace")
				}
				if p.tokens[p.current].Type != tokenizer.RIGHT_BRACE {
					return Node{}, errors.New("expected closing brace")
				}
				p.current++ // Skip the right brace

				if depth == 0 {
					root.Children = append(root.Children, containerNode)
				} else {
					return containerNode, nil
				}
			} else {
				// Regular node
				node := Node{
					Type:     nodeType, // Use declared type or default
					Text:     nodeName,
					Depth:    depth,
					State:    stateName,
					PropsDef: propsDef,
					States:   states,
					Line:     token.Line,
				}

				if depth == 0 {
					root.Children = append(root.Children, node)
				} else {
					return node, nil
				}
			}
		default:
			p.current++
		}
	}

	if len(root.Globals) == 0 {
		root.Globals = nil
	}
	if len(root.GlobalStates) == 0 {
		root.GlobalStates = nil
	}
	return root, nil
}

func (p *Parser) tryParseConnection() (*Connection, bool, error) {
	start := p.current
	if start >= len(p.tokens) || p.tokens[start].Type != tokenizer.IDENTIFIER {
		return nil, false, nil
	}

	if start+6 >= len(p.tokens) {
		return nil, false, nil
	}

	fromID := strings.TrimSpace(p.tokens[start].Value)
	if p.tokens[start+1].Type != tokenizer.DOT {
		return nil, false, nil
	}

	if p.tokens[start+2].Type != tokenizer.IDENTIFIER {
		return nil, false, errors.New("expected anchor identifier after dot in connection")
	}

	if p.tokens[start+3].Type != tokenizer.ARROW {
		return nil, false, nil
	}

	if p.tokens[start+4].Type != tokenizer.IDENTIFIER {
		return nil, false, errors.New("expected target identifier after connection arrow")
	}

	if p.tokens[start+5].Type != tokenizer.DOT {
		return nil, false, errors.New("expected dot before target anchor in connection")
	}

	if p.tokens[start+6].Type != tokenizer.IDENTIFIER {
		return nil, false, errors.New("expected anchor identifier after dot in connection")
	}

	toID := strings.TrimSpace(p.tokens[start+4].Value)

	connection := &Connection{
		FromID:     fromID,
		FromAnchor: parseAnchorDescriptor(p.tokens[start+2].Value),
		ToID:       toID,
		ToAnchor:   parseAnchorDescriptor(p.tokens[start+6].Value),
		Line:       p.tokens[start].Line,
	}

	p.current = start + 7
	return connection, true, nil
}

func parseAnchorDescriptor(raw string) AnchorDescriptor {
	descriptor := AnchorDescriptor{Raw: strings.TrimSpace(raw)}
	if descriptor.Raw == "" {
		return descriptor
	}

	normalized := strings.ToLower(descriptor.Raw)
	directions := make([]rune, 0, len(normalized))
	digits := strings.Builder{}
	lastDirection := rune(0)

	applyDigits := func(direction rune, digits string) {
		if direction == 0 || digits == "" {
			return
		}

		if len(digits) > 6 {
			digits = digits[:6]
		}

		value, err := strconv.Atoi(digits)
		if err != nil {
			return
		}

		divisor := 1.0
		for range digits {
			divisor *= 10
		}

		fraction := float64(value) / divisor
		switch direction {
		case 'n', 's':
			descriptor.HorizontalFraction = fraction
			descriptor.HasHorizontalFraction = true
		case 'e', 'w':
			descriptor.VerticalFraction = fraction
			descriptor.HasVerticalFraction = true
		}
	}

	for _, r := range normalized {
		switch r {
		case 'w':
			applyDigits(lastDirection, digits.String())
			digits.Reset()
			descriptor.Horizontal = -1.0
			directions = append(directions, r)
			lastDirection = r
		case 'e':
			applyDigits(lastDirection, digits.String())
			digits.Reset()
			descriptor.Horizontal = 1.0
			directions = append(directions, r)
			lastDirection = r
		case 'n':
			applyDigits(lastDirection, digits.String())
			digits.Reset()
			descriptor.Vertical = -1.0
			directions = append(directions, r)
			lastDirection = r
		case 's':
			applyDigits(lastDirection, digits.String())
			digits.Reset()
			descriptor.Vertical = 1.0
			directions = append(directions, r)
			lastDirection = r
		default:
			if r >= '0' && r <= '9' {
				digits.WriteRune(r)
			} else {
				applyDigits(lastDirection, digits.String())
				digits.Reset()
				lastDirection = 0
			}
		}
	}

	applyDigits(lastDirection, digits.String())

	descriptor.Directions = directions
	return descriptor
}

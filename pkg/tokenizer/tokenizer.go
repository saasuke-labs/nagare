package tokenizer

import "strings"

// TokenType represents the type of token
type TokenType int

const (
	IDENTIFIER TokenType = iota
	LEFT_BRACE
	RIGHT_BRACE
	COLON       // For type declarations like "name:Type"
	AT          // For @state declarations
	LEFT_PAREN  // For props lists
	RIGHT_PAREN // For props lists
	COMMA       // For props lists
	EQUALS      // For props assignments
	ARROW       // For straight connection arrows like -->
	DOT         // For component property access like "browser.e"
	AMPERSAND   // For component references like "&browser.c"
)

// Token represents a lexical token
type Token struct {
	Type  TokenType
	Value string
	Line  int // 1-based source line the token starts on
}

// Tokenize converts input text into a sequence of tokens.
//
// Comments run to the end of the line and are skipped. A comment starts with
// "#" or "//" at the start of a line, or after a blank with "// " or "# "
// later in a line. So "https://example.com" and a "#fff" colour value are not
// comments.
func Tokenize(input string) []Token {
	// Handle empty input
	if strings.TrimSpace(input) == "" {
		return []Token{}
	}

	var tokens []Token
	var currentWord strings.Builder
	line := 1
	wordLine := 1
	lineStart := true // only blanks seen since the last newline

	// Helper to add word token if there's any
	flushWord := func() {
		if currentWord.Len() > 0 {
			tokens = append(tokens, Token{
				Type:  IDENTIFIER,
				Value: strings.TrimSpace(currentWord.String()),
				Line:  wordLine,
			})
			currentWord.Reset()
		}
	}
	emit := func(t TokenType) {
		flushWord()
		tokens = append(tokens, Token{Type: t, Line: line})
	}
	writeChar := func(c byte) {
		if currentWord.Len() == 0 {
			wordLine = line
		}
		currentWord.WriteByte(c)
	}
	skipToLineEnd := func(i int) int {
		for i < len(input) && input[i] != '\n' {
			i++
		}
		return i - 1 // the loop's i++ lands on the newline
	}

	for i := 0; i < len(input); i++ {
		char := input[i]
		atLineStart := lineStart
		if char != ' ' && char != '\t' && char != '\r' && char != '\n' {
			lineStart = false
		}

		if char == '#' && (atLineStart || (afterBlank(input, i) && beforeBlank(input, i))) {
			flushWord()
			i = skipToLineEnd(i)
			continue
		}
		if char == '/' && i+1 < len(input) && input[i+1] == '/' && (atLineStart || afterBlank(input, i)) {
			flushWord()
			i = skipToLineEnd(i)
			continue
		}

		switch char {
		case '{':
			emit(LEFT_BRACE)
		case '}':
			emit(RIGHT_BRACE)
		case ':':
			emit(COLON)
		case '@':
			emit(AT)
		case '(':
			emit(LEFT_PAREN)
		case ')':
			emit(RIGHT_PAREN)
		case ',':
			emit(COMMA)
		case '=':
			emit(EQUALS)
		case '.':
			emit(DOT)
		case '&':
			emit(AMPERSAND)
		case '-':
			if i+2 < len(input) && input[i:i+3] == "-->" {
				flushWord()
				tokens = append(tokens, Token{Type: ARROW, Value: "-->", Line: line})
				i += 2
				continue
			}
			writeChar(char)
		case '\n':
			flushWord() // Force a word break on newline
			line++
			lineStart = true
		case ' ', '\t', '\r':
			flushWord() // Split on significant whitespace
		default:
			// Handle string literals
			if char == '"' || char == '\'' {
				flushWord()
				// Add the opening quote
				tokens = append(tokens, Token{Type: IDENTIFIER, Value: string(char), Line: line})
				startLine := line
				// Get the string content
				i++
				for i < len(input) && input[i] != char {
					if input[i] == '\n' {
						line++
					}
					currentWord.WriteByte(input[i])
					i++
				}
				if currentWord.Len() > 0 {
					tokens = append(tokens, Token{Type: IDENTIFIER, Value: currentWord.String(), Line: startLine})
					currentWord.Reset()
				}
				// Add the closing quote if we found it
				if i < len(input) {
					tokens = append(tokens, Token{Type: IDENTIFIER, Value: string(char), Line: line})
				}
				continue
			}
			writeChar(char)
		}
	}

	flushWord() // Flush any remaining word
	return tokens
}

func afterBlank(input string, i int) bool {
	return i > 0 && (input[i-1] == ' ' || input[i-1] == '\t')
}

func beforeBlank(input string, i int) bool {
	return i+1 >= len(input) || input[i+1] == ' ' || input[i+1] == '\t' || input[i+1] == '\r' || input[i+1] == '\n'
}

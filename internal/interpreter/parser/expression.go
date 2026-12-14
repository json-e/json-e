package parser

import "strings"

var tokenizer = *NewTokenizer(`\s+`, strings.Split(
	`** + - * / [ ] . ( ) { } : , >= <= < > == != ! && || true false in null number identifier string`, " ",
), map[string]string{
	"number":     `[0-9]+(?:\.[0-9]+)?`,
	"identifier": `[a-zA-Z_][a-zA-Z_0-9]*`,
	"string":     `'[^']*'|"[^"]*"`,
	"true":       `true\b`,
	"false":      `false\b`,
	"in":         `in\b`,
	"null":       `null\b`,
})

var expectedInfixTokens = strings.Split(
	`!= && ( * ** + - . / < <= == > >= [ in ||`, " ",
)

func parseFrom(source string, offset int) (Parser, IASTNode, error) {
	var parser Parser
	if err := parser.NewParser(source, tokenizer, offset); err != nil {
		return parser, nil, err
	}
	tree, err := parser.Parse(0)
	return parser, tree, err
}

// ParseExpression parses source as a complete expression, failing if anything follows it.
func ParseExpression(source string) (IASTNode, error) {
	parser, tree, err := parseFrom(source, 0)
	if err != nil {
		return nil, err
	}
	if !parser.CurrentToken.IsEmpty() {
		return nil, SyntaxError{
			Source:   source,
			Start:    parser.CurrentToken.Start,
			End:      parser.CurrentToken.End,
			Expected: expectedInfixTokens,
		}
	}
	return tree, nil
}

// ParseUntilTerminator parses an expression starting at offset in source, which must end at a
// token of kind terminator. It returns the tree and the offset just past the terminator.
func ParseUntilTerminator(source string, offset int, terminator string) (IASTNode, int, error) {
	parser, tree, err := parseFrom(source, offset)
	if err != nil {
		return nil, 0, err
	}
	if parser.CurrentToken.IsEmpty() {
		return nil, 0, SyntaxError{
			Message: "unterminated ${..} expression",
		}
	}
	if parser.CurrentToken.Kind != terminator {
		return nil, 0, SyntaxError{
			Source:   source,
			Start:    parser.CurrentToken.Start,
			End:      parser.CurrentToken.End,
			Expected: expectedInfixTokens,
		}
	}
	return tree, parser.CurrentToken.End, nil
}

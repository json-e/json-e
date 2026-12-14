// Package parser exposes json-e's expression parser, so a program can inspect an expression's
// syntax tree without evaluating it: for example, to find which context values it reads.
//
// The tree is the one json-e evaluates. Nodes are values, not pointers, so a type switch
// matches them as BinOp, ContextValue and so on. A literal (number, string, true, false,
// null) is an ASTNode whose Token.Kind names the literal; a string's Token.Value keeps its
// quotes. Property access a.b is a BinOp with Token.Kind "." whose Right is an ASTNode
// holding the identifier b.
//
// Two quirks of the tree: a "**" BinOp holds the exponent in Left and the base in Right,
// and some malformed expressions, such as "(a + )", parse without an error and leave a nil
// child where the missing operand would be.
package parser

import "github.com/json-e/json-e/v4/internal/interpreter/parser"

type (
	// Node is any node of an expression's syntax tree.
	Node = parser.IASTNode
	// ASTNode is a literal, or the property name on the right of a "." BinOp.
	ASTNode = parser.ASTNode
	// BinOp is a binary operator, including property access with ".". For "**", Left is the
	// exponent and Right the base.
	BinOp = parser.BinOp
	// UnaryOp is a unary operator: "!", "-" or "+".
	UnaryOp = parser.UnaryOp
	// FunctionCall calls Name with Args.
	FunctionCall = parser.FunctionCall
	// ContextValue is an identifier, looked up in the context. Only Token is set.
	ContextValue = parser.ContextValue
	// List is an array literal.
	List = parser.List
	// ValueAccess is an index or slice: Arr[Left] or Arr[Left:Right]. In a slice, Left or
	// Right is nil when omitted, as in a[:2] or a[1:].
	ValueAccess = parser.ValueAccess
	// Object is an object literal.
	Object = parser.Object
	// Token is a token of the source, with its kind, text and offsets.
	Token = parser.Token
	// SyntaxError is the error returned for an expression that does not parse.
	SyntaxError = parser.SyntaxError
)

// ParseExpression returns the syntax tree of a json-e expression, such as the value of an
// $eval, or a SyntaxError if it does not parse. As with Render, the parser recurses once per
// nesting level, so bound the length of untrusted input.
func ParseExpression(expression string) (Node, error) {
	return parser.ParseExpression(expression)
}

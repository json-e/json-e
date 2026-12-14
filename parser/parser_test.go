package parser_test

import (
	"testing"

	jsone "github.com/json-e/json-e/v4"
	"github.com/json-e/json-e/v4/parser"
	"github.com/stretchr/testify/require"
)

func TestParseExpressionReturnsTheTree(t *testing.T) {
	tree, err := parser.ParseExpression("len(a.b) > 'x'")
	require.NoError(t, err)

	comparison := tree.(parser.BinOp)
	require.Equal(t, ">", comparison.Token.Kind)
	require.Equal(t, "'x'", comparison.Right.(parser.ASTNode).Token.Value)

	call := comparison.Left.(parser.FunctionCall)
	require.Equal(t, "len", call.Name.(parser.ContextValue).Token.Value)

	access := call.Args[0].(parser.BinOp)
	require.Equal(t, ".", access.Token.Kind)
	require.Equal(t, "a", access.Left.(parser.ContextValue).Token.Value)
	require.Equal(t, "b", access.Right.(parser.ASTNode).Token.Value)
}

func TestParseExpressionPutsThePowerExponentOnTheLeft(t *testing.T) {
	tree, err := parser.ParseExpression("base ** exp")
	require.NoError(t, err)

	power := tree.(parser.BinOp)
	require.Equal(t, "**", power.Token.Kind)
	require.Equal(t, "exp", power.Left.(parser.ContextValue).Token.Value)
	require.Equal(t, "base", power.Right.(parser.ContextValue).Token.Value)
}

func TestParseExpressionReturnsUnaryAccessListAndObjectNodes(t *testing.T) {
	tree, err := parser.ParseExpression("!({k: [1, -x]}['k'][0:1])")
	require.NoError(t, err)

	not := tree.(parser.UnaryOp)
	require.Equal(t, "!", not.Token.Kind)

	slice := not.Expr.(parser.ValueAccess)
	require.True(t, slice.IsInterval)
	require.Equal(t, "0", slice.Left.(parser.ASTNode).Token.Value)
	require.Equal(t, "1", slice.Right.(parser.ASTNode).Token.Value)

	index := slice.Arr.(parser.ValueAccess)
	require.False(t, index.IsInterval)
	require.Equal(t, "'k'", index.Left.(parser.ASTNode).Token.Value)

	list := index.Arr.(parser.Object).Obj["k"].(parser.List)
	require.Len(t, list.List, 2)
	require.Equal(t, "-", list.List[1].(parser.UnaryOp).Token.Kind)
}

func TestParseExpressionFailsAsRenderDoes(t *testing.T) {
	for _, expression := range []string{"a b", "a +", "(a", "a[1:"} {
		t.Run(expression, func(t *testing.T) {
			_, parseErr := parser.ParseExpression(expression)
			require.IsType(t, parser.SyntaxError{}, parseErr)

			_, renderErr := jsone.Render(map[string]interface{}{"$eval": expression}, map[string]interface{}{})
			require.EqualError(t, renderErr, parseErr.Error())
		})
	}
}

func TestParseExpressionDoesNotEvaluate(t *testing.T) {
	_, err := parser.ParseExpression("undefinedValue + undefinedFunction()")
	require.NoError(t, err)
}

package interpreter

import (
	p "github.com/json-e/json-e/v4/internal/interpreter/parser"
)

func Parse(source string, context interface{}) (interface{}, error) {
	var newInterpreter NewInterpreter
	tree, err := p.ParseExpression(source)
	if err != nil {
		return nil, err
	}
	newInterpreter.AddContext(context.(map[string]interface{}))
	return newInterpreter.Interpret(tree)
}

func ParseUntilTerminator(source string, offset int, terminator string, context interface{}) (interface{}, int, error) {
	var newInterpreter NewInterpreter
	tree, end, err := p.ParseUntilTerminator(source, offset, terminator)
	if err != nil {
		return nil, 0, err
	}
	newInterpreter.AddContext(context.(map[string]interface{}))
	result, err := newInterpreter.Interpret(tree)
	if err != nil {
		return nil, 0, err
	}

	return result, end, nil
}

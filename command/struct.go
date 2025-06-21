package command

import "github.com/respectZ/command-parser/token"

type Command struct {
	Overloads []CommandOverload `json:"overloads"`
}

type CommandOverload struct {
	Parameters []CommandOverloadParameter `json:"parameters"`
}

type CommandOverloadParameter struct {
	Name          string                      `json:"name"`
	TokenKind     token.TokenKind             `json:"token"`
	Optional      bool                        `json:"optional"`
	LiteralValues []string                    `json:"-"`
	Match         func(tok token.Token) error `json:"-"`
}

type CommandResult struct {
	Name      string            `json:"name"`
	Tokens    []token.Token     `json:"tokens"`
	Overloads []CommandOverload `json:"overloads"`
}

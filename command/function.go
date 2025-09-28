package command

import (
	"github.com/respectZ/command-parser/token"
)

var Function = Command{
	Description: "Runs commands found in the corresponding function file.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},
	},
}

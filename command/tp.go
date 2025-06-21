package command

import "github.com/respectZ/command-parser/token"

var Tp = Command{
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "position",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
			},
		},
	},
}

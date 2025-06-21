package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clear = Command{
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  false,
				},
				{
					Name:      "itemName",
					TokenKind: token.KindLiteral,
					Optional:  true,
				},
				{
					Name:      "data",
					TokenKind: token.KindNumber,
					Optional:  true,
				},
				{
					Name:      "maxCount",
					TokenKind: token.KindNumber,
					Optional:  true,
				},
			},
		},
	},
}

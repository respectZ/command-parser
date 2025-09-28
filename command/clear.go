package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clear = Command{
	Description: "Clears items from player inventory.",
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
					TokenKind: token.KindString,
					Optional:  true,
					Tags:      []string{TagItemId},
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

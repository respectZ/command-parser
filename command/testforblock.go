package command

import (
	"github.com/respectZ/command-parser/token"
)

var Testforblock = Command{
	Description: "Tests whether a certain block is in a specific location.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "tileName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagBlockId},
			},
			{
				Name:      "blockStates",
				TokenKind: token.KindMap,
				Optional:  true,
				Tags:      []string{TagBlockState},
			},
		}},
	},
}

package command

import (
	"github.com/respectZ/command-parser/token"
)

var Setblock = Command{
	Description: "Changes a block to another block.",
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
				Optional:  false,
				Tags:      []string{TagBlockState},
			},
			{
				Name:          "oldBlockHandling",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"destroy", "keep", "replace"},
				Tags:          []string{TagUseNamed},
			},
		}},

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
				Name:          "oldBlockHandling",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"destroy", "keep", "replace"},
				Tags:          []string{TagUseNamed},
			},
		}},
	},
}

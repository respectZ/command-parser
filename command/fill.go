package command

import (
	"github.com/respectZ/command-parser/token"
)

var oldBlockHandling = []string{
	"destroy",
	"hollow",
	"keep",
	"outline",
	"replace",
}

var Fill = Command{
	Description: "Fills all or parts of a region with a specific block.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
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
				LiteralValues: oldBlockHandling,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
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
				LiteralValues: oldBlockHandling,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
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
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:      "replaceTileName",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagBlockId},
			},
			{
				Name:      "replaceBlockStates",
				TokenKind: token.KindMap,
				Optional:  true,
				Tags:      []string{TagBlockState},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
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
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:      "replaceTileName",
				TokenKind: token.KindString,
				Optional:  true,
			},
			{
				Name:      "replaceBlockStates",
				TokenKind: token.KindMap,
				Optional:  true,
				Tags:      []string{TagBlockState},
			},
		}},
	},
}

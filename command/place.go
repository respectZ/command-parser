package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

var Place = Command{
	Description: "Places a jigsaw structure, feature, or feature rule in the world.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"place"},
			},
			{
				Name:          "structure",
				TokenKind:     token.KindString,
				Optional:      false,
				Tags:          []string{TagJigsawStructure},
				LiteralValues: vanilla.JigsawStructure,
			},
			{
				Name:      "pos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
			{
				Name:      "ignoreStartHeight",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "keepJigsaws",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "includeEntities",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:          "liquidSettings",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"apply_waterlogging", "ignore_waterlogging"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"place"},
			},
			{
				Name:      "pool",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagJigsawTemplatePool},
			},
			{
				// TODO: Check this
				Name:      "jigsawTarget",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				// TODO: Check range
				Name:      "maxDepth",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "pos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
			{
				Name:      "keepJigsaws",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "includeEntities",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:          "liquidSettings",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"apply_waterlogging", "ignore_waterlogging"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"feature"},
			},
			{
				Name:      "feature",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFeature},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"featurerule"},
			},
			{
				Name:      "featurerule",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFeatureRule},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},
	},
}

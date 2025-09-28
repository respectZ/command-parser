package command

import (
	"github.com/respectZ/command-parser/token"
)

var Structure = Command{
	Description: "Saves or loads a structure in the world.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"save"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagStructure},
			},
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
				Name:          "saveMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"disk", "memoery"},
				Tags:          []string{TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"save"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagStructure},
			},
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
				Name:      "includeEntities",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:          "saveMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"disk", "memoery"},
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "includeBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "action",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagStructure},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"load"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagStructure},
			},
			{
				Name:      "to",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "rotation",
				TokenKind: token.KindString,
				Optional:  true,
				LiteralValues: []string{
					"0_degrees",
					"180_degrees",
					"270_degrees",
					"90_degrees",
				},
				Tags: []string{TagUseNamed},
			},
			{
				Name:      "mirror",
				TokenKind: token.KindString,
				Optional:  true,
				LiteralValues: []string{
					"none",
					"x",
					"xz",
					"z",
				},
				Tags: []string{TagUseNamed},
			},
			{
				Name:      "includeEntities",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "includeBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "waterlogged",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "integrity",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0, 100),
			},
			{
				Name:      "seed",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"load"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagStructure},
			},
			{
				Name:      "to",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "rotation",
				TokenKind: token.KindString,
				Optional:  true,
				LiteralValues: []string{
					"0_degrees",
					"180_degrees",
					"270_degrees",
					"90_degrees",
				},
				Tags: []string{TagUseNamed},
			},
			{
				Name:      "mirror",
				TokenKind: token.KindString,
				Optional:  true,
				LiteralValues: []string{
					"none",
					"x",
					"xz",
					"z",
				},
				Tags: []string{TagUseNamed},
			},
			{
				Name:      "animationMode",
				TokenKind: token.KindString,
				Optional:  true,
				LiteralValues: []string{
					"block_by_block",
					"layer_by_layer",
				},
			},
			{
				Name:      "animationSeconds",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMinMax(0, 100),
			},
			{
				Name:      "includeEntities",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "includeBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "waterlogged",
				TokenKind: token.KindBool,
				Optional:  true,
			},
			{
				Name:      "integrity",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0, 100),
			},
			{
				Name:      "seed",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},
	},
}

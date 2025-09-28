package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

// TODO: Proper parser for chained execute command

var ifUnless = []string{
	"if",
	"unless",
}

var Execute = Command{
	Description: "Executes a command on behalf of one or more entities.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"as"},
			},
			{
				Name:      "origin",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"at"},
			},
			{
				Name:      "origin",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"in"},
			},
			{
				Name:          "dimension",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Dimension,
				Tags:          []string{TagDimension, TagUseNamed},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"positioned"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"positioned"},
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"as"},
			},
			{
				Name:      "origin",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rotated"},
			},
			{
				Name:      "yaw",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "pitch",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rotated"},
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"as"},
			},
			{
				Name:      "origin",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "origin",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "anchor",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"eyes", "feet"},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"align"},
			},
			{
				Name:          "axes",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"xyz", "xy", "xz", "yz", "x", "y", "z"},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"anchored"},
			},
			{
				Name:          "anchored",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"eyes", "feet"},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"block"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "block",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagBlockId},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"block"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "block",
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
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"blocks"},
			},
			{
				Name:      "begin",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "end",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "scan mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"all", "masked"},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"score"},
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:      "operation",
				TokenKind: token.KindString,
				Optional:  false,
				LiteralValues: []string{
					"<",
					"<=",
					">",
					">=",
				},
				Tags: []string{TagUseNamed},
			},
			{
				Name:      "source",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: ifUnless,
			},
			{
				Name:          "secondary subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"score"},
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:          "matches",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"matches"},
			},
			{
				Name:      "range",
				TokenKind: token.KindRange,
				Optional:  false,
			},
			{
				Name:      "chainedCommand",
				TokenKind: token.KindChainedCommand,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"run"},
			},
			{
				Name:      "command",
				TokenKind: token.KindCommand,
				Optional:  false,
			},
		}},
	},
}

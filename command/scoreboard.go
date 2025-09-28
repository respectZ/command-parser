package command

import (
	"github.com/respectZ/command-parser/token"
)

var Scoreboard = Command{
	Description: "Tracks and displays scores for various objectives.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"objectives"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:          "criteria",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"dummy"},
			},
			{
				Name:      "displayName",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"objectives"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"remove"},
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"objectives"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"list"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"objectives"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"setdisplay"},
			},
			{
				Name:          "displaySlot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"belowname", "list", "sidebar"},
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:          "sortOrder",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"ascending", "descending"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"objectives"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"setdisplay"},
			},
			{
				Name:          "displaySlot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"belowname"},
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagScoreboardObjective},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"list"},
			},
			{
				Name:      "playername",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set", "add", "remove"},
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagScoreboardObjective},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"test"},
			},
			{
				Name:      "player",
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
				Name:      "min",
				TokenKind: token.KindWildcardInt,
				Optional:  false,
			},
			{
				Name:      "max",
				TokenKind: token.KindWildcardInt,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"random"},
			},
			{
				Name:      "player",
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
				Name:      "min",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "max",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set", "add", "remove"},
			},
			{
				Name:      "player",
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
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "category",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"players"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"operation"},
			},
			{
				Name:      "targetName",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "targetObjective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
			{
				Name:      "operation",
				TokenKind: token.KindString,
				Optional:  false,
				LiteralValues: []string{
					"%=",
					"*=",
					"+=",
					"-=",
					"/=",
					"<",
					"=",
					">",
					"><",
				},
			},
			{
				Name:      "selector",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "objective",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScoreboardObjective},
			},
		}},
	},
}

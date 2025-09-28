package command

import (
	"github.com/respectZ/command-parser/token"
)

var permission = []string{
	"camera",
	"dismount",
	"jump",
	"lateral_movement",
	"mount",
	"move_backward",
	"move_forward",
	"move_left",
	"move_right",
	"movement",
	"sneak",
}

var Inputpermission = Command{
	Description: "Sets whether or not a player's input can affect their character.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "option",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "targets",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "permission",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: permission,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "state",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"disabled", "enabled"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "option",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"query"},
			},
			{
				Name:      "targets",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "permission",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: permission,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "state",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"disabled", "enabled"},
			},
		}},
	},
}

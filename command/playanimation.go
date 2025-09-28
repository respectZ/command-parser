package command

import (
	"github.com/respectZ/command-parser/token"
)

var Playanimation = Command{
	Description: "Makes one or more entities play a one-off animation. Assumes all variables are setup correctly.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "animation",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagClientAnimation},
			},
			{
				Name:      "next_state",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagClientAnimation},
			},
			{
				Name:      "blend_out_time",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMin(0),
			},
			{
				Name:      "stop_expression",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagMolang},
			},
			{
				Name:      "controller",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},
	},
}

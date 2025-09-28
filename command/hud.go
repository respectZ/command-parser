package command

import (
	"github.com/respectZ/command-parser/token"
)

var hudElement = []string{
	"air_bubbles",
	"all",
	"armor",
	"crosshair",
	"health",
	"horse_health",
	"hotbar",
	"hunger",
	"item_text",
	"paperdoll",
	"progress_bar",
	"status_effects",
	"tooltips",
	"touch_controls",
}

var Hud = Command{
	Description: "Changes the visibility of hud elements.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "visible",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"hide", "reset"},
			},
			{
				Name:          "hud_element",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: hudElement,
			},
		}},
	},
}

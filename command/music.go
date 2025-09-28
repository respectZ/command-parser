package command

import (
	"github.com/respectZ/command-parser/token"
)

var Music = Command{
	Description: "Allows you to control playing music tracks.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"queue"},
			},
			{
				Name:      "trackName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagMusicTrack},
			},
			{
				Name:      "volume",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0.01, 1),
			},
			{
				Name:      "fadeSeconds",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0, 10),
			},
			{
				Name:          "repeatMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"loop", "play_once"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"play"},
			},
			{
				Name:      "trackName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagMusicTrack},
			},
			{
				Name:      "volume",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0.01, 1),
			},
			{
				Name:      "fadeSeconds",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0, 10),
			},
			{
				Name:          "repeatMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"loop", "play_once"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"stop"},
			},
			{
				Name:      "fadeSeconds",
				TokenKind: token.KindFloat,
				Optional:  true,
				Range:     rangeMinMax(0, 10),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"volume"},
			},
			{
				Name:      "volume",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMinMax(0.01, 1),
			},
		}},
	},
}

package command

import (
	"fmt"

	"github.com/respectZ/command-parser/token"
)

// TODO: move suffix to struct

var Xp = Command{
	Description: "Adds or removes player experience.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "amount",
				TokenKind: token.KindSuffixedNumber,
				Optional:  false,
				Matcher: func(tok token.Token) error {
					if castedToken, ok := tok.(*token.SuffixedNumberToken); ok {
						if castedToken.Suffix == "L" {
							return nil
						}
					}
					return fmt.Errorf("expected a suffixed number with suffix 'L'")
				},
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},
	},
}

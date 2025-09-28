package command

import (
	"fmt"
	"strings"

	"github.com/respectZ/command-parser/token"
)

var Scriptevent = Command{
	Description: "Triggers a script event with an ID and message.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "messageId",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagScriptEvent},
				Matcher: func(tok token.Token) error {
					if strTok, ok := tok.(*token.StringToken); ok {
						str := strTok.Value
						if strings.HasPrefix(str, "minecraft:") || !strings.Contains(str, ":") {
							return fmt.Errorf("identifier must have a namespace that is not \"minecraft\"")
						}
					}
					return nil
				},
			},
			{
				Name:      "message",
				TokenKind: token.KindString,
				Optional:  false,
				Greedy:    true,
			},
		}},
	},
}

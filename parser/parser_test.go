package parser_test

import (
	"testing"

	"github.com/respectZ/command-parser/parser"
)

var Inputs = []string{
	"inputpermission set @s",
	"inputpermission set @s movement false",
	"aimassist @s set 1",
	"execute in over",
	"execute at @s run inputpermission set",
	"execute in overworld as @s if block ~~~",
	"execute in asdf run say hi",
	"execute in overworld at @s run inputpermission set @s false",
	"execute in overworld at @s run inputpermission set @s",
	"execute in overworld at @s run inputpermission set @s movement false",
	"tp ~~~ yaterata er",
	"setblock a b c",
	"camerashake add",
	"camerashake",
	"camerashake stop",
	"camerashake stop player extra",
	"say",
	"inputpermisson set @",
}

func TestCommands(t *testing.T) {
	for _, input := range Inputs {
		_, err := parser.Parse(input)
		if err != nil {
			t.Logf("input: %s, err: %v", input, err.Error())
		}
	}
}

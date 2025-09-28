package token

type ChainedCommandToken struct {
	Value string `json:"value"`
	Start uint32 `json:"start"`
}

func (c *ChainedCommandToken) GetKind() TokenKind {
	return KindChainedCommand
}

func (c *ChainedCommandToken) GetValue() any {
	return c.Value
}

func (c *ChainedCommandToken) GetRawValue() string {
	return c.Value
}

func (c *ChainedCommandToken) GetStart() uint32 {
	return c.Start
}

func (c *ChainedCommandToken) SetValue(input string) error {
	c.Value = input
	return nil
}

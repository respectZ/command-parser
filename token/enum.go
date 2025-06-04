package token

type TokenType string

const (
	TokenTypeLiteral     TokenType = "LiteralToken"
	TokenTypeBool        TokenType = "BoolToken"
	TokenTypeNumber      TokenType = "NumberToken"
	TokenTypeFloat       TokenType = "FloatToken"
	TokenTypeSelector    TokenType = "SelectorToken"
	TokenTypeMap         TokenType = "MapToken"
	TokenTypeJson        TokenType = "JsonToken"
	TokenTypeRawMessage  TokenType = "RawMessageToken"
	TokenTypeLocalNumber TokenType = "LocalNumberToken"
	TokenTypePosition    TokenType = "PositionToken"
	// Commands stuff
	TokenTypePositiveFloat   TokenType = "PositiveFloatToken"
	TokenTypeNormalizedFloat TokenType = "NormalizedFloatToken"
)

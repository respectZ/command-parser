package token

type TokenKind string

const (
	KindLiteral     TokenKind = "LiteralToken"
	KindBool        TokenKind = "BoolToken"
	KindNumber      TokenKind = "NumberToken"
	KindFloat       TokenKind = "FloatToken"
	KindSelector    TokenKind = "SelectorToken"
	KindMap         TokenKind = "MapToken"
	KindJson        TokenKind = "JsonToken"
	KindRawMessage  TokenKind = "RawMessageToken"
	KindLocalNumber TokenKind = "LocalNumberToken"
	// Commands stuff
	KindPosition        TokenKind = "PositionToken"
	KindPositiveFloat   TokenKind = "PositiveFloatToken"
	KindNormalizedFloat TokenKind = "NormalizedFloatToken"
)

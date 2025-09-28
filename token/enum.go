package token

type TokenKind string

const (
	// Basic kinds
	// String
	KindString TokenKind = "StringToken"
	// Boolean
	KindBool TokenKind = "BoolToken"
	// Number (integer)
	KindNumber TokenKind = "NumberToken"
	// Float (floating point number)
	KindFloat TokenKind = "FloatToken"
	// Entity selector
	KindSelector TokenKind = "SelectorToken"
	// Map (key-value pairs), such as block states
	KindMap TokenKind = "MapToken"
	// JSON (in JSON format)
	KindJson TokenKind = "JsonToken"
	// JSON Raw Message
	KindRawMessage TokenKind = "RawMessageToken"
	// Local Number (relative coordinate) (e.g., ~1, ^2.5). Also accepts floats.
	KindLocalNumber TokenKind = "LocalNumberToken"
	// Commands stuff
	// Position (x y z coordinates)
	KindPosition TokenKind = "PositionToken"
	// Chained command for execute command.
	KindChainedCommand TokenKind = "ChainedCommandToken"
	// Range (e.g., 1..5, ..10, 20.., !5, !..0, !0.., !0..10). Also accepts integer.
	KindRange TokenKind = "RangeToken"
	// Command
	KindCommand TokenKind = "CommandToken"
	// Suffixed number (e.g., 10d, 5s, 2h) (integer only)
	KindSuffixedNumber TokenKind = "SuffixedNumberToken"
	// Wildcard integer (e.g., *, 1, -5)
	KindWildcardInt TokenKind = "WildcardIntToken"
)

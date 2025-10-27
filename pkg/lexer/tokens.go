package lexer

type TokenType int

const (
	TOKEN_EOF TokenType = iota
	TOKEN_IDENTIFIER
	TOKEN_SELECT
	TOKEN_FROM
	TOKEN_WHERE
	TOKEN_JOIN
	TOKEN_INNER
	TOKEN_LEFT
	TOKEN_RIGHT
	TOKEN_FULL
	TOKEN_CROSS
	TOKEN_ON
	TOKEN_EQUAL
	TOKEN_UNEQUAL
	TOKEN_AS
	TOKEN_COMMA
	TOKEN_DOT
	TOKEN_STAR
	TOKEN_LPAREN
	TOKEN_RPAREN
	TOKEN_STRING
	TOKEN_NUMBER
)

func (t TokenType) String() string {
	switch t {
	case TOKEN_EOF:
		return "EOF"
	case TOKEN_IDENTIFIER:
		return "IDENTIFIER"
	case TOKEN_SELECT:
		return "SELECT"
	case TOKEN_FROM:
		return "FROM"
	case TOKEN_WHERE:
		return "WHERE"
	case TOKEN_JOIN:
		return "JOIN"
	case TOKEN_INNER:
		return "INNER"
	case TOKEN_LEFT:
		return "LEFT"
	case TOKEN_RIGHT:
		return "RIGHT"
	case TOKEN_FULL:
		return "FULL"
	case TOKEN_CROSS:
		return "CROSS"
	case TOKEN_ON:
		return "ON"
	case TOKEN_EQUAL:
		return "="
	case TOKEN_UNEQUAL:
		return "!="
	case TOKEN_AS:
		return "AS"
	case TOKEN_COMMA:
		return ","
	case TOKEN_DOT:
		return "."
	case TOKEN_STAR:
		return "*"
	case TOKEN_LPAREN:
		return "("
	case TOKEN_RPAREN:
		return ")"
	case TOKEN_STRING:
		return "STRING"
	case TOKEN_NUMBER:
		return "NUMBER"
	default:
		return "UNKNOWN"
	}
}

type Token struct {
	Type  TokenType
	Value string
}

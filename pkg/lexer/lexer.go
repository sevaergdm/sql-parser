package lexer

import (
	"strings"
	"unicode"
)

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

type Lexer struct {
	input string
	pos   int
	ch    rune
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.pos >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = rune(l.input[l.pos])
	}
	l.pos++
}

func (l *Lexer) peekChar() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos])
}

func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.ch) {
		l.readChar()
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.pos - 1
	for unicode.IsLetter(l.ch) || unicode.IsDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}
	return l.input[start : l.pos-1]
}

func (l *Lexer) readNumber() string {
	start := l.pos - 1
	for unicode.IsDigit(l.ch) || l.ch == '.' {
		l.readChar()
	}
	return l.input[start:l.pos-1]
}

func (l *Lexer) readString(quote rune) string {
	start := l.pos
	l.readChar()
	for l.ch != quote && l.ch != 0 {
		l.readChar()
	}
	str := l.input[start:l.pos-1]
	l.readChar()
	return str
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	var tok Token

	switch l.ch {
	case 0:
		tok = Token{Type: TOKEN_EOF, Value: ""}
		l.readChar()
	case ',':
		tok = Token{Type: TOKEN_COMMA, Value: ","}
		l.readChar()
	case '.':
		tok = Token{Type: TOKEN_DOT, Value: "."}
		l.readChar()
	case '*':
		tok = Token{Type: TOKEN_STAR, Value: "*"}
		l.readChar()
	case '(':
		tok = Token{Type: TOKEN_LPAREN, Value: "("}
		l.readChar()
	case ')':
		tok = Token{Type: TOKEN_RPAREN, Value: ")"}
		l.readChar()
	case '\'', '"':
		quote := l.ch
		tok = Token{Type: TOKEN_STRING, Value: l.readString(quote)}
	case '=':
		tok = Token{Type: TOKEN_EQUAL, Value: "="}
		l.readChar()
	default:
		if unicode.IsLetter(l.ch) {
			ident := l.readIdentifier()
			tok = Token{Type: identifierType(ident), Value: ident}
			return tok
		} else if unicode.IsDigit(l.ch) {
			tok = Token{Type: TOKEN_NUMBER, Value: l.readNumber()}
			return tok
		} else {
			tok = Token{Type: TOKEN_IDENTIFIER, Value: string(l.ch)}
			l.readChar()
		}
	}
	return tok
}

func identifierType(ident string) TokenType {
	keywords := map[string]TokenType{
		"SELECT": TOKEN_SELECT,
		"FROM": TOKEN_FROM,
		"WHERE": TOKEN_WHERE,
		"JOIN": TOKEN_JOIN,
		"INNER": TOKEN_INNER,
		"LEFT": TOKEN_LEFT,
		"RIGHT": TOKEN_RIGHT,
		"FULL": TOKEN_FULL,
		"CROSS": TOKEN_CROSS,
		"ON": TOKEN_ON,
		"AS": TOKEN_AS,
	}

	if tokType, ok := keywords[strings.ToUpper(ident)]; ok {
		return tokType
	}
	return TOKEN_IDENTIFIER
}

package lexer

import (
	"strings"
	"unicode"
)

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

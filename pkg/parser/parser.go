package parser

import (
	"fmt"

	"sql-parser/pkg/lexer"
)

type Parser struct {
	lexer     *lexer.Lexer
	curToken  lexer.Token
	peekToken lexer.Token
}

func NewParser(lexer *lexer.Lexer) *Parser {
	p := &Parser{lexer: lexer}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) expectToken(t lexer.TokenType) bool {
	if p.curToken.Type == t {
		p.nextToken()
		return true
	}
	return false
}

func (p *Parser) ParseSelect() (*SelectStatement, error) {
	stmt := &SelectStatement{}

	if !p.expectToken(lexer.TOKEN_SELECT) {
		return nil, fmt.Errorf("Expected SELECT keyword")
	}

	for {
		col, err := p.parseColumn()
		if err != nil {
			return nil, err
		}
		stmt.Columns = append(stmt.Columns, *col)

		if p.curToken.Type != lexer.TOKEN_COMMA {
			break
		}
		p.nextToken()
	}

	if p.curToken.Type == lexer.TOKEN_FROM {
		p.nextToken()
		table, err := p.parseTable()
		if err != nil {
			return nil, err
		}
		stmt.From = table
	}

	for {
		joinType := lexer.TOKEN_INNER

		if p.curToken.Type == lexer.TOKEN_LEFT ||
			p.curToken.Type == lexer.TOKEN_RIGHT ||
			p.curToken.Type == lexer.TOKEN_FULL ||
			p.curToken.Type == lexer.TOKEN_CROSS {

			joinType = p.curToken.Type
			p.nextToken()
		}

		if p.curToken.Type != lexer.TOKEN_JOIN {
			break
		}
		p.nextToken()

		joinExpr, err := p.parseJoin(joinType)
		if err != nil {
			return nil, err
		}

		stmt.Join = append(stmt.Join, joinExpr)
	}

	return stmt, nil
}

func (p *Parser) parseJoin(joinType lexer.TokenType) (*JoinExpr, error) {
		joinExpr := &JoinExpr{JoinType: joinType}
		table, err := p.parseTable()
		if err != nil {
			return nil, err
		}
		joinExpr.Table = table

		if joinType != lexer.TOKEN_CROSS {
			if p.curToken.Type != lexer.TOKEN_ON {
				return nil, fmt.Errorf("Expected ON keyword after JOIN, but got %v", p.curToken)
			}
			p.nextToken()

			sourceCol, err := p.parseColumn()
			if err != nil {
				return nil, err
			}

			if p.curToken.Type != lexer.TOKEN_EQUAL {
				return nil, fmt.Errorf("Expected '=' for join condition, but got %v", p.curToken)
			}

			relationship := p.curToken.Type
			p.nextToken()

			targetCol, err := p.parseColumn()
			if err != nil {
				return nil, err
			}

			joinConditionExpr := JoinConditionExpr{
				SourceCol:    *sourceCol,
				TargetCol:    *targetCol,
				Relationship: relationship,
			}
			joinExpr.JoinConditions = append(joinExpr.JoinConditions, &joinConditionExpr)
	}
	return joinExpr, nil
}

func (p *Parser) parseColumn() (*ColumnExpr, error) {
	col := &ColumnExpr{}

	if p.curToken.Type == lexer.TOKEN_STAR {
		col.Column = "*"
		p.nextToken()
		return col, nil
	}

	if p.curToken.Type != lexer.TOKEN_IDENTIFIER {
		return nil, fmt.Errorf("Expected column name, but got %v", p.curToken)
	}

	first := p.curToken.Value
	p.nextToken()

	if p.curToken.Type == lexer.TOKEN_DOT {
		p.nextToken()
		switch p.curToken.Type {
		case lexer.TOKEN_STAR:
			col.Table = first
			col.Column = "*"
			p.nextToken()
		case lexer.TOKEN_IDENTIFIER:
			col.Table = first
			col.Column = p.curToken.Value
			p.nextToken()
		}
	} else {
		col.Column = first
	}

	if p.curToken.Type == lexer.TOKEN_AS {
		p.nextToken()
		if p.curToken.Type == lexer.TOKEN_IDENTIFIER {
			col.Alias = p.curToken.Value
			p.nextToken()
		}
	}

	return col, nil

}

func (p *Parser) parseTable() (*TableExpr, error) {
	table := &TableExpr{}

	if p.curToken.Type != lexer.TOKEN_IDENTIFIER {
		return nil, fmt.Errorf("Expected table name")
	}

	first := p.curToken.Value
	second := ""
	p.nextToken()

	if p.curToken.Type == lexer.TOKEN_DOT {
		p.nextToken()
		if p.curToken.Type != lexer.TOKEN_IDENTIFIER {
			return nil, fmt.Errorf("Expected identifier after dot")
		}
		second = p.curToken.Value
		p.nextToken()

		if p.curToken.Type == lexer.TOKEN_DOT {
			p.nextToken()
			if p.curToken.Type != lexer.TOKEN_IDENTIFIER {
				return nil, fmt.Errorf("Expected identifier after dot")
			}
			table.Database = first
			table.Schema = second
			table.Table = p.curToken.Value
			p.nextToken()
		} else {
			table.Schema = first
			table.Table = second
		}
	} else {
		table.Table = first
	}

	switch p.curToken.Type {
	case lexer.TOKEN_AS:
		p.nextToken()
		if p.curToken.Type == lexer.TOKEN_IDENTIFIER {
			table.Alias = p.curToken.Value
			p.nextToken()
		}
	case lexer.TOKEN_IDENTIFIER:
		table.Alias = p.curToken.Value
		p.nextToken()
	}
	return table, nil
}

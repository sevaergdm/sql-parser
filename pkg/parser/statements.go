package parser

import (
	"fmt"

	"sql-parser/pkg/lexer"
)

type SelectStatement struct {
	Columns []ColumnExpr
	From    *TableExpr
	Join    []*JoinExpr
}

type JoinExpr struct {
	JoinType       lexer.TokenType
	Table          *TableExpr
	JoinConditions []*JoinConditionExpr
}

type JoinConditionExpr struct {
	SourceCol    ColumnExpr
	TargetCol    ColumnExpr
	Relationship lexer.TokenType
}

type ColumnExpr struct {
	Table  string
	Column string
	Alias  string
}

type TableExpr struct {
	Database string
	Schema   string
	Table    string
	Alias    string
}

func (s *SelectStatement) String() string {
	colString := ""
	for i, col := range s.Columns {
		if i == len(s.Columns)-1 {
			colString += fmt.Sprintf("%s%s", colString, col.String())
		} else {
			colString += fmt.Sprintf("%s%s,\n", colString, col.String())
		}
	}

	if s.Join != nil {
		outputQuery := fmt.Sprintf("%s %v\n%s %v\n", lexer.TOKEN_SELECT, colString, lexer.TOKEN_FROM, s.From)
		for _, join := range s.Join {
			joinType := join.JoinType
			joinTable := join.Table
			if joinType == lexer.TOKEN_CROSS {
				outputQuery = fmt.Sprintf("%s%s %s %s", outputQuery, joinType, lexer.TOKEN_JOIN, joinTable)
			} else {
				outputQuery = fmt.Sprintf("%s%s %s %s ON", outputQuery, joinType, lexer.TOKEN_JOIN, joinTable)
			}

			for _, joinCond := range join.JoinConditions {
				sourceCol := joinCond.SourceCol
				targetCol := joinCond.TargetCol
				relationship := joinCond.Relationship
				outputQuery = fmt.Sprintf("%s %s %s %s", outputQuery, &sourceCol, relationship, &targetCol)
			}
			outputQuery = fmt.Sprintf("%s\n", outputQuery)
		}
		return outputQuery
	}
	return fmt.Sprintf("%s %v %s %v", lexer.TOKEN_SELECT, colString, lexer.TOKEN_FROM, s.From)
}

func (c *ColumnExpr) String() string {
	result := ""
	if c.Table != "" {
		result += fmt.Sprintf("%s.", c.Table)
	}
	result += c.Column
	if c.Alias != "" {
		result += fmt.Sprintf(" AS %s", c.Alias)
	}
	return result
}

func (t *TableExpr) String() string {
	result := ""
	if t.Database != "" {
		result += fmt.Sprintf("`%s`.", t.Database)
	}
	if t.Schema != "" {
		result += fmt.Sprintf("`%s`.", t.Schema)
	}
	result += fmt.Sprintf("`%s`", t.Table)

	if t.Alias != "" {
		result += fmt.Sprintf(" AS %s", t.Alias)
	}
	return result
}

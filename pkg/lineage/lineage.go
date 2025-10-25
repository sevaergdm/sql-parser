package lineage

import (
	"fmt"
	"sql-parser/pkg/parser"
)

type LineageTracker struct {
	Dependencies map[string][]string
}

func NewLineageTracker() *LineageTracker {
	return &LineageTracker{
		Dependencies: make(map[string][]string),
	}
}

func (lt *LineageTracker) Track(stmt *parser.SelectStatement) {
	for _, col := range stmt.Columns {
		outputCol := col.Column
		if col.Alias != "" {
			outputCol = col.Alias
		}

		sourceCol := col.Column
		if col.Table != "" {
			sourceCol = fmt.Sprintf("%s.%s", col.Table, col.Column)
		} else if stmt.From != nil {
			tableName := stmt.From.Table
			if stmt.From.Schema != "" {
				tableName = fmt.Sprintf("%s.%s", stmt.From.Schema, tableName)
			}
			if stmt.From.Database != "" {
				tableName = fmt.Sprintf("%s.%s", stmt.From.Database, tableName)
			}
			sourceCol = fmt.Sprintf("%s.%s", tableName, col.Column)
		}
		lt.Dependencies[outputCol] = append(lt.Dependencies[outputCol], sourceCol)
	}
}

func (lt *LineageTracker) PrintLineage() {
	fmt.Println("\nColumn Lineage:")
	for output, sources := range lt.Dependencies {
		fmt.Printf("  %s <- %v\n", output, sources)
	}
}

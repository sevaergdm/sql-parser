package lineage

import (
	"fmt"
	"sql-parser/pkg/parser"
)

type DBTable struct {
	Database string   `json:"database"`
	Schema   string   `json:"schema"`
	Name     string   `json:"name"`
	Columns  []string `json:"columns"`
}

type LineageTracker struct {
	Dependencies map[string][]string
}

func NewLineageTracker() *LineageTracker {
	return &LineageTracker{
		Dependencies: make(map[string][]string),
	}
}

func (lt *LineageTracker) Track(stmt *parser.SelectStatement, dbTables map[string]DBTable) {
	tables := lt.collectTables(stmt)

	for _, col := range stmt.Columns {
		outputCol := col.Column
		if col.Alias != "" {
			outputCol = col.Alias
		}

		if col.Column == "*" {
			if col.Table != "" {
				dbTable := dbTables[col.Table]
				for _, dbTableCol := range dbTable.Columns {
					sourceCol := fmt.Sprintf("%s.%s", col.Table, dbTableCol)
					lt.Dependencies[outputCol] = append(lt.Dependencies[outputCol], sourceCol)
				}

			} else if len(tables) > 0 {
				for _, table := range tables {
					dbTable := dbTables[table]
					for _, dbTableCol := range dbTable.Columns {
						sourceCol := fmt.Sprintf("%s.%s", table, dbTableCol)
						lt.Dependencies[outputCol] = append(lt.Dependencies[outputCol], sourceCol)
					}
				}
			}
		} else {
			sourceCol := col.Column
			if col.Table != "" {
				sourceCol = fmt.Sprintf("%s.%s", col.Table, col.Column)
			} else if stmt.From != nil {
				tableName := lt.getTableName(stmt.From)
				sourceCol = fmt.Sprintf("%s.%s", tableName, col.Column)
			}
			lt.Dependencies[outputCol] = append(lt.Dependencies[outputCol], sourceCol)
		}
	}
}

func (lt *LineageTracker) collectTables(stmt *parser.SelectStatement) []string {
	tables := []string{}

	if stmt.From != nil {
		tables = append(tables, lt.getTableName(stmt.From))
	}

	for _, join := range stmt.Join {
		tables = append(tables, lt.getTableName(join.Table))
	}
	return tables
}

func (lt *LineageTracker) getTableName(table *parser.TableExpr) string {
	if table.Alias != "" {
		return table.Alias
	}

	qualifiedTableName := table.Table
	if table.Schema != "" {
		qualifiedTableName = fmt.Sprintf("%s.%s", table.Schema, qualifiedTableName)
	}
	if table.Database != "" {
		qualifiedTableName = fmt.Sprintf("%s.%s", table.Database, qualifiedTableName)
	}
	return qualifiedTableName
}

func (lt *LineageTracker) PrintLineage() {
	fmt.Println("\nColumn Lineage:")
	for output, sources := range lt.Dependencies {
		fmt.Printf("  %s <- %v\n", output, sources)
	}
}

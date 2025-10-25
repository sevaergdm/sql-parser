package main

import (
	"fmt"
	"sql-parser/pkg/lexer"
	"sql-parser/pkg/lineage"
	"sql-parser/pkg/parser"
)

func main() {

	queries := []string{
//	"SELECT user_id, email FROM users",
//	"SELECT u.user_id, u.email AS user_email FROM dataset.users AS u",
//	"SELECT * FROM orders",
//	"SELECT customer_id, total_amount FROM sales.orders",
		"SELECT customers.customer_id, orders.order_id FROM orders JOIN customers ON orders.customer_id = customers.customer_id",
		"SELECT customers.customer_id, orders.order_id, payments.payment_id FROM orders JOIN customers ON orders.customer_id = customers.customer_id JOIN payments ON orders.payment_id = payments.payment_id",
		"SELECT customers.customer_id, orders.order_id, payments.payment_id FROM orders JOIN customers ON orders.customer_id = customers.customer_id LEFT JOIN payments ON orders.payment_id = payments.payment_id",
		"SELECT * FROM orders CROSS JOIN customers",
	}

	for i, sql := range queries {
		fmt.Printf("\n=== Query %d ===\n", i + 1)
		fmt.Println(sql)

		lexer := lexer.NewLexer(sql)
		parser := parser.NewParser(lexer)
		stmt, err := parser.ParseSelect()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		fmt.Printf("Parsed:\n%v\n", stmt)

		tracker := lineage.NewLineageTracker()
		tracker.Track(stmt)
		tracker.PrintLineage()
	}

}

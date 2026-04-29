package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:1884715157@tcp(103.14.33.96:3306)/mushipaper"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 添加缺失的字段到users表
	alterStatements := []string{
		"ALTER TABLE users ADD COLUMN display_name VARCHAR(80) NOT NULL DEFAULT '' AFTER username",
		"ALTER TABLE users ADD COLUMN avatar_storage_key VARCHAR(255) NOT NULL DEFAULT '' AFTER email",
		"ALTER TABLE users ADD COLUMN avatar_mime_type VARCHAR(120) NOT NULL DEFAULT '' AFTER avatar_storage_key",
		"UPDATE users SET display_name = username WHERE display_name = ''",
	}

	for _, stmt := range alterStatements {
		fmt.Printf("Executing: %s\n", stmt)
		_, err := db.Exec(stmt)
		if err != nil {
			fmt.Printf("Warning: %v\n", err)
		} else {
			fmt.Println("Success")
		}
	}

	fmt.Println("\nDatabase migration completed!")
}
